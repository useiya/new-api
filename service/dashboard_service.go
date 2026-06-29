package service

import (
	"context"
	"fmt"
	"runtime"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/model"
)

// GetDashboardStats 获取仪表板统计数据
func GetDashboardStats(ctx context.Context, useCache bool) (*dto.DashboardStats, error) {
	// 如果启用缓存且 Redis 可用
	if useCache && common.RedisEnabled {
		cachedStats, err := getDashboardStatsFromCache(ctx)
		if err == nil && cachedStats != nil {
			cachedStats.CacheHit = true
			return cachedStats, nil
		}
	}

	// 计算统计数据
	stats := &dto.DashboardStats{
		UpdatedAt: time.Now().Format(time.RFC3339),
		CacheHit:  false,
	}

	// 并发获取各项统计
	errChan := make(chan error, 10)

	// 用户统计
	go func() {
		errChan <- fetchUserStats(stats)
	}()

	// Token 统计
	go func() {
		errChan <- fetchTokenStats(stats)
	}()

	// 请求统计
	go func() {
		errChan <- fetchRequestStats(stats)
	}()

	// 额度统计
	go func() {
		errChan <- fetchQuotaStats(stats)
	}()

	// 渠道统计
	go func() {
		errChan <- fetchChannelStats(stats)
	}()

	// 并发统计
	go func() {
		errChan <- fetchConcurrentStats(ctx, stats)
	}()

	// 模型使用统计
	go func() {
		errChan <- fetchTopModels(stats)
	}()

	// 用户使用排行
	go func() {
		errChan <- fetchTopUsers(stats)
	}()

	// 系统状态
	go func() {
		errChan <- fetchSystemStatus(ctx, stats)
	}()

	// 等待所有统计完成
	for i := 0; i < 9; i++ {
		if err := <-errChan; err != nil {
			common.SysError(fmt.Sprintf("dashboard stats error: %v", err))
		}
	}

	// 计算衍生数据
	stats.RemainingQuota = stats.TotalQuota - stats.UsedQuota

	// 缓存结果（5 秒）
	if common.RedisEnabled {
		_ = cacheDashboardStats(ctx, stats, 5*time.Second)
	}

	return stats, nil
}

// fetchUserStats 用户统计
func fetchUserStats(stats *dto.DashboardStats) error {
	var total, enabled, disabled int64

	// 总用户数
	if err := model.DB.Model(&model.User{}).Count(&total).Error; err != nil {
		return err
	}
	stats.TotalUsers = total

	// 启用/禁用用户
	model.DB.Model(&model.User{}).Where("status = ?", 1).Count(&enabled)
	model.DB.Model(&model.User{}).Where("status = ?", 2).Count(&disabled)
	stats.EnabledUsers = enabled
	stats.DisabledUsers = disabled

	// 今日新增用户
	todayStart := time.Now().Truncate(24 * time.Hour).Unix()
	var todayNew int64
	model.DB.Model(&model.User{}).Where("id >= ?", todayStart).Count(&todayNew)
	stats.TodayNewUsers = todayNew

	// 今日活跃用户（有请求记录）
	var activeUsers int64
	query := `
		SELECT COUNT(DISTINCT user_id)
		FROM logs
		WHERE created_at >= ? AND type = 1
	`
	model.LOG_DB.Raw(query, todayStart).Scan(&activeUsers)
	stats.ActiveUsers = activeUsers

	return nil
}

// fetchTokenStats Token 统计
func fetchTokenStats(stats *dto.DashboardStats) error {
	var total, active, expired, exhausted int64

	// 总 Token 数
	model.DB.Model(&model.Token{}).Count(&total)
	stats.TotalTokens = total

	// 启用的 Token
	model.DB.Model(&model.Token{}).Where("status = ?", 1).Count(&active)
	stats.ActiveTokens = active

	// 已过期 Token
	model.DB.Model(&model.Token{}).Where("status = ?", 3).Count(&expired)
	stats.ExpiredTokens = expired

	// 额度耗尽 Token
	model.DB.Model(&model.Token{}).Where("status = ?", 2).Count(&exhausted)
	stats.ExhaustedTokens = exhausted

	return nil
}

