package constant

var StreamingTimeout int
var DifyDebug bool
var MaxFileDownloadMB int
var StreamScannerMaxBufferMB int
var ForceStreamOption bool
var CountToken bool
var GetMediaToken bool
var GetMediaTokenNotStream bool
var UpdateTask bool
var MaxRequestBodyMB int
var AnonymousRequestBodyLimitKB int
var AzureDefaultAPIVersion string
var NotifyLimitCount int
var NotificationLimitDurationMinute int
var GenerateDefaultToken bool
var ErrorLogEnabled bool
var TaskQueryLimit int
var TaskTimeoutMinutes int
var TaskPollingInterval int
var TaskItemInterval int
var TaskBatchSize int
var TaskConcurrentWorkers int

// GeoIP 地理位置过滤配置
var GeoFilterEnabled bool
var GeoFilterMode string         // "blacklist" 或 "whitelist"
var GeoBlockedCountries []string // 黑名单国家代码（ISO 3166-1 alpha-2）
var GeoAllowedCountries []string // 白名单国家代码（ISO 3166-1 alpha-2）
var GeoIPSourceURL string
var GeoIPAutoUpdateEnabled bool
var GeoIPUpdateIntervalHours int
var GeoIPCacheTTLSeconds int

// temporary variable for sora patch, will be removed in future
var TaskPricePatches []string

// TrustedRedirectDomains is a list of trusted domains for redirect URL validation.
// Domains support subdomain matching (e.g., "example.com" matches "sub.example.com").
var TrustedRedirectDomains []string
