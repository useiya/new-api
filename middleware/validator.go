package middleware

import (
	"net/http"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

// ValidateEmail 验证 Email 中间件
func ValidateEmail(paramName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var email string

		// 尝试从 JSON body 获取
		if c.ContentType() == "application/json" {
			var body map[string]interface{}
			if err := c.ShouldBindBodyWith(&body, binding.JSON); err == nil {
				if val, ok := body[paramName].(string); ok {
					email = val
				}
			}
		} else {
			// 从表单获取
			email = c.PostForm(paramName)
		}

		// 清理输入
		email = common.SanitizeInput(email)

		// 验证
		if err := common.ValidateEmail(email); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Invalid email format",
			})
			c.Abort()
			return
		}

		// 将清理后的值设置回 context
		c.Set(paramName, email)
		c.Next()
	}
}

// ValidateUsername 验证用户名中间件
func ValidateUsername(paramName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var username string

		// 尝试从 JSON body 获取
		if c.ContentType() == "application/json" {
			var body map[string]interface{}
			if err := c.ShouldBindBodyWith(&body, binding.JSON); err == nil {
				if val, ok := body[paramName].(string); ok {
					username = val
				}
			}
		} else {
			username = c.PostForm(paramName)
		}

		// 清理输入
		username = common.SanitizeInput(username)

		// 验证
		if err := common.ValidateUsername(username); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": err.Error(),
			})
			c.Abort()
			return
		}

		c.Set(paramName, username)
		c.Next()
	}
}

// ValidatePassword 验证密码中间件
func ValidatePassword(paramName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var password string

		if c.ContentType() == "application/json" {
			var body map[string]interface{}
			if err := c.ShouldBindBodyWith(&body, binding.JSON); err == nil {
				if val, ok := body[paramName].(string); ok {
					password = val
				}
			}
		} else {
			password = c.PostForm(paramName)
		}

		// 验证（不清理密码，保留原始输入）
		if err := common.ValidatePassword(password); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": err.Error(),
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// ValidateURL 验证 URL 中间件
func ValidateURL(paramName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var urlStr string

		if c.ContentType() == "application/json" {
			var body map[string]interface{}
			if err := c.ShouldBindBodyWith(&body, binding.JSON); err == nil {
				if val, ok := body[paramName].(string); ok {
					urlStr = val
				}
			}
		} else {
			urlStr = c.PostForm(paramName)
		}

		urlStr = common.SanitizeInput(urlStr)

		if err := common.ValidateURL(urlStr); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Invalid URL format",
			})
			c.Abort()
			return
		}

		c.Set(paramName, urlStr)
		c.Next()
	}
}

// ValidateFileUpload 验证文件上传中间件
func ValidateFileUpload(paramName string, allowedTypes []string, maxSizeMB int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		file, err := c.FormFile(paramName)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "File is required",
			})
			c.Abort()
			return
		}

		// 验证文件类型
		if err := common.ValidateFileType(file.Filename, allowedTypes); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Invalid file type. Allowed types: " + formatAllowedTypes(allowedTypes),
			})
			c.Abort()
			return
		}

		// 验证文件大小
		if err := common.ValidateFileSize(file, maxSizeMB); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "File size exceeds limit",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// ValidateImageUpload 验证图片上传中间件
func ValidateImageUpload(paramName string, maxSizeMB int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		file, err := c.FormFile(paramName)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Image file is required",
			})
			c.Abort()
			return
		}

		// 验证图片类型
		if err := common.ValidateImageFile(file.Filename); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": err.Error(),
			})
			c.Abort()
			return
		}

		// 验证文件大小
		if err := common.ValidateFileSize(file, maxSizeMB); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Image size exceeds limit",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// SanitizeInputs 清理所有输入的中间件
func SanitizeInputs() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 清理 query 参数
		for key, values := range c.Request.URL.Query() {
			for i, val := range values {
				values[i] = common.SanitizeInput(val)
			}
			c.Request.URL.Query()[key] = values
		}

		c.Next()
	}
}

// formatAllowedTypes 格式化允许的文件类型列表
func formatAllowedTypes(types []string) string {
	if len(types) == 0 {
		return ""
	}
	return types[0] + " and others"
}
