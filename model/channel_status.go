package model

import (
	"math"
	"sort"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
)

const channelStatusHistoryBucketCount = 60

type ChannelStatusFamily string

const (
	ChannelStatusFamilyGPT       ChannelStatusFamily = "gpt"
	ChannelStatusFamilyAnthropic ChannelStatusFamily = "anthropic"
)

type ChannelStatusHistoryBucket struct {
	StartTs      int64 `json:"start_ts"`
	EndTs        int64 `json:"end_ts"`
	RequestCount int64 `json:"request_count"`
	SuccessCount int64 `json:"success_count"`
	ErrorCount   int64 `json:"error_count"`
}

type ChannelStatusItem struct {
	ChannelId         int                          `json:"channel_id"`
	ChannelName       string                       `json:"channel_name"`
	ChannelType       int                          `json:"channel_type"`
	ChannelTypeName   string                       `json:"channel_type_name"`
	Family            ChannelStatusFamily          `json:"family"`
	Group             string                       `json:"group"`
	FirstTokenLatency int64                        `json:"first_token_latency_ms"`
	LastRequestAt     int64                        `json:"last_request_at"`
	AvailabilityRate  float64                      `json:"availability_rate"`
	SuccessRate       float64                      `json:"success_rate"`
	SuccessCount      int64                        `json:"success_count"`
	RequestCount      int64                        `json:"request_count"`
	ErrorCount        int64                        `json:"error_count"`
	History           []ChannelStatusHistoryBucket `json:"history"`
}

type ChannelStatusSummary struct {
	Family       ChannelStatusFamily `json:"family"`
	Total        int                 `json:"total"`
	Healthy      int                 `json:"healthy"`
	Degraded     int                 `json:"degraded"`
	NoData       int                 `json:"no_data"`
	RequestCount int64               `json:"request_count"`
	SuccessCount int64               `json:"success_count"`
	ErrorCount   int64               `json:"error_count"`
}

type ChannelStatusResult struct {
	StartTs   int64                  `json:"start_ts"`
	EndTs     int64                  `json:"end_ts"`
	BucketSec int64                  `json:"bucket_sec"`
	Summaries []ChannelStatusSummary `json:"summaries"`
	Items     []ChannelStatusItem    `json:"items"`
}

type channelStatusLogRow struct {
	ChannelId int
	CreatedAt int64
	Type      int
	UseTime   int
	Other     string
}

type channelStatusAccumulator struct {
	item      ChannelStatusItem
	ttftSum   int64
	ttftCount int64
	history   []ChannelStatusHistoryBucket
}

func isChannelStatusFamily(channelType int) (ChannelStatusFamily, bool) {
	switch channelType {
	case constant.ChannelTypeOpenAI,
		constant.ChannelTypeAzure,
		constant.ChannelTypeOpenAIMax,
		constant.ChannelTypeOhMyGPT,
		constant.ChannelTypeCustom,
		constant.ChannelTypeAILS,
		constant.ChannelTypeAIProxy,
		constant.ChannelTypeAPI2GPT,
		constant.ChannelTypeAIGC2D,
		constant.ChannelTypeOpenRouter,
		constant.ChannelTypeAIProxyLibrary,
		constant.ChannelTypeMokaAI,
		constant.ChannelTypeSubmodel,
		constant.ChannelTypeSora,
		constant.ChannelTypeCodex:
		return ChannelStatusFamilyGPT, true
	case constant.ChannelTypeAnthropic:
		return ChannelStatusFamilyAnthropic, true
	default:
		return "", false
	}
}

func buildChannelStatusHistory(startTs int64, endTs int64) ([]ChannelStatusHistoryBucket, int64) {
	if startTs <= 0 || endTs <= startTs {
		endTs = time.Now().Unix()
		startTs = endTs - 3600
	}
	totalSec := endTs - startTs + 1
	bucketSec := int64(math.Ceil(float64(totalSec) / float64(channelStatusHistoryBucketCount)))
	if bucketSec < 1 {
		bucketSec = 1
	}
	buckets := make([]ChannelStatusHistoryBucket, channelStatusHistoryBucketCount)
	for i := range buckets {
		bucketStart := startTs + int64(i)*bucketSec
		bucketEnd := bucketStart + bucketSec - 1
		if bucketEnd > endTs {
			bucketEnd = endTs
		}
		buckets[i] = ChannelStatusHistoryBucket{
			StartTs: bucketStart,
			EndTs:   bucketEnd,
		}
	}
	return buckets, bucketSec
}

func channelStatusBucketIndex(startTs int64, bucketSec int64, ts int64) int {
	if bucketSec <= 0 || ts < startTs {
		return -1
	}
	idx := int((ts - startTs) / bucketSec)
	if idx < 0 || idx >= channelStatusHistoryBucketCount {
		return -1
	}
	return idx
}

func firstTokenLatencyFromOther(other string) int64 {
	if other == "" {
		return 0
	}
	var data map[string]interface{}
	if err := common.UnmarshalJsonStr(other, &data); err != nil {
		return 0
	}
	raw, ok := data["frt"]
	if !ok {
		return 0
	}
	switch v := raw.(type) {
	case float64:
		if v > 0 {
			return int64(math.Round(v))
		}
	case int64:
		if v > 0 {
			return v
		}
	case int:
		if v > 0 {
			return int64(v)
		}
	}
	return 0
}