// fetchRequestStats 请求统计
func fetchRequestStats(stats *dto.DashboardStats) error {
	var total int64

	// 累计请求数
	model.LOG_DB.Model(&model.Log{}).Where("type = ?", 1).Count(&total)
	stats.TotalRequests = total

	// 今日请求数
	todayStart := time.Now().Truncate(24 * time.Hour).Unix()
	var todayReq, successReq int64

	model.LOG_DB.Model(&model.Log{}).
		Where("type = ? AND created_at >= ?", 1, todayStart).
		Count(&todayReq)
	stats.TodayRequests = todayReq

	// 今日成功/失败请求
	model.LOG_DB.Model(&model.Log{}).
		Where("type = ? AND created_at >= ? AND (code = 200 OR code = 0)", 1, todayStart).
		Count(&successReq)
	stats.SuccessRequests = successReq
	stats.FailedRequests = todayReq - successReq

	// 当前小时请求数
	hourStart := time.Now().Truncate(time.Hour).Unix()
	var hourlyReq int64
	model.LOG_DB.Model(&model.Log{}).
		Where("type = ? AND created_at >= ?", 1, hourStart).
		Count(&hourlyReq)
	stats.HourlyRequests = hourlyReq

	return nil
}

// fetchQuotaStats 额度统计
func fetchQuotaStats(stats *dto.DashboardStats) error {
	var totalQuota, usedQuota int64

	// 总额度（所有用户）
	model.DB.Model(&model.User{}).Select("COALESCE(SUM(quota), 0)").Scan(&totalQuota)
	stats.TotalQuota = totalQuota

	// 已使用额度
	model.DB.Model(&model.User{}).Select("COALESCE(SUM(used_quota), 0)").Scan(&usedQuota)
	stats.UsedQuota = usedQuota

	// 今日消耗额度
	todayStart := time.Now().Truncate(24 * time.Hour).Unix()
	var todayQuota int64
	model.LOG_DB.Model(&model.Log{}).
		Where("type = ? AND created_at >= ?", 1, todayStart).
		Select("COALESCE(SUM(quota), 0)").
		Scan(&todayQuota)
	stats.TodayQuota = todayQuota

	// 费用统计（假设 1 quota = $0.000001）
	stats.TotalCost = float64(usedQuota) / 1000000.0
	stats.TodayCost = float64(todayQuota) / 1000000.0

	return nil
}

// fetchChannelStats 渠道统计
func fetchChannelStats(stats *dto.DashboardStats) error {
	var total, enabled, disabled int64

	model.DB.Model(&model.Channel{}).Count(&total)
	stats.TotalChannels = total

	model.DB.Model(&model.Channel{}).Where("status = ?", 1).Count(&enabled)
	stats.EnabledChannels = enabled

	model.DB.Model(&model.Channel{}).Where("status != ?", 1).Count(&disabled)
	stats.DisabledChannels = disabled

	return nil
}

// fetchConcurrentStats 并发统计
func fetchConcurrentStats(ctx context.Context, stats *dto.DashboardStats) error {
	if !common.RedisEnabled {
		return nil
	}

	// 当前并发数（遍历所有 concurrent:* key）
	var totalConcurrent int64

	// 用户级并发
	userKeys, _ := common.RDB.Keys(ctx, "concurrent:user:*").Result()
	for _, key := range userKeys {
		count, _ := common.RDB.Get(ctx, key).Int()
		totalConcurrent += int64(count)
	}

	// Token 级并发
	tokenKeys, _ := common.RDB.Keys(ctx, "concurrent:token:*").Result()
	for _, key := range tokenKeys {
		count, _ := common.RDB.Get(ctx, key).Int()
		totalConcurrent += int64(count)
	}

	stats.CurrentConcurrent = totalConcurrent

	// 今日峰值并发（从 Redis 读取）
	peakKey := fmt.Sprintf("concurrent:peak:%s", time.Now().Format("2006-01-02"))
	peak, _ := common.RDB.Get(ctx, peakKey).Int()
	stats.TodayPeakConcurrent = int64(peak)

	// 更新峰值
	if totalConcurrent > int64(peak) {
		common.RDB.Set(ctx, peakKey, totalConcurrent, 24*time.Hour)
		stats.TodayPeakConcurrent = totalConcurrent
	}

	return nil
}

