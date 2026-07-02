package controller

import (
	"bytes"
	"compress/gzip"
	"context"
	"net"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func withGeoIPSourceSettings(t *testing.T, fn func()) {
	t.Helper()

	originalSourceURL := constant.GeoIPSourceURL
	originalAutoUpdateEnabled := constant.GeoIPAutoUpdateEnabled
	originalUpdateIntervalHours := constant.GeoIPUpdateIntervalHours
	originalCacheTTLSeconds := constant.GeoIPCacheTTLSeconds
	originalFilterEnabled := constant.GeoFilterEnabled
	t.Cleanup(func() {
		constant.GeoIPSourceURL = originalSourceURL
		constant.GeoIPAutoUpdateEnabled = originalAutoUpdateEnabled
		constant.GeoIPUpdateIntervalHours = originalUpdateIntervalHours
		constant.GeoIPCacheTTLSeconds = originalCacheTTLSeconds
		constant.GeoFilterEnabled = originalFilterEnabled
	})

	fn()
}

func setupGeoIPSystemTaskTestDB(t *testing.T) {
	t.Helper()

	db := setupModelListControllerTestDB(t)
	require.NoError(t, db.AutoMigrate(&model.SystemTask{}, &model.SystemTaskLock{}, &model.GeoIPCountryRange{}))
}

func TestBuildGeoIPSourceURLUsesConfiguredSource(t *testing.T) {
	withGeoIPSourceSettings(t, func() {
		constant.GeoIPSourceURL = "https://geo.example/country-ranges.csv"

		sourceURL, err := buildGeoIPSourceURL()

		require.NoError(t, err)
		assert.Equal(t, constant.GeoIPSourceURL, sourceURL)
	})
}

func TestBuildGeoIPSourceURLRejectsEmptySource(t *testing.T) {
	withGeoIPSourceSettings(t, func() {
		constant.GeoIPSourceURL = ""

		_, err := buildGeoIPSourceURL()

		require.Error(t, err)
		assert.Contains(t, err.Error(), "GeoIP source URL is empty")
	})
}

func TestParseGeoIPCountryRangesImportsCSV(t *testing.T) {
	ranges, err := parseGeoIPCountryRanges([]byte("network,country_code\n1.1.1.0/24,AU\n8.8.8.8,US\n2001:db8::/32,JP\n"))

	require.NoError(t, err)
	require.Len(t, ranges, 3)
	assert.Equal(t, "1.1.1.0/24", ranges[0].CIDR)
	assert.Equal(t, "AU", ranges[0].CountryCode)
	assert.Equal(t, "8.8.8.8/32", ranges[1].CIDR)
	assert.Equal(t, "US", ranges[1].CountryCode)
	assert.Equal(t, "2001:db8::/32", ranges[2].CIDR)
	assert.Equal(t, "JP", ranges[2].CountryCode)
}

func TestParseGeoIPCountryRangesSupportsGzipSource(t *testing.T) {
	var buffer bytes.Buffer
	gzipWriter := gzip.NewWriter(&buffer)
	_, err := gzipWriter.Write([]byte("cidr,country\n1.1.1.0/24,AU\n"))
	require.NoError(t, err)
	require.NoError(t, gzipWriter.Close())

	expanded, err := expandGeoIPSource(buffer.Bytes())
	require.NoError(t, err)

	ranges, err := parseGeoIPCountryRanges(expanded)

	require.NoError(t, err)
	require.Len(t, ranges, 1)
	assert.Equal(t, "AU", ranges[0].CountryCode)
}

func TestRunGeoIPImportReplacesDatabaseRanges(t *testing.T) {
	setupGeoIPSystemTaskTestDB(t)

	ranges, err := parseGeoIPCountryRanges([]byte("network,country_code\n1.1.1.0/24,AU\n8.8.8.0/24,US\n"))
	require.NoError(t, err)
	require.NoError(t, model.ReplaceGeoIPCountryRanges(ranges))

	countryCode, err := model.LookupGeoIPCountry(net.ParseIP("1.1.1.8"))
	require.NoError(t, err)
	assert.Equal(t, "AU", countryCode)

	replacement, err := parseGeoIPCountryRanges([]byte("network,country_code\n1.1.1.0/24,US\n"))
	require.NoError(t, err)
	require.NoError(t, model.ReplaceGeoIPCountryRanges(replacement))

	countryCode, err = model.LookupGeoIPCountry(net.ParseIP("1.1.1.8"))
	require.NoError(t, err)
	assert.Equal(t, "US", countryCode)
	countryCode, err = model.LookupGeoIPCountry(net.ParseIP("8.8.8.8"))
	require.NoError(t, err)
	assert.Empty(t, countryCode)
}

func TestGeoIPUpdateHandlerUsesConfiguredSchedule(t *testing.T) {
	withGeoIPSourceSettings(t, func() {
		constant.GeoIPAutoUpdateEnabled = true
		constant.GeoIPUpdateIntervalHours = 6

		handler := geoIPUpdateHandler{}

		assert.True(t, handler.Enabled())
		assert.Equal(t, 6*time.Hour, handler.Interval())
		assert.Equal(t, geoIPUpdatePayload{}, handler.NewPayload())
	})
}

func TestGeoIPUpdateHandlerFallsBackToWeeklySchedule(t *testing.T) {
	withGeoIPSourceSettings(t, func() {
		constant.GeoIPUpdateIntervalHours = 0

		assert.Equal(t, 168*time.Hour, geoIPUpdateHandler{}.Interval())
	})
}

func TestStartGeoIPUpdateTaskDeduplicatesActiveRun(t *testing.T) {
	setupGeoIPSystemTaskTestDB(t)

	first, created, err := startGeoIPUpdateTask(true)
	require.NoError(t, err)
	require.True(t, created)
	require.NotNil(t, first)
	assert.Equal(t, model.SystemTaskTypeGeoIPUpdate, first.Type)

	second, created, err := startGeoIPUpdateTask(true)
	require.NoError(t, err)
	require.False(t, created)
	require.NotNil(t, second)
	assert.Equal(t, first.TaskID, second.TaskID)
}

func TestRunGeoIPUpdateTaskRejectsDisabledAutomaticRun(t *testing.T) {
	setupGeoIPSystemTaskTestDB(t)
	withGeoIPSourceSettings(t, func() {
		constant.GeoIPAutoUpdateEnabled = false
		constant.GeoIPSourceURL = "https://geo.example/country-ranges.csv"

		task, err := model.CreateSystemTask(model.SystemTaskTypeGeoIPUpdate, geoIPUpdatePayload{}, nil)
		require.NoError(t, err)
		claimedTask, claimed, err := model.ClaimSystemTask(task.ID, task.Type, "runner-geoip", common.GetTimestamp()+60)
		require.NoError(t, err)
		require.True(t, claimed)

		runGeoIPUpdateTask(context.Background(), claimedTask, "runner-geoip")

		reloaded, err := model.GetSystemTaskByTaskID(task.TaskID)
		require.NoError(t, err)
		require.NotNil(t, reloaded)
		assert.Equal(t, model.SystemTaskStatusFailed, reloaded.Status)
		assert.Contains(t, reloaded.Error, "GeoIP automatic update is disabled")
		assert.Nil(t, reloaded.ActiveKey)
	})
}
