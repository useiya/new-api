package controller

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
)

const geoIPImportMaxBytes int64 = 128 << 20

type geoIPUpdatePayload struct {
	Manual bool `json:"manual,omitempty"`
}

type geoIPUpdateState struct {
	Progress int    `json:"progress"`
	Stage    string `json:"stage"`
}

type geoIPUpdateResult struct {
	ImportedCount int   `json:"imported_count"`
	UpdatedAt     int64 `json:"updated_at"`
}

func startGeoIPUpdateTask(manual bool) (*model.SystemTask, bool, error) {
	return service.EnqueueSystemTask(model.SystemTaskTypeGeoIPUpdate, geoIPUpdatePayload{Manual: manual})
}

func runGeoIPUpdateTask(ctx context.Context, task *model.SystemTask, runnerID string) {
	payload := geoIPUpdatePayload{}
	if err := task.DecodePayload(&payload); err != nil {
		finishSystemTaskHandler(task, runnerID, model.SystemTaskStatusFailed, nil, err)
		return
	}
	if !payload.Manual && !constant.GeoIPAutoUpdateEnabled {
		finishSystemTaskHandler(task, runnerID, model.SystemTaskStatusFailed, nil, errors.New("GeoIP automatic update is disabled"))
		return
	}
	sourceURL, err := buildGeoIPSourceURL()
	if err != nil {
		finishSystemTaskHandler(task, runnerID, model.SystemTaskStatusFailed, nil, err)
		return
	}

	report := func(progress int, stage string) bool {
		if err := model.UpdateSystemTaskState(task.TaskID, runnerID, geoIPUpdateState{Progress: progress, Stage: stage}); err != nil {
			common.SysLog(fmt.Sprintf("GeoIP update task %s failed to persist state: %v", task.TaskID, err))
			return false
		}
		return true
	}

	if !report(5, "downloading") {
		return
	}
	data, err := downloadGeoIPSource(ctx, sourceURL)
	if err != nil {
		finishSystemTaskHandler(task, runnerID, model.SystemTaskStatusFailed, nil, err)
		return
	}
	if !report(35, "parsing") {
		return
	}
	ranges, err := parseGeoIPCountryRanges(data)
	if err != nil {
		finishSystemTaskHandler(task, runnerID, model.SystemTaskStatusFailed, nil, err)
		return
	}
	if !report(85, "importing") {
		return
	}
	if err := model.ReplaceGeoIPCountryRanges(ranges); err != nil {
		finishSystemTaskHandler(task, runnerID, model.SystemTaskStatusFailed, nil, err)
		return
	}
	middleware.ClearGeoCache()
	if !report(100, "completed") {
		return
	}

	finishSystemTaskHandler(task, runnerID, model.SystemTaskStatusSucceeded, geoIPUpdateResult{
		ImportedCount: len(ranges),
		UpdatedAt:     common.GetTimestamp(),
	}, nil)
}

func buildGeoIPSourceURL() (string, error) {
	sourceURL := strings.TrimSpace(constant.GeoIPSourceURL)
	if sourceURL == "" {
		return "", errors.New("GeoIP source URL is empty")
	}
	return sourceURL, nil
}

func downloadGeoIPSource(ctx context.Context, sourceURL string) ([]byte, error) {
	resp, err := service.DoDownloadRequest(sourceURL, "geoip_update")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GeoIP source download failed: HTTP %d", resp.StatusCode)
	}

	data, err := readWithContext(ctx, io.LimitReader(resp.Body, geoIPImportMaxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > geoIPImportMaxBytes {
		return nil, fmt.Errorf("GeoIP source exceeds %d bytes", geoIPImportMaxBytes)
	}
	return expandGeoIPSource(data)
}

func readWithContext(ctx context.Context, src io.Reader) ([]byte, error) {
	var buffer bytes.Buffer
	chunk := make([]byte, 32*1024)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		n, readErr := src.Read(chunk)
		if n > 0 {
			if _, err := buffer.Write(chunk[:n]); err != nil {
				return nil, err
			}
		}
		if readErr != nil {
			if readErr == io.EOF {
				return buffer.Bytes(), nil
			}
			return nil, readErr
		}
	}
}

func expandGeoIPSource(data []byte) ([]byte, error) {
	if len(data) < 2 || data[0] != 0x1f || data[1] != 0x8b {
		return data, nil
	}
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	expanded, err := io.ReadAll(io.LimitReader(reader, geoIPImportMaxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(expanded)) > geoIPImportMaxBytes {
		return nil, fmt.Errorf("GeoIP source exceeds %d bytes after gzip expansion", geoIPImportMaxBytes)
	}
	return expanded, nil
}

func parseGeoIPCountryRanges(data []byte) ([]model.GeoIPCountryRange, error) {
	reader := csv.NewReader(bytes.NewReader(data))
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	rows, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	ranges := make([]model.GeoIPCountryRange, 0, len(rows))
	seenCIDRs := make(map[string]struct{}, len(rows))
	networkIndex := 0
	countryIndex := 1
	for rowIndex, row := range rows {
		if len(row) == 0 {
			continue
		}
		if rowIndex == 0 {
			if parsedNetworkIndex, parsedCountryIndex, ok := geoIPCSVHeaderColumns(row); ok {
				networkIndex = parsedNetworkIndex
				countryIndex = parsedCountryIndex
				continue
			}
		}
		if len(row) <= networkIndex || len(row) <= countryIndex {
			return nil, fmt.Errorf("GeoIP CSV row %d has insufficient columns", rowIndex+1)
		}

		geoRange, err := model.NewGeoIPCountryRange(row[networkIndex], row[countryIndex])
		if err != nil {
			return nil, fmt.Errorf("GeoIP CSV row %d is invalid: %w", rowIndex+1, err)
		}
		if _, ok := seenCIDRs[geoRange.CIDR]; ok {
			continue
		}
		seenCIDRs[geoRange.CIDR] = struct{}{}
		ranges = append(ranges, *geoRange)
	}
	if len(ranges) == 0 {
		return nil, errors.New("GeoIP source contains no country ranges")
	}
	return ranges, nil
}

func geoIPCSVHeaderColumns(row []string) (int, int, bool) {
	networkIndex := -1
	countryIndex := -1
	for index, column := range row {
		column = strings.ToLower(strings.TrimSpace(column))
		switch column {
		case "network", "cidr", "ip_network", "ip_cidr":
			networkIndex = index
		case "country_code", "country", "iso_code", "country_iso_code":
			countryIndex = index
		}
	}
	return networkIndex, countryIndex, networkIndex >= 0 && countryIndex >= 0
}
