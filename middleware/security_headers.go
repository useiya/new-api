package middleware

import (
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
)

// SecurityHeaders 添加安全响应头
func SecurityHeaders() gin.HandlerFunc {
	enabled := common.GetEnvOrDefaultBool("SECURITY_HEADERS_ENABLE", true)
	isProduction := common.IsProductionLike()
	xFrameOptions := strings.TrimSpace(common.GetEnvOrDefaultString("SECURITY_X_FRAME_OPTIONS", "DENY"))
	cspEnabled := common.GetEnvOrDefaultBool("SECURITY_CSP_ENABLE", true)
	cspDefaultSrc := strings.TrimSpace(common.GetEnvOrDefaultString("SECURITY_CSP_DEFAULT_SRC", "'self'"))
	cspScriptSrc := strings.TrimSpace(common.GetEnvOrDefaultString("SECURITY_CSP_SCRIPT_SRC", "'self' 'unsafe-inline' 'unsafe-eval' https:"))
	cspStyleSrc := strings.TrimSpace(common.GetEnvOrDefaultString("SECURITY_CSP_STYLE_SRC", "'self' 'unsafe-inline'"))
	cspImgSrc := strings.TrimSpace(common.GetEnvOrDefaultString("SECURITY_CSP_IMG_SRC", "'self' data: https:"))
	cspFontSrc := strings.TrimSpace(common.GetEnvOrDefaultString("SECURITY_CSP_FONT_SRC", "'self' data:"))
	cspConnectSrc := strings.TrimSpace(common.GetEnvOrDefaultString("SECURITY_CSP_CONNECT_SRC", "'self' https: wss:"))
	cspFrameAncestors := strings.TrimSpace(common.GetEnvOrDefaultString("SECURITY_CSP_FRAME_ANCESTORS", "'none'"))
	permissionsPolicy := strings.TrimSpace(common.GetEnvOrDefaultString("SECURITY_PERMISSIONS_POLICY", "geolocation=(), microphone=(), camera=()"))

	return func(c *gin.Context) {
		if !enabled {
			c.Next()
			return
		}

		// 防止点击劫持（Clickjacking）
		if xFrameOptions != "" {
			c.Header("X-Frame-Options", xFrameOptions)
		}

		// 防止 MIME 类型嗅探
		c.Header("X-Content-Type-Options", "nosniff")

		// XSS 保护（虽然现代浏览器已内置，但保留以兼容旧浏览器）
		c.Header("X-XSS-Protection", "1; mode=block")

		// HSTS（HTTP Strict Transport Security）- 仅生产环境 HTTPS
		if isProduction {
			// max-age=31536000 (1年), includeSubDomains
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}

		if cspEnabled {
			csp := []string{
				"default-src " + cspDefaultSrc,
				"script-src " + cspScriptSrc,
				"style-src " + cspStyleSrc,
				"img-src " + cspImgSrc,
				"font-src " + cspFontSrc,
				"connect-src " + cspConnectSrc,
				"frame-ancestors " + cspFrameAncestors,
			}
			c.Header("Content-Security-Policy", strings.Join(csp, "; "))
		}

		// Referrer 策略（隐私保护）
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")

		// 禁用客户端缓存敏感数据（API 响应）
		if c.Request.URL.Path != "/api/health" {
			c.Header("Cache-Control", "no-store, no-cache, must-revalidate, private")
			c.Header("Pragma", "no-cache")
		}

		// Permissions Policy（权限策略，限制浏览器功能）
		if permissionsPolicy != "" {
			c.Header("Permissions-Policy", permissionsPolicy)
		}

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
