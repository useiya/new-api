package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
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

// SessionActivityCheck 会话活跃度检查中间件
// 检查会话空闲超时和绝对超时
func SessionActivityCheck() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)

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
				session.Clear()
				_ = session.Save()
				c.JSON(http.StatusUnauthorized, gin.H{
					"success": false,
					"message": "Session expired. Please login again.",
				})
				c.Abort()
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
				session.Clear()
				_ = session.Save()
				c.JSON(http.StatusUnauthorized, gin.H{
					"success": false,
					"message": "Session expired due to inactivity. Please login again.",
				})
				c.Abort()
				return
			}
		}

		// 更新最后活跃时间
		session.Set(sessionKeyLastActivity, now)
		_ = session.Save()

		c.Next()
	}
}

// ConcurrentSessionLimit 并发会话限制
// 限制每个用户同时登录的设备数量
func ConcurrentSessionLimit(maxSessions int) gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)

		// 获取用户 ID，如果未登录则跳过
		userId := session.Get(sessionKeyUserId)
		if userId == nil {
			c.Next()
			return
		}

		userIdInt, ok := userId.(int)
		if !ok {
			c.Next()
			return
		}

		// 获取当前会话 ID。cookie store does not guarantee a stable
		// gorilla session ID, so login writes a cryptographically random
		// session UUID and the limiter keys off that value.
		sessionId, _ := session.Get(SessionKeyID).(string)
		if sessionId == "" {
			c.Next()
			return
		}

		// Redis 存储活跃会话列表
		if common.RedisEnabled {
			ctx := context.Background()
			redisKey := "user_sessions:" + strconv.Itoa(userIdInt)

			// 获取当前活跃会话
			sessions, err := common.RDB.SMembers(ctx, redisKey).Result()
			if err == nil && len(sessions) >= maxSessions {
				// 检查当前 session 是否在列表中
				isCurrentSession := false
				for _, s := range sessions {
					if s == sessionId {
						isCurrentSession = true
						break
					}
				}

				// 如果当前 session 不在列表中，说明超过限制
				if !isCurrentSession {
					c.JSON(http.StatusUnauthorized, gin.H{
						"success": false,
						"message": "Maximum concurrent sessions exceeded. Please logout from other devices.",
					})
					c.Abort()
					return
				}
			}

			// 添加当前会话到 Redis（使用 SADD，自动去重）
			common.RDB.SAdd(ctx, redisKey, sessionId)

			// 设置过期时间（与会话超时一致）
			common.RDB.Expire(ctx, redisKey, SessionAbsoluteTimeout)
		}

		c.Next()
	}
}

// CleanupExpiredSessions 清理过期会话（在用户登出时调用）
func CleanupExpiredSessions(userId int, currentSessionId string) {
	if !common.RedisEnabled {
		return
	}

	ctx := context.Background()
	redisKey := "user_sessions:" + fmt.Sprintf("%d", userId)

	// 移除当前会话
	common.RDB.SRem(ctx, redisKey, currentSessionId)

	// 如果没有其他会话，删除整个 key
	count, _ := common.RDB.SCard(ctx, redisKey).Result()
	if count == 0 {
		common.RDB.Del(ctx, redisKey)
	}
}
