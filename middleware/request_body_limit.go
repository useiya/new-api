package middleware

import (
	"bytes"
	"io"
	"net/http"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
)

func AnonymousRequestBodyLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		maxBytes := common.GetAnonymousRequestBodyLimitBytes()

		if maxBytes <= 0 || c.Request.Body == nil {
			c.Next()
			return
		}

		originalBody := c.Request.Body
		limitedBody, err := readAnonymousRequestBody(originalBody, maxBytes)
		_ = originalBody.Close()

		if err != nil {
			if common.IsRequestBodyTooLargeError(err) {
				c.AbortWithStatus(http.StatusRequestEntityTooLarge)
				return
			}
			c.AbortWithStatus(http.StatusBadRequest)
			return
		}

		c.Request.Body = io.NopCloser(bytes.NewReader(limitedBody))
		c.Request.ContentLength = int64(len(limitedBody))
		c.Next()
	}
}

// DynamicRequestBodyLimit 根据用户角色动态限制请求体大小
func DynamicRequestBodyLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body == nil {
			c.Next()
			return
		}

		// 获取用户角色
		role := c.GetInt("role")
		var maxBytes int64

		// 根据角色设置不同的限制
		switch {
		case role >= common.RoleAdminUser:
			// 管理员: 128MB
			maxBytes = 128 * 1024 * 1024
		case role >= common.RoleCommonUser:
			// 普通用户: 使用配置的值（默认 32MB）
			maxBytes = int64(common.GetEnvOrDefault("MAX_REQUEST_BODY_MB", 32)) * 1024 * 1024
		default:
			// 未登录用户: 使用匿名限制（默认 512KB）
			maxBytes = common.GetAnonymousRequestBodyLimitBytes()
		}

		if maxBytes <= 0 {
			c.Next()
			return
		}

		// 使用 http.MaxBytesReader 限制
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)

		c.Next()
	}
}

func readAnonymousRequestBody(body io.Reader, maxBytes int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(body, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, common.ErrRequestBodyTooLarge
	}
	return data, nil
}
