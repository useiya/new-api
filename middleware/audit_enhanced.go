package middleware

import (
	"fmt"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

// 敏感操作类型
const (
	AuditActionPasswordChange  = "password_change"
	AuditActionEmailChange     = "email_change"
	AuditActionRoleChange      = "role_change"
	AuditActionPermissionGrant = "permission_grant"
	AuditActionDataExport      = "data_export"
	AuditActionDataDelete      = "data_delete"
	AuditActionAPIKeyCreate    = "api_key_create"
	AuditActionAPIKeyDelete    = "api_key_delete"
	AuditAction2FADisable      = "2fa_disable"
)

// 异常行为检测器
type AnomalyDetector struct {
	mu            sync.RWMutex
	loginFailures map[string]*failureTracker // IP -> tracker
	rateLimitHits map[string]*rateLimitTracker
}

type failureTracker struct {
	count     int
	lastTime  time.Time
	usernames []string
}

type rateLimitTracker struct {
	count    int
	lastTime time.Time
}

var anomalyDetector = &AnomalyDetector{
	loginFailures: make(map[string]*failureTracker),
	rateLimitHits: make(map[string]*rateLimitTracker),
}

// TrackLoginFailure 追踪登录失败
func TrackLoginFailure(ip, username string) {
	anomalyDetector.mu.Lock()
	defer anomalyDetector.mu.Unlock()

	tracker, exists := anomalyDetector.loginFailures[ip]
	if !exists {
		tracker = &failureTracker{
			usernames: make([]string, 0),
		}
		anomalyDetector.loginFailures[ip] = tracker
	}

	// 检查是否在时间窗口内（10 分钟）
	if time.Since(tracker.lastTime) > 10*time.Minute {
		tracker.count = 0
		tracker.usernames = make([]string, 0)
	}

	tracker.count++
	tracker.lastTime = time.Now()
	tracker.usernames = append(tracker.usernames, username)

	// 异常检测：10 分钟内失败 10 次
	if tracker.count >= 10 {
		AlertAnomalousActivity(
			"high_login_failures",
			fmt.Sprintf("IP %s has %d login failures in 10 minutes", ip, tracker.count),
			map[string]interface{}{
				"ip":        ip,
				"count":     tracker.count,
				"usernames": tracker.usernames,
			},
		)
	}
}

// TrackRateLimitHit 追踪限流触发
func TrackRateLimitHit(ip, endpoint string) {
	anomalyDetector.mu.Lock()
	defer anomalyDetector.mu.Unlock()

	key := fmt.Sprintf("%s:%s", ip, endpoint)
	tracker, exists := anomalyDetector.rateLimitHits[key]
	if !exists {
		tracker = &rateLimitTracker{}
		anomalyDetector.rateLimitHits[key] = tracker
	}

	// 检查是否在时间窗口内（1 小时）
	if time.Since(tracker.lastTime) > 1*time.Hour {
		tracker.count = 0
	}

	tracker.count++
	tracker.lastTime = time.Now()

	// 异常检测：1 小时内触发限流 50 次
	if tracker.count >= 50 {
		AlertAnomalousActivity(
			"excessive_rate_limit_hits",
			fmt.Sprintf("IP %s hit rate limit %d times in 1 hour for %s", ip, tracker.count, endpoint),
			map[string]interface{}{
				"ip":       ip,
				"endpoint": endpoint,
				"count":    tracker.count,
			},
		)
	}

	// 记录 Prometheus 指标
	RecordRateLimitReject(endpoint, "anomaly")
}

// AlertAnomalousActivity 异常活动告警
func AlertAnomalousActivity(alertType, message string, metadata map[string]interface{}) {
	// 记录日志
	common.SysLog(fmt.Sprintf("[ANOMALY] %s: %s", alertType, message))

	// TODO: 发送告警到 Slack/Email/PagerDuty
	// 示例：
	// sendSlackAlert(alertType, message, metadata)

	// 记录 Prometheus 指标
	if metricsEnabled {
		// anomaly_alerts_total{type="high_login_failures"} ++
	}
}

// AuditSensitiveOperation 审计敏感操作中间件
func AuditSensitiveOperation(action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取用户信息
		userId, exists := c.Get("id")
		if !exists {
			c.Next()
			return
		}

		username, _ := c.Get("username")
		ip := GetClientIP(c)

		// 记录操作开始
		startTime := time.Now()

		// 处理请求
		c.Next()

		// 记录操作结果
		duration := time.Since(startTime)
		status := c.Writer.Status()

		logData := map[string]interface{}{
			"action":   action,
			"user_id":  userId,
			"username": username,
			"ip":       ip,
			"status":   status,
			"duration": duration.Milliseconds(),
			"time":     time.Now().Format(time.RFC3339),
		}

		// 记录敏感操作
		common.SysLog(fmt.Sprintf("[SENSITIVE] User %v performed %s from %s (status: %d)", userId, action, ip, status))

		// TODO: 写入专门的审计日志表
		// model.CreateAuditLog(logData)

		// 特殊操作额外告警
		if action == AuditAction2FADisable || action == AuditActionPermissionGrant {
			AlertAnomalousActivity(
				"sensitive_operation",
				fmt.Sprintf("User %v performed sensitive operation: %s", userId, action),
				logData,
			)
		}
	}
}

// DetectBruteForce 暴力破解检测
func DetectBruteForce() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := GetClientIP(c)
		path := c.Request.URL.Path

		// 只检测登录相关端点
		if path != "/api/user/login" && path != "/api/user/login/2fa" {
			c.Next()
			return
		}

		c.Next()

		// 检查响应状态
		if c.Writer.Status() == 401 || c.Writer.Status() == 403 {
			username := c.PostForm("username")
			if username == "" {
				// 从 JSON 获取
				var body map[string]interface{}
				if err := c.ShouldBindBodyWith(&body, binding.JSON); err == nil {
					if val, ok := body["username"].(string); ok {
						username = val
					}
				}
			}

			TrackLoginFailure(ip, username)
		}
	}
}

// CleanupAnomalyData 清理过期的异常检测数据（定期调用）
func CleanupAnomalyData() {
	anomalyDetector.mu.Lock()
	defer anomalyDetector.mu.Unlock()

	now := time.Now()

	// 清理 10 分钟前的登录失败记录
	for ip, tracker := range anomalyDetector.loginFailures {
		if now.Sub(tracker.lastTime) > 10*time.Minute {
			delete(anomalyDetector.loginFailures, ip)
		}
	}

	// 清理 1 小时前的限流记录
	for key, tracker := range anomalyDetector.rateLimitHits {
		if now.Sub(tracker.lastTime) > 1*time.Hour {
			delete(anomalyDetector.rateLimitHits, key)
		}
	}
}

var metricsEnabled = true

// StartAnomalyCleanup 启动异常数据清理任务
func StartAnomalyCleanup() {
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()

		for range ticker.C {
			CleanupAnomalyData()
		}
	}()

	common.SysLog("Anomaly detection and cleanup started")
}
