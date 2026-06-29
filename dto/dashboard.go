package dto

// DashboardStats 仪表板统计数据
type DashboardStats struct {
	// 用户统计
	TotalUsers       int64 `json:"total_users"`        // 总用户数
	TodayNewUsers    int64 `json:"today_new_users"`    // 今日新增用户
	ActiveUsers      int64 `json:"active_users"`       // 今日活跃用户
	EnabledUsers     int64 `json:"enabled_users"`      // 启用状态用户
	DisabledUsers    int64 `json:"disabled_users"`     // 禁用状态用户

	// Token 统计
	TotalTokens      int64 `json:"total_tokens"`       // 总 Token 数
	ActiveTokens     int64 `json:"active_tokens"`      // 启用状态 Token
	ExpiredTokens    int64 `json:"expired_tokens"`     // 已过期 Token
	ExhaustedTokens  int64 `json:"exhausted_tokens"`   // 额度耗尽 Token

	// 请求统计
	TotalRequests    int64 `json:"total_requests"`     // 累计请求数
	TodayRequests    int64 `json:"today_requests"`     // 今日请求数
	HourlyRequests   int64 `json:"hourly_requests"`    // 当前小时请求数
	SuccessRequests  int64 `json:"success_requests"`   // 今日成功请求
	FailedRequests   int64 `json:"failed_requests"`    // 今日失败请求

	// 额度统计
	TotalQuota       int64   `json:"total_quota"`        // 总额度
	UsedQuota        int64   `json:"used_quota"`         // 已使用额度
	RemainingQuota   int64   `json:"remaining_quota"`    // 剩余额度
	TodayQuota       int64   `json:"today_quota"`        // 今日消耗额度

	// 费用统计（美元）
	TotalCost        float64 `json:"total_cost"`         // 累计费用
	TodayCost        float64 `json:"today_cost"`         // 今日费用

	// 渠道统计
	TotalChannels    int64 `json:"total_channels"`     // 总渠道数
	EnabledChannels  int64 `json:"enabled_channels"`   // 启用渠道
	DisabledChannels int64 `json:"disabled_channels"`  // 禁用渠道

	// 并发统计（实时）
	CurrentConcurrent int64 `json:"current_concurrent"` // 当前并发数
	TodayPeakConcurrent int64 `json:"today_peak_concurrent"` // 今日峰值并发

	// 模型使用统计（Top 5）
	TopModels []ModelUsageStats `json:"top_models"`

	// 用户使用排行（Top 10）
	TopUsers []UserUsageStats `json:"top_users"`

	// 系统状态
	SystemStatus SystemStatus `json:"system_status"`

	// 数据更新时间
	UpdatedAt string `json:"updated_at"` // ISO 8601 格式
	CacheHit  bool   `json:"cache_hit"`  // 是否命中缓存
}

// ModelUsageStats 模型使用统计
type ModelUsageStats struct {
	ModelName    string  `json:"model_name"`
	RequestCount int64   `json:"request_count"`
	QuotaUsed    int64   `json:"quota_used"`
	Cost         float64 `json:"cost"`
}

// UserUsageStats 用户使用统计
type UserUsageStats struct {
	UserId       int     `json:"user_id"`
	Username     string  `json:"username"`
	RequestCount int64   `json:"request_count"`
	QuotaUsed    int64   `json:"quota_used"`
	Cost         float64 `json:"cost"`
}

// SystemStatus 系统状态
type SystemStatus struct {
	CPUUsage    float64 `json:"cpu_usage"`     // CPU 使用率 (%)
	MemoryUsage float64 `json:"memory_usage"`  // 内存使用率 (%)
	RedisStatus string  `json:"redis_status"`  // Redis 状态: online/offline
	DBStatus    string  `json:"db_status"`     // 数据库状态: online/offline
}