func GetChannelStatusStats(startTs int64, endTs int64) (*ChannelStatusResult, error) {
	if endTs <= 0 {
		endTs = time.Now().Unix()
	}
	if startTs <= 0 || startTs >= endTs {
		startTs = endTs - 3600
	}

	var channels []Channel
	if err := DB.
		Model(&Channel{}).
		Where("status = ?", common.ChannelStatusEnabled).
		Find(&channels).Error; err != nil {
		return nil, err
	}

	accs := make(map[int]*channelStatusAccumulator)
	baseHistory, bucketSec := buildChannelStatusHistory(startTs, endTs)
	for _, channel := range channels {
		family, ok := isChannelStatusFamily(channel.Type)
		if !ok {
			continue
		}
		history := make([]ChannelStatusHistoryBucket, len(baseHistory))
		copy(history, baseHistory)
		accs[channel.Id] = &channelStatusAccumulator{
			item: ChannelStatusItem{
				ChannelId:       channel.Id,
				ChannelName:     channel.Name,
				ChannelType:     channel.Type,
				ChannelTypeName: constant.GetChannelTypeName(channel.Type),
				Family:          family,
				Group:           channel.Group,
				History:         history,
			},
			history: history,
		}
	}

	if len(accs) == 0 {
		return &ChannelStatusResult{
			StartTs:   startTs,
			EndTs:     endTs,
			BucketSec: bucketSec,
			Summaries: []ChannelStatusSummary{},
			Items:     []ChannelStatusItem{},
		}, nil
	}

	channelIds := make([]int, 0, len(accs))
	for id := range accs {
		channelIds = append(channelIds, id)
	}

	var rows []channelStatusLogRow
	if err := LOG_DB.
		Model(&Log{}).
		Select("channel_id, created_at, type, use_time, other").
		Where("channel_id IN ?", channelIds).
		Where("created_at >= ? AND created_at <= ?", startTs, endTs).
		Where("type IN ?", []int{LogTypeConsume, LogTypeError}).
		Find(&rows).Error; err != nil {
		return nil, err
	}

	for _, row := range rows {
		acc := accs[row.ChannelId]
		if acc == nil {
			continue
		}
		acc.item.RequestCount++
		if row.Type == LogTypeConsume {
			acc.item.SuccessCount++
			ttft := firstTokenLatencyFromOther(row.Other)
			if ttft <= 0 && row.UseTime > 0 {
				ttft = int64(row.UseTime) * 1000
			}
			if ttft > 0 {
				acc.ttftSum += ttft
				acc.ttftCount++
			}
		} else if row.Type == LogTypeError {
			acc.item.ErrorCount++
		}
		if row.CreatedAt > acc.item.LastRequestAt {
			acc.item.LastRequestAt = row.CreatedAt
		}
		idx := channelStatusBucketIndex(startTs, bucketSec, row.CreatedAt)
		if idx >= 0 {
			acc.history[idx].RequestCount++
			if row.Type == LogTypeConsume {
				acc.history[idx].SuccessCount++
			} else if row.Type == LogTypeError {
				acc.history[idx].ErrorCount++
			}
		}
	}

	items := make([]ChannelStatusItem, 0, len(accs))
	summaryMap := map[ChannelStatusFamily]*ChannelStatusSummary{
		ChannelStatusFamilyGPT: {
			Family: ChannelStatusFamilyGPT,
		},
		ChannelStatusFamilyAnthropic: {
			Family: ChannelStatusFamilyAnthropic,
		},
	}

	for _, acc := range accs {
		item := acc.item
		if acc.ttftCount > 0 {
			item.FirstTokenLatency = int64(math.Round(float64(acc.ttftSum) / float64(acc.ttftCount)))
		}
		if item.RequestCount > 0 {
			item.SuccessRate = float64(item.SuccessCount) * 100 / float64(item.RequestCount)
			item.AvailabilityRate = item.SuccessRate
		}
		item.History = acc.history

		summary := summaryMap[item.Family]
		summary.Total++
		summary.RequestCount += item.RequestCount
		summary.SuccessCount += item.SuccessCount
		summary.ErrorCount += item.ErrorCount
		if item.RequestCount == 0 {
			summary.NoData++
		} else if item.SuccessRate >= 99 {
			summary.Healthy++
		} else {
			summary.Degraded++
		}
		items = append(items, item)
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].Family != items[j].Family {
			return items[i].Family < items[j].Family
		}
		if items[i].RequestCount != items[j].RequestCount {
			return items[i].RequestCount > items[j].RequestCount
		}
		return items[i].ChannelId < items[j].ChannelId
	})

	return &ChannelStatusResult{
		StartTs:   startTs,
		EndTs:     endTs,
		BucketSec: bucketSec,
		Summaries: []ChannelStatusSummary{
			*summaryMap[ChannelStatusFamilyGPT],
			*summaryMap[ChannelStatusFamilyAnthropic],
		},
		Items: items,
	}, nil
}
