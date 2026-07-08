package middleware

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

const (
	// 会话空闲超时时间（7 天无活动）
	SessionIdleTimeout = 7 * 24 * time.Hour

	// 会话绝对超时时间（30 天）
	SessionAbsoluteTimeout = 30 * 24 * time.Hour

	// Session key 常量
	sessionKeyLastActivity = "last_activity"
	sessionKeyCreatedAt    = "created_at"
	sessionKeyUserId       = "id"
	SessionKeyID           = "session_uuid"
)

func shouldContinueFrontendRequestAfterSessionError(c *gin.Context) bool {
	if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
		return false
	}

	path := c.Request.URL.Path
	if strings.HasPrefix(path, "/api/") || strings.HasPrefix(path, "/v1/") || path == "/metrics" {
		return false
	}

	return strings.Contains(c.GetHeader("Accept"), "text/html")
}

func handleSessionUnauthorized(c *gin.Context, session sessions.Session, message string) {
	session.Clear()
	_ = session.Save()

	if shouldContinueFrontendRequestAfterSessionError(c) {
		c.Next()
		return
	}

	c.JSON(http.StatusUnauthorized, gin.H{
		"success": false,
		"message": message,
	})
	c.Abort()
}

func isLoginSessionEndpoint(c *gin.Context) bool {
	path := c.Request.URL.Path
	switch path {
	case "/api/user/login",
		"/api/user/login/2fa",
		"/api/user/passkey/login/finish",
		"/api/oauth/wechat",
		"/api/oauth/telegram/login":
		return true
	default:
		if !strings.HasPrefix(path, "/api/oauth/") {
			return false
		}
		provider := strings.TrimPrefix(path, "/api/oauth/")
		return provider != "" && !strings.Contains(provider, "/") && provider != "state"
	}
}

// SessionActivityCheck 会话活跃度检查中间件
// 检查会话空闲超时和绝对超时
func SessionActivityCheck() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)

		// Login endpoints replace any existing cookie session. An expired stale
		// session must not block the user from re-authenticating.
		if isLoginSessionEndpoint(c) {
			c.Next()
			return
		}

		// 获取用户 ID，如果未登录则跳过
		userId := session.Get(sessionKeyUserId)
		if userId == nil {
			c.Next()
			return
		}

		now := time.Now()

		// 检查会话创建时间（绝对超时）
		createdAtInterface := session.Get(sessionKeyCreatedAt)
		if createdAtInterface != nil {
			createdAt, ok := createdAtInterface.(time.Time)
			if !ok {
				// 类型断言失败，尝试解析
				if createdAtStr, ok := createdAtInterface.(string); ok {
					createdAt, _ = time.Parse(time.RFC3339, createdAtStr)
				}
			}

			// 检查绝对超时（30 天）
			if !createdAt.IsZero() && now.Sub(createdAt) > SessionAbsoluteTimeout {
				common.SysLog("Session absolute timeout for user " + strconv.Itoa(userId.(int)))
				handleSessionUnauthorized(c, session, "Session expired. Please login again.")
				return
			}
		} else {
			// 首次访问，设置创建时间
			session.Set(sessionKeyCreatedAt, now)
		}

		// 检查最后活跃时间（空闲超时）
		lastActivityInterface := session.Get(sessionKeyLastActivity)
		if lastActivityInterface != nil {
			lastActivity, ok := lastActivityInterface.(time.Time)
			if !ok {
				// 类型断言失败，尝试解析
				if lastActivityStr, ok := lastActivityInterface.(string); ok {
					lastActivity, _ = time.Parse(time.RFC3339, lastActivityStr)
				}
			}

			// 检查空闲超时（7 天）
			if !lastActivity.IsZero() && now.Sub(lastActivity) > SessionIdleTimeout {
				common.SysLog("Session idle timeout for user " + strconv.Itoa(userId.(int)))
				handleSessionUnauthorized(c, session, "Session expired due to inactivity. Please login again.")
				return
			}
		}

		// 更新最后活跃时间
		session.Set(sessionKeyLastActivity, now)
		_ = session.Save()

		c.Next()
	}
}
