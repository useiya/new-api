package common

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/constant"
)

var (
	Port         = flag.Int("port", 3000, "the listening port")
	PrintVersion = flag.Bool("version", false, "print version and exit")
	PrintHelp    = flag.Bool("help", false, "print help and exit")
	LogDir       = flag.String("log-dir", "./logs", "specify the log directory")
)

func printHelp() {
	fmt.Println("NewAPI(Based OneAPI) " + Version + " - The next-generation LLM gateway and AI asset management system supports multiple languages.")
	fmt.Println("Original Project: OneAPI by JustSong - https://github.com/songquanpeng/one-api")
	fmt.Println("Maintainer: QuantumNous - https://github.com/QuantumNous/new-api")
	fmt.Println("Usage: newapi [--port <port>] [--log-dir <log directory>] [--version] [--help]")
}

func InitEnv() {
	flag.Parse()

	envVersion := os.Getenv("VERSION")
	if envVersion != "" {
		Version = envVersion
	}

	if *PrintVersion {
		fmt.Println(Version)
		os.Exit(0)
	}

	if *PrintHelp {
		printHelp()
		os.Exit(0)
	}

	if os.Getenv("SESSION_SECRET") != "" {
		ss := os.Getenv("SESSION_SECRET")
		if ss == "random_string" {
			log.Println("WARNING: SESSION_SECRET is set to the default value 'random_string', please change it to a random string.")
			log.Println("警告：SESSION_SECRET被设置为默认值'random_string'，请修改为随机字符串。")
			log.Fatal("Please set SESSION_SECRET to a random string.")
		} else {
			SessionSecret = ss
			// 验证密钥强度
			ValidateSecret("SESSION_SECRET", SessionSecret)
		}
	}
	if os.Getenv("CRYPTO_SECRET") != "" {
		CryptoSecret = os.Getenv("CRYPTO_SECRET")
		// 验证密钥强度
		ValidateSecret("CRYPTO_SECRET", CryptoSecret)
	} else {
		CryptoSecret = SessionSecret
		log.Println("WARNING: CRYPTO_SECRET not set, using SESSION_SECRET")
	}

	// 检查两个密钥是否相同
	if SessionSecret == CryptoSecret {
		log.Println("WARNING: SESSION_SECRET and CRYPTO_SECRET should be different for better security")
	}
	if os.Getenv("SQLITE_PATH") != "" {
		SQLitePath = os.Getenv("SQLITE_PATH")
	}
	if *LogDir != "" {
		var err error
		*LogDir, err = filepath.Abs(*LogDir)
		if err != nil {
			log.Fatal(err)
		}
		if _, err := os.Stat(*LogDir); os.IsNotExist(err) {
			err = os.Mkdir(*LogDir, 0777)
			if err != nil {
				log.Fatal(err)
			}
		}
	}

	// Initialize variables from constants.go that were using environment variables
	DebugEnabled = os.Getenv("DEBUG") == "true"
	MemoryCacheEnabled = os.Getenv("MEMORY_CACHE_ENABLED") == "true"
	IsMasterNode = os.Getenv("NODE_TYPE") != "slave"
	initNodeNameIdentity()

	// 生产/商用默认环境强制禁止跳过 TLS 验证。仅在明确 local/dev/test 时允许。
	if IsProductionLike() {
		if os.Getenv("TLS_INSECURE_SKIP_VERIFY") == "true" {
			log.Fatal("TLS_INSECURE_SKIP_VERIFY is forbidden in production-like environment")
		}
	}

	TLSInsecureSkipVerify = GetEnvOrDefaultBool("TLS_INSECURE_SKIP_VERIFY", false)
	if TLSInsecureSkipVerify {
		log.Println("WARNING: TLS certificate verification is disabled")
		if tr, ok := http.DefaultTransport.(*http.Transport); ok && tr != nil {
			if tr.TLSClientConfig != nil {
				tr.TLSClientConfig.InsecureSkipVerify = true
			} else {
				tr.TLSClientConfig = InsecureTLSConfig
			}
		}
	}
	SMTPStartTLSEnabled = GetEnvOrDefaultBool("SMTP_STARTTLS_ENABLE", GetEnvOrDefaultBool("SMTP_STARTTLS_ENABLED", false))
	SMTPInsecureSkipVerify = GetEnvOrDefaultBool("SMTP_INSECURE_SKIP_VERIFY", GetEnvOrDefaultBool("SMTP_TLS_INSECURE_SKIP_VERIFY", false))

	// Parse requestInterval and set RequestInterval
	requestInterval, _ = strconv.Atoi(os.Getenv("POLLING_INTERVAL"))
	RequestInterval = time.Duration(requestInterval) * time.Second

	// Initialize variables with GetEnvOrDefault
	SyncFrequency = GetEnvOrDefault("SYNC_FREQUENCY", 60)
	BatchUpdateInterval = GetEnvOrDefault("BATCH_UPDATE_INTERVAL", 5)
	BatchUpdateEnabled = GetEnvOrDefaultBool("BATCH_UPDATE_ENABLED", false)
	RelayTimeout = GetEnvOrDefault("RELAY_TIMEOUT", 0)
	RelayIdleConnTimeout = GetEnvOrDefault("RELAY_IDLE_CONN_TIMEOUT", 90)
	RelayMaxIdleConns = GetEnvOrDefault("RELAY_MAX_IDLE_CONNS", 500)
	RelayMaxIdleConnsPerHost = GetEnvOrDefault("RELAY_MAX_IDLE_CONNS_PER_HOST", 100)

	// Initialize string variables with GetEnvOrDefaultString
	GeminiSafetySetting = GetEnvOrDefaultString("GEMINI_SAFETY_SETTING", "BLOCK_NONE")
	CohereSafetySetting = GetEnvOrDefaultString("COHERE_SAFETY_SETTING", "NONE")

	// Initialize rate limit variables
	GlobalApiRateLimitEnable = GetEnvOrDefaultBool("GLOBAL_API_RATE_LIMIT_ENABLE", true)
	GlobalApiRateLimitNum = GetEnvOrDefault("GLOBAL_API_RATE_LIMIT", 1200)
	GlobalApiRateLimitDuration = int64(GetEnvOrDefault("GLOBAL_API_RATE_LIMIT_DURATION", 180))

	GlobalWebRateLimitEnable = GetEnvOrDefaultBool("GLOBAL_WEB_RATE_LIMIT_ENABLE", true)
	GlobalWebRateLimitNum = GetEnvOrDefault("GLOBAL_WEB_RATE_LIMIT", 600)
	GlobalWebRateLimitDuration = int64(GetEnvOrDefault("GLOBAL_WEB_RATE_LIMIT_DURATION", 180))

	CriticalRateLimitEnable = GetEnvOrDefaultBool("CRITICAL_RATE_LIMIT_ENABLE", true)
	CriticalRateLimitNum = GetEnvOrDefault("CRITICAL_RATE_LIMIT", 60)
	CriticalRateLimitDuration = int64(GetEnvOrDefault("CRITICAL_RATE_LIMIT_DURATION", 20*60))

	LoginRateLimitNum = GetEnvOrDefault("LOGIN_RATE_LIMIT", 20)
	LoginRateLimitDuration = int64(GetEnvOrDefault("LOGIN_RATE_LIMIT_DURATION", 10*60))
	RegisterRateLimitNum = GetEnvOrDefault("REGISTER_RATE_LIMIT", 10)
	RegisterRateLimitDuration = int64(GetEnvOrDefault("REGISTER_RATE_LIMIT_DURATION", 60*60))
	PasswordResetRateLimitNum = GetEnvOrDefault("PASSWORD_RESET_RATE_LIMIT", 5)
	PasswordResetRateLimitDuration = int64(GetEnvOrDefault("PASSWORD_RESET_RATE_LIMIT_DURATION", 60*60))

	SearchRateLimitEnable = GetEnvOrDefaultBool("SEARCH_RATE_LIMIT_ENABLE", true)
	SearchRateLimitNum = GetEnvOrDefault("SEARCH_RATE_LIMIT", 60)
	SearchRateLimitDuration = int64(GetEnvOrDefault("SEARCH_RATE_LIMIT_DURATION", 60))

	RelayRateLimitEnabled = GetEnvOrDefaultBool("RELAY_RATE_LIMIT_ENABLE", true)
	RelayPreAuthRateLimitNum = GetEnvOrDefault("RELAY_PREAUTH_RATE_LIMIT_NUM", 600)
	RelayPreAuthRateLimitDuration = int64(GetEnvOrDefault("RELAY_PREAUTH_RATE_LIMIT_DURATION", 60))
	RelayModelsRateLimitNum = GetEnvOrDefault("RELAY_MODELS_RATE_LIMIT_NUM", 300)
	RelayModelsRateLimitDuration = int64(GetEnvOrDefault("RELAY_MODELS_RATE_LIMIT_DURATION", 60))
	RelayTextRateLimitNum = GetEnvOrDefault("RELAY_TEXT_RATE_LIMIT_NUM", 300)
	RelayTextRateLimitDuration = int64(GetEnvOrDefault("RELAY_TEXT_RATE_LIMIT_DURATION", 60))
	RelayEmbeddingRateLimitNum = GetEnvOrDefault("RELAY_EMBEDDING_RATE_LIMIT_NUM", 300)
	RelayEmbeddingRateLimitDuration = int64(GetEnvOrDefault("RELAY_EMBEDDING_RATE_LIMIT_DURATION", 60))
	RelayImageRateLimitNum = GetEnvOrDefault("RELAY_IMAGE_RATE_LIMIT_NUM", 60)
	RelayImageRateLimitDuration = int64(GetEnvOrDefault("RELAY_IMAGE_RATE_LIMIT_DURATION", 60))
	RelayAudioRateLimitNum = GetEnvOrDefault("RELAY_AUDIO_RATE_LIMIT_NUM", 60)
	RelayAudioRateLimitDuration = int64(GetEnvOrDefault("RELAY_AUDIO_RATE_LIMIT_DURATION", 60))
	RelayRealtimeRateLimitNum = GetEnvOrDefault("RELAY_REALTIME_RATE_LIMIT_NUM", 30)
	RelayRealtimeRateLimitDuration = int64(GetEnvOrDefault("RELAY_REALTIME_RATE_LIMIT_DURATION", 60))
	RelayTaskRateLimitNum = GetEnvOrDefault("RELAY_TASK_RATE_LIMIT_NUM", 60)
	RelayTaskRateLimitDuration = int64(GetEnvOrDefault("RELAY_TASK_RATE_LIMIT_DURATION", 60))
	RelayGlobalConcurrentRequests = GetEnvOrDefault("RELAY_GLOBAL_CONCURRENT_REQUESTS", 0)
	RelayDownstreamEnabled = GetEnvOrDefaultBool("RELAY_DOWNSTREAM_ENABLE", true)

	RelayRequestBodyLimitEnabled = GetEnvOrDefaultBool("RELAY_REQUEST_BODY_LIMIT_ENABLE", true)
	RelayModelsBodyLimitMB = GetEnvOrDefault("RELAY_MODELS_BODY_LIMIT_MB", 1)
	RelayTextBodyLimitMB = GetEnvOrDefault("RELAY_TEXT_BODY_LIMIT_MB", 32)
	RelayEmbeddingBodyLimitMB = GetEnvOrDefault("RELAY_EMBEDDING_BODY_LIMIT_MB", 16)
	RelayImageBodyLimitMB = GetEnvOrDefault("RELAY_IMAGE_BODY_LIMIT_MB", 64)
	RelayAudioBodyLimitMB = GetEnvOrDefault("RELAY_AUDIO_BODY_LIMIT_MB", 128)
	RelayRealtimeBodyLimitMB = GetEnvOrDefault("RELAY_REALTIME_BODY_LIMIT_MB", 16)
	RelayTaskBodyLimitMB = GetEnvOrDefault("RELAY_TASK_BODY_LIMIT_MB", 64)

	CompressedRequestGuardEnabled = GetEnvOrDefaultBool("COMPRESSED_REQUEST_GUARD_ENABLE", true)
	CompressedRequestMaxRatio = GetEnvOrDefault("COMPRESSED_REQUEST_MAX_RATIO", 80)

	RelayActiveConnectionLimitEnabled = GetEnvOrDefaultBool("RELAY_ACTIVE_CONNECTION_LIMIT_ENABLE", true)
	RelayRealtimeActiveConnLimit = GetEnvOrDefault("RELAY_REALTIME_ACTIVE_CONN_LIMIT", 10)
	RelayStreamActiveConnLimit = GetEnvOrDefault("RELAY_STREAM_ACTIVE_CONN_LIMIT", 50)

	RelayAttackModeEnabled = GetEnvOrDefaultBool("RELAY_ATTACK_MODE_ENABLE", false)
	AttackModeRateLimitPercent = GetEnvOrDefault("ATTACK_MODE_RATE_LIMIT_PERCENT", 50)
	AttackModeBodyLimitPercent = GetEnvOrDefault("ATTACK_MODE_BODY_LIMIT_PERCENT", 50)
	AttackModeActiveConnLimitPercent = GetEnvOrDefault("ATTACK_MODE_ACTIVE_CONN_LIMIT_PERCENT", 50)
	AttackModeCompressedMaxRatio = GetEnvOrDefault("ATTACK_MODE_COMPRESSED_MAX_RATIO", 20)
	AttackModeResponseBodyLimitMB = GetEnvOrDefault("ATTACK_MODE_RESPONSE_BODY_LIMIT_MB", 0)
	AttackModeDisableModels = GetEnvOrDefaultBool("ATTACK_MODE_DISABLE_MODELS", false)
	RequireRedisForPublicRelay = GetEnvOrDefaultBool("REQUIRE_REDIS_FOR_PUBLIC_RELAY", false)
	initConstantEnv()
}

