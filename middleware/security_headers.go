package middleware

import (
	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
)

// SecurityHeaders 添加安全响应头
func SecurityHeaders() gin.HandlerFunc {
	isProduction := common.IsProductionLike()

	return func(c *gin.Context) {
		// 防止点击劫持（Clickjacking）
		c.Header("X-Frame-Options", "DENY")

		// 防止 MIME 类型嗅探
		c.Header("X-Content-Type-Options", "nosniff")

		// XSS 保护（虽然现代浏览器已内置，但保留以兼容旧浏览器）
		c.Header("X-XSS-Protection", "1; mode=block")

		// HSTS（HTTP Strict Transport Security）- 仅生产环境 HTTPS
		if isProduction {
			// max-age=31536000 (1年), includeSubDomains
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}

		// Content Security Policy (CSP)
		// 根据实际需求调整，这里使用相对宽松的策略
		// 如果前端和后端分离，需要允许前端域名
		csp := "default-src 'self'; " +
			"script-src 'self' 'unsafe-inline' 'unsafe-eval'; " + // 允许内联脚本（根据需求调整）
			"style-src 'self' 'unsafe-inline'; " + // 允许内联样式
			"img-src 'self' data: https:; " + // 允许外部图片
			"font-src 'self' data:; " +
			"connect-src 'self'; " +
			"frame-ancestors 'none'" // 等同于 X-Frame-Options: DENY

		c.Header("Content-Security-Policy", csp)

		// Referrer 策略（隐私保护）
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")

		// 禁用客户端缓存敏感数据（API 响应）
		if c.Request.URL.Path != "/api/health" {
			c.Header("Cache-Control", "no-store, no-cache, must-revalidate, private")
			c.Header("Pragma", "no-cache")
		}

		// Permissions Policy（权限策略，限制浏览器功能）
		c.Header("Permissions-Policy", "geolocation=(), microphone=(), camera=()")

		c.Next()
	}
}

// SecurityHeadersRelaxed 宽松的安全响应头（用于需要嵌入 iframe 的页面）
func SecurityHeadersRelaxed() gin.HandlerFunc {
	isProduction := common.IsProductionLike()

	return func(c *gin.Context) {
		// 允许同源嵌入
		c.Header("X-Frame-Options", "SAMEORIGIN")

		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-XSS-Protection", "1; mode=block")

		if isProduction {
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}

		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")

		c.Next()
	}
}

// LogSecurityHeaders 记录安全响应头配置（启动时调用）
func LogSecurityHeaders() {
	isProduction := common.IsProductionLike()

	common.SysLog("Security headers configured:")
	common.SysLog("  - X-Frame-Options: DENY")
	common.SysLog("  - X-Content-Type-Options: nosniff")
	common.SysLog("  - Content-Security-Policy: enabled")
	common.SysLog("  - Referrer-Policy: strict-origin-when-cross-origin")

	if isProduction {
		common.SysLog("  - HSTS: enabled (max-age=1 year)")
	} else {
		common.SysLog("  - HSTS: disabled (development mode)")
	}
}