// fetchTopModels 获取 Top 5 模型使用统计
func fetchTopModels(stats *dto.DashboardStats) error {
	todayStart := time.Now().Truncate(24 * time.Hour).Unix()

	var results []struct {
		Model        string
		RequestCount int64
		QuotaUsed    int64
	}

	query := `
		SELECT
			model_name as model,
			COUNT(*) as request_count,
			COALESCE(SUM(quota), 0) as quota_used
		FROM logs
		WHERE type = 1 AND created_at >= ?
		GROUP BY model_name
		ORDER BY request_count DESC
		LIMIT 5
	`

	model.LOG_DB.Raw(query, todayStart).Scan(&results)

	stats.TopModels = make([]dto.ModelUsageStats, 0, len(results))
	for _, r := range results {
		stats.TopModels = append(stats.TopModels, dto.ModelUsageStats{
			ModelName:    r.Model,
			RequestCount: r.RequestCount,
			QuotaUsed:    r.QuotaUsed,
			Cost:         float64(r.QuotaUsed) / 1000000.0,
		})
	}

	return nil
}

// fetchTopUsers 获取 Top 10 用户使用排行
func fetchTopUsers(stats *dto.DashboardStats) error {
	todayStart := time.Now().Truncate(24 * time.Hour).Unix()

	var results []struct {
		UserId       int
		Username     string
		RequestCount int64
		QuotaUsed    int64
	}

	query := `
		SELECT
			l.user_id,
			u.username,
			COUNT(*) as request_count,
			COALESCE(SUM(l.quota), 0) as quota_used
		FROM logs l
		LEFT JOIN users u ON l.user_id = u.id
		WHERE l.type = 1 AND l.created_at >= ?
		GROUP BY l.user_id, u.username
		ORDER BY quota_used DESC
		LIMIT 10
	`

	model.LOG_DB.Raw(query, todayStart).Scan(&results)

	stats.TopUsers = make([]dto.UserUsageStats, 0, len(results))
	for _, r := range results {
		stats.TopUsers = append(stats.TopUsers, dto.UserUsageStats{
			UserId:       r.UserId,
			Username:     r.Username,
			RequestCount: r.RequestCount,
			QuotaUsed:    r.QuotaUsed,
			Cost:         float64(r.QuotaUsed) / 1000000.0,
		})
	}

	return nil
}

// fetchSystemStatus 获取系统状态
func fetchSystemStatus(ctx context.Context, stats *dto.DashboardStats) error {
	// CPU 和内存使用率
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	stats.SystemStatus.MemoryUsage = float64(m.Alloc) / float64(m.Sys) * 100

	// Redis 状态
	if common.RedisEnabled {
		_, err := common.RDB.Ping(ctx).Result()
		if err != nil {
			stats.SystemStatus.RedisStatus = "offline"
		} else {
			stats.SystemStatus.RedisStatus = "online"
		}
	} else {
		stats.SystemStatus.RedisStatus = "disabled"
	}

	// 数据库状态
	sqlDB, err := model.DB.DB()
	if err != nil || sqlDB.Ping() != nil {
		stats.SystemStatus.DBStatus = "offline"
	} else {
		stats.SystemStatus.DBStatus = "online"
	}

	return nil
}

// 缓存相关函数
func getDashboardStatsFromCache(ctx context.Context) (*dto.DashboardStats, error) {
	data, err := common.RDB.Get(ctx, "dashboard:stats").Result()
	if err != nil {
		return nil, err
	}

	var stats dto.DashboardStats
	if err := common.UnmarshalJsonStr(data, &stats); err != nil {
		return nil, err
	}

	return &stats, nil
}

func cacheDashboardStats(ctx context.Context, stats *dto.DashboardStats, ttl time.Duration) error {
	data, err := common.Marshal(stats)
	if err != nil {
		return err
	}

	return common.RDB.Set(ctx, "dashboard:stats", data, ttl).Err()
}