func initConstantEnv() {
	constant.StreamingTimeout = GetEnvOrDefault("STREAMING_TIMEOUT", 300)
	constant.DifyDebug = GetEnvOrDefaultBool("DIFY_DEBUG", true)
	constant.MaxFileDownloadMB = GetEnvOrDefault("MAX_FILE_DOWNLOAD_MB", 64)
	constant.StreamScannerMaxBufferMB = GetEnvOrDefault("STREAM_SCANNER_MAX_BUFFER_MB", 128)
	// MaxRequestBodyMB 请求体最大大小（解压后），用于防止超大请求/zip bomb导致内存暴涨
	constant.MaxRequestBodyMB = GetEnvOrDefault("MAX_REQUEST_BODY_MB", 128)
	constant.AnonymousRequestBodyLimitKB = GetEnvOrDefault("ANONYMOUS_REQUEST_BODY_LIMIT_KB", 512)
	// ForceStreamOption 覆盖请求参数，强制返回usage信息
	constant.ForceStreamOption = GetEnvOrDefaultBool("FORCE_STREAM_OPTION", true)
	constant.CountToken = GetEnvOrDefaultBool("CountToken", true)
	constant.GetMediaToken = GetEnvOrDefaultBool("GET_MEDIA_TOKEN", true)
	constant.GetMediaTokenNotStream = GetEnvOrDefaultBool("GET_MEDIA_TOKEN_NOT_STREAM", false)
	constant.UpdateTask = GetEnvOrDefaultBool("UPDATE_TASK", true)
	constant.AzureDefaultAPIVersion = GetEnvOrDefaultString("AZURE_DEFAULT_API_VERSION", "2025-04-01-preview")
	constant.NotifyLimitCount = GetEnvOrDefault("NOTIFY_LIMIT_COUNT", 2)
	constant.NotificationLimitDurationMinute = GetEnvOrDefault("NOTIFICATION_LIMIT_DURATION_MINUTE", 10)
	// GenerateDefaultToken 是否生成初始令牌，默认关闭。
	constant.GenerateDefaultToken = GetEnvOrDefaultBool("GENERATE_DEFAULT_TOKEN", false)
	// 是否启用错误日志
	constant.ErrorLogEnabled = GetEnvOrDefaultBool("ERROR_LOG_ENABLED", false)
	// 任务轮询时查询的最大数量
	constant.TaskQueryLimit = GetEnvOrDefault("TASK_QUERY_LIMIT", 1000)
	// 异步任务超时时间（分钟），超过此时间未完成的任务将被标记为失败并退款。0 表示禁用。
	constant.TaskTimeoutMinutes = GetEnvOrDefault("TASK_TIMEOUT_MINUTES", 1440)
	// 任务轮询主循环间隔（秒）
	constant.TaskPollingInterval = GetEnvOrDefault("TASK_POLLING_INTERVAL", 15)
	// 单个任务处理间隔（毫秒）
	constant.TaskItemInterval = GetEnvOrDefault("TASK_ITEM_INTERVAL", 1000)
	// 每批处理的任务数量
	constant.TaskBatchSize = GetEnvOrDefault("TASK_BATCH_SIZE", 100)
	// 并发处理任务的 worker 数量
	constant.TaskConcurrentWorkers = GetEnvOrDefault("TASK_CONCURRENT_WORKERS", 5)

	// IP 地理位置过滤配置
	constant.GeoFilterEnabled = GetEnvOrDefaultBool("GEO_FILTER_ENABLED", false)
	constant.GeoFilterMode = GetEnvOrDefaultString("GEO_FILTER_MODE", "blacklist")
	constant.GeoIPSourceURL = GetEnvOrDefaultString("GEOIP_SOURCE_URL", "")
	constant.GeoIPAutoUpdateEnabled = GetEnvOrDefaultBool("GEOIP_AUTO_UPDATE_ENABLED", false)
	constant.GeoIPUpdateIntervalHours = GetEnvOrDefault("GEOIP_UPDATE_INTERVAL_HOURS", 168)
	constant.GeoIPCacheTTLSeconds = GetEnvOrDefault("GEOIP_CACHE_TTL_SECONDS", 300)

	// 解析黑名单国家代码（逗号分隔）
	blockedStr := GetEnvOrDefaultString("GEO_BLOCKED_COUNTRIES", "")
	if blockedStr != "" {
		countries := strings.Split(blockedStr, ",")
		for _, c := range countries {
			trimmed := strings.TrimSpace(c)
			if trimmed != "" {
				constant.GeoBlockedCountries = append(constant.GeoBlockedCountries, strings.ToUpper(trimmed))
			}
		}
	}

	// 解析白名单国家代码（逗号分隔）
	allowedStr := GetEnvOrDefaultString("GEO_ALLOWED_COUNTRIES", "")
	if allowedStr != "" {
		countries := strings.Split(allowedStr, ",")
		for _, c := range countries {
			trimmed := strings.TrimSpace(c)
			if trimmed != "" {
				constant.GeoAllowedCountries = append(constant.GeoAllowedCountries, strings.ToUpper(trimmed))
			}
		}
	}

	soraPatchStr := GetEnvOrDefaultString("TASK_PRICE_PATCH", "")
	if soraPatchStr != "" {
		var taskPricePatches []string
		soraPatches := strings.Split(soraPatchStr, ",")
		for _, patch := range soraPatches {
			trimmedPatch := strings.TrimSpace(patch)
			if trimmedPatch != "" {
				taskPricePatches = append(taskPricePatches, trimmedPatch)
			}
		}
		constant.TaskPricePatches = taskPricePatches
	}

	// Initialize trusted redirect domains for URL validation
	trustedDomainsStr := GetEnvOrDefaultString("TRUSTED_REDIRECT_DOMAINS", "")
	var trustedDomains []string
	domains := strings.Split(trustedDomainsStr, ",")
	for _, domain := range domains {
		trimmedDomain := strings.TrimSpace(domain)
		if trimmedDomain != "" {
			// Normalize domain to lowercase
			trustedDomains = append(trustedDomains, strings.ToLower(trimmedDomain))
		}
	}
	constant.TrustedRedirectDomains = trustedDomains
}
