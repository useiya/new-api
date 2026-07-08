package middleware

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
)

// LoginRateLimit 登录接口限流（基于 IP + Username）
func LoginRateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		username := ""

		// 如果是 JSON 请求，手动读取并重置请求体
		if c.ContentType() == "application/json" {
			bodyBytes, err := io.ReadAll(c.Request.Body)
			if err == nil && len(bodyBytes) > 0 {
				// 重置请求体，供后续中间件使用
				c.Request.Body = io.NopCloser(bytes.NewReader(bodyBytes))

				// 解析 JSON 获取 username
				var body map[string]interface{}
				if err := common.Unmarshal(bodyBytes, &body); err == nil {
					if u, ok := body["username"].(string); ok {
						username = u
					}
				}
			}
		} else {
			// 表单请求
			username = c.PostForm("username")
		}

		// 组合键：IP + Username
		ip := GetClientIP(c)
		key := fmt.Sprintf("login:%s:%s", ip, username)

		// 检查限流
		window := time.Duration(common.LoginRateLimitDuration) * time.Second
		if !checkRateLimit(key, common.LoginRateLimitNum, window) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"message": "Too many login attempts. Please try again later.",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RegisterRateLimit 注册接口限流（基于 IP）
func RegisterRateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := GetClientIP(c)
		key := fmt.Sprintf("register:%s", ip)

		window := time.Duration(common.RegisterRateLimitDuration) * time.Second
		if !checkRateLimit(key, common.RegisterRateLimitNum, window) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"message": "Too many registration attempts. Please try again later.",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// PasswordResetRateLimit 找回密码限流（基于 Email + IP）
func PasswordResetRateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		email := ""

		// 如果是 JSON 请求，手动读取并重置请求体
		if c.ContentType() == "application/json" {
			bodyBytes, err := io.ReadAll(c.Request.Body)
			if err == nil && len(bodyBytes) > 0 {
				// 重置请求体
				c.Request.Body = io.NopCloser(bytes.NewReader(bodyBytes))

				// 解析 JSON 获取 email
				var body map[string]interface{}
				if err := common.Unmarshal(bodyBytes, &body); err == nil {
					if e, ok := body["email"].(string); ok {
						email = e
					}
				}
			}
		} else {
			email = c.PostForm("email")
		}

		ip := GetClientIP(c)
		key := fmt.Sprintf("reset:%s:%s", ip, email)

		window := time.Duration(common.PasswordResetRateLimitDuration) * time.Second
		if !checkRateLimit(key, common.PasswordResetRateLimitNum, window) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"message": "Too many password reset attempts. Please try again later.",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// FileUploadRateLimit 文件上传限流：10次/分钟（基于 UserID）
func FileUploadRateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt("id")
		if userID == 0 {
			// 未登录用户更严格：2次/分钟
			ip := GetClientIP(c)
			key := fmt.Sprintf("upload:anon:%s", ip)

			if !checkRateLimit(key, 2, time.Minute) {
				c.JSON(http.StatusTooManyRequests, gin.H{
					"success": false,
					"message": "Too many upload attempts. Please login or try again later.",
				})
				c.Abort()
				return
			}
		} else {
			key := fmt.Sprintf("upload:user:%d", userID)

			if !checkRateLimit(key, 10, time.Minute) {
				c.JSON(http.StatusTooManyRequests, gin.H{
					"success": false,
					"message": "Too many upload attempts. Please try again later.",
				})
				c.Abort()
				return
			}
		}

		c.Next()
	}
}

// AdminOperationRateLimit 管理操作限流：60次/分钟（基于 UserID）
func AdminOperationRateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt("id")
		key := fmt.Sprintf("admin:%d", userID)

		if !checkRateLimit(key, 60, time.Minute) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"message": "Too many operations. Please slow down.",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// checkRateLimit 检查是否超过限流
// 使用简单的内存计数器（生产环境应使用 Redis）
func checkRateLimit(key string, limit int, window time.Duration) bool {
	if limit <= 0 || window <= 0 {
		return true
	}

	// 如果启用了 Redis，使用 Redis 计数器
	if common.RedisEnabled {
		return checkRateLimitRedis(key, limit, window)
	}

	// 否则使用内存计数器
	return checkRateLimitMemory(key, limit, window)
}

// 内存限流实现（使用现有的 InMemoryRateLimiter）
var (
	rateLimitStore     *common.InMemoryRateLimiter
	rateLimitStoreOnce sync.Once
)

func initRateLimitStore() {
	rateLimitStoreOnce.Do(func() {
		rateLimitStore = &common.InMemoryRateLimiter{}
		rateLimitStore.Init(10 * time.Minute) // 清理过期条目
	})
}

func checkRateLimitMemory(key string, limit int, window time.Duration) bool {
	initRateLimitStore()
	return rateLimitStore.Request(key, limit, int64(window.Seconds()))
}

// Redis 限流实现（简化版本，使用字符串计数）
func checkRateLimitRedis(key string, limit int, window time.Duration) bool {
	redisKey := "ratelimit:" + key

	// 获取当前计数
	countStr, err := common.RedisGet(redisKey)
	if err != nil {
		// 首次访问或 key 不存在
		err = common.RedisSet(redisKey, "1", window)
		if err != nil {
			common.SysError(fmt.Sprintf("Redis rate limit set error: %v", err))
			// Redis 出错时使用内存限流作为后备
			return checkRateLimitMemory(key, limit, window)
		}
		return true
	}

	// 解析计数
	var count int
	fmt.Sscanf(countStr, "%d", &count)

	// 检查是否超限
	if count >= limit {
		return false
	}

	// 增加计数
	count++
	err = common.RedisSet(redisKey, fmt.Sprintf("%d", count), window)
	if err != nil {
		common.SysError(fmt.Sprintf("Redis rate limit update error: %v", err))
	}

	return true
}
