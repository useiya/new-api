package middleware

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

var (
	geoCache sync.Map // IP -> country code cache
)

const geoCountryCacheMiss = "__MISS__"

// GeoFilter IP地理位置过滤中间件
func GeoFilter() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 检查功能是否启用
		if !constant.GeoFilterEnabled {
			c.Next()
			return
		}

		// 获取真实IP
		ip := GetRealIP(c)
		if ip == "" {
			c.Next()
			return
		}

		// 解析IP
		parsedIP := net.ParseIP(ip)
		if parsedIP == nil {
			c.Next()
			return
		}

		// 本地IP跳过检查
		if isLocalIP(parsedIP) {
			c.Next()
			return
		}

		// 查询国家代码（带缓存）
		countryCode, err := GetCountryCodeCached(parsedIP)
		if err != nil {
			logger.LogError(c.Request.Context(), fmt.Sprintf("GeoIP lookup failed for %s: %v", ip, err))
			// 查询失败不阻止访问
			c.Next()
			return
		}

		// 检查是否被封禁
		if IsBlocked(countryCode) {
			logger.LogWarn(c.Request.Context(),
				fmt.Sprintf("Access blocked: IP=%s, Country=%s, Path=%s", ip, countryCode, c.Request.URL.Path))

			// 判断是 API 请求还是页面请求
			isAPIRequest := isAPIPath(c.Request.URL.Path) || isJSONRequest(c)

			if isAPIRequest {
				// API 请求返回 JSON
				c.JSON(http.StatusForbidden, gin.H{
					"success": false,
					"message": "Access denied: Your region is not allowed to access this service",
					"error": gin.H{
						"code":    "GEO_BLOCKED",
						"country": countryCode,
					},
				})
			} else {
				// 页面请求返回 HTML
				c.Header("Content-Type", "text/html; charset=utf-8")
				c.String(http.StatusForbidden, getBlockedHTML(countryCode, ip))
			}
			c.Abort()
			return
		}

		// 添加国家信息到上下文
		c.Set("country_code", countryCode)
		c.Next()
	}
}

// GetClientIP returns the normalized client IP used by security controls.
//
// It intentionally relies on Gin's ClientIP(), which respects Engine.SetTrustedProxies.
// Do not read X-Forwarded-For / X-Real-IP directly here, otherwise callers can spoof
// those headers when the source is not a trusted proxy.
func GetClientIP(c *gin.Context) string {
	if c == nil || c.Request == nil {
		return ""
	}
	ip := strings.TrimSpace(c.ClientIP())
	if ip != "" {
		return ip
	}
	ip, _, _ = net.SplitHostPort(c.Request.RemoteAddr)
	return ip
}

// GetRealIP 获取用户真实IP（考虑代理和CDN）。
// Deprecated: use GetClientIP for new security-sensitive code.
func GetRealIP(c *gin.Context) string {
	return GetClientIP(c)
}

// GetCountryCode 查询IP对应的国家代码
func GetCountryCode(ip net.IP) (string, error) {
	return model.LookupGeoIPCountry(ip)
}

// GetCountryCodeCached 查询IP对应的国家代码（带缓存）
func GetCountryCodeCached(ip net.IP) (string, error) {
	ipStr := ip.String()
	if countryCode, ok := loadGeoCountryFromMemory(ipStr); ok {
		return countryCode, nil
	}
	if countryCode, ok := loadGeoCountryFromRedis(ipStr); ok {
		storeGeoCountryInMemory(ipStr, countryCode)
		return countryCode, nil
	}

	code, err := GetCountryCode(ip)
	if err != nil {
		return "", err
	}
	storeGeoCountryInCaches(ipStr, code)
	return code, nil
}

type cacheEntry struct {
	countryCode string
	expireAt    time.Time
}

func geoCountryCacheTTL() time.Duration {
	ttlSeconds := constant.GeoIPCacheTTLSeconds
	if ttlSeconds <= 0 {
		ttlSeconds = 300
	}
	return time.Duration(ttlSeconds) * time.Second
}

func geoCountryCacheKey(ip string) string {
	return "geoip:country:v1:" + ip
}

func encodeGeoCountryCacheValue(countryCode string) string {
	if countryCode == "" {
		return geoCountryCacheMiss
	}
	return countryCode
}

func decodeGeoCountryCacheValue(value string) string {
	if value == geoCountryCacheMiss {
		return ""
	}
	return value
}

func loadGeoCountryFromMemory(ip string) (string, bool) {
	cached, ok := geoCache.Load(ip)
	if !ok {
		return "", false
	}
	entry, ok := cached.(cacheEntry)
	if !ok {
		geoCache.Delete(ip)
		return "", false
	}
	if time.Now().After(entry.expireAt) {
		geoCache.Delete(ip)
		return "", false
	}
	return entry.countryCode, true
}

func loadGeoCountryFromRedis(ip string) (string, bool) {
	if !common.RedisAvailable() {
		return "", false
	}
	value, err := common.RedisGet(geoCountryCacheKey(ip))
	if err == nil {
		return decodeGeoCountryCacheValue(value), true
	}
	if errors.Is(err, redis.Nil) {
		return "", false
	}
	common.SysLog(fmt.Sprintf("GeoIP Redis lookup failed for %s: %v", ip, err))
	return "", false
}

func storeGeoCountryInMemory(ip string, countryCode string) {
	geoCache.Store(ip, cacheEntry{
		countryCode: countryCode,
		expireAt:    time.Now().Add(geoCountryCacheTTL()),
	})
}

func storeGeoCountryInCaches(ip string, countryCode string) {
	storeGeoCountryInMemory(ip, countryCode)
	if common.RedisAvailable() {
		if err := common.RedisSet(geoCountryCacheKey(ip), encodeGeoCountryCacheValue(countryCode), geoCountryCacheTTL()); err != nil {
			common.SysLog(fmt.Sprintf("GeoIP Redis cache set failed for %s: %v", ip, err))
		}
	}
}

// IsBlocked 检查国家是否被封禁
func IsBlocked(countryCode string) bool {
	if countryCode == "" {
		return false
	}

	// 白名单模式
	if constant.GeoFilterMode == "whitelist" {
		// 空白名单拒绝所有
		if len(constant.GeoAllowedCountries) == 0 {
			return true
		}
		// 检查是否在白名单中
		for _, allowed := range constant.GeoAllowedCountries {
			if strings.EqualFold(strings.TrimSpace(allowed), countryCode) {
				return false
			}
		}
		return true
	}

	// 黑名单模式（默认）
	for _, blocked := range constant.GeoBlockedCountries {
		if strings.EqualFold(strings.TrimSpace(blocked), countryCode) {
			return true
		}
	}
	return false
}

// isLocalIP 检查是否为本地IP
func isLocalIP(ip net.IP) bool {
	if ip.IsLoopback() || ip.IsPrivate() {
		return true
	}
	return false
}

// ClearGeoCache 清除地理位置缓存
func ClearGeoCache() {
	geoCache.Range(func(key, value interface{}) bool {
		geoCache.Delete(key)
		return true
	})
	if common.RedisAvailable() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		var cursor uint64
		for {
			keys, nextCursor, err := common.RDB.Scan(ctx, cursor, "geoip:country:v1:*", 1000).Result()
			if err != nil {
				common.SysLog("GeoIP Redis cache clear failed: " + err.Error())
				break
			}
			if len(keys) > 0 {
				if err := common.RDB.Del(ctx, keys...).Err(); err != nil {
					common.SysLog("GeoIP Redis cache delete failed: " + err.Error())
				}
			}
			cursor = nextCursor
			if cursor == 0 {
				break
			}
		}
	}
	common.SysLog("GeoIP cache cleared")
}

// GetGeoCacheStats 获取缓存统计信息
func GetGeoCacheStats() map[string]interface{} {
	count := 0
	geoCache.Range(func(key, value interface{}) bool {
		count++
		return true
	})

	return map[string]interface{}{
		"cache_size": count,
		"enabled":    constant.GeoFilterEnabled,
		"mode":       constant.GeoFilterMode,
		"blocked":    constant.GeoBlockedCountries,
		"allowed":    constant.GeoAllowedCountries,
		"cache_ttl":  geoCountryCacheTTL().Seconds(),
	}
}

// isAPIPath 判断是否为 API 路径
func isAPIPath(path string) bool {
	apiPrefixes := []string{
		"/api/",
		"/v1/",
	}
	for _, prefix := range apiPrefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

// isJSONRequest 判断是否为 JSON 请求
func isJSONRequest(c *gin.Context) bool {
	contentType := c.GetHeader("Content-Type")
	accept := c.GetHeader("Accept")
	return strings.Contains(contentType, "application/json") ||
		strings.Contains(accept, "application/json")
}

// getBlockedHTML 返回被阻止访问的 HTML 页面
func getBlockedHTML(countryCode, ip string) string {
	return `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Access Denied</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            display: flex;
            align-items: center;
            justify-content: center;
            padding: 20px;
        }
        .container {
            background: white;
            border-radius: 16px;
            box-shadow: 0 20px 60px rgba(0, 0, 0, 0.3);
            max-width: 600px;
            width: 100%;
            padding: 48px 32px;
            text-align: center;
            animation: slideUp 0.5s ease-out;
        }
        @keyframes slideUp {
            from {
                opacity: 0;
                transform: translateY(30px);
            }
            to {
                opacity: 1;
                transform: translateY(0);
            }
        }
        .icon {
            width: 80px;
            height: 80px;
            margin: 0 auto 24px;
            background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
            border-radius: 50%;
            display: flex;
            align-items: center;
            justify-content: center;
            font-size: 40px;
        }
        h1 {
            color: #2d3748;
            font-size: 28px;
            font-weight: 700;
            margin-bottom: 16px;
        }
        .subtitle {
            color: #718096;
            font-size: 18px;
            margin-bottom: 32px;
            line-height: 1.6;
        }
        .info-box {
            background: #f7fafc;
            border-left: 4px solid #667eea;
            padding: 20px;
            border-radius: 8px;
            margin-bottom: 32px;
            text-align: left;
        }
        .info-row {
            display: flex;
            justify-content: space-between;
            padding: 8px 0;
            border-bottom: 1px solid #e2e8f0;
        }
        .info-row:last-child {
            border-bottom: none;
        }
        .info-label {
            color: #718096;
            font-weight: 500;
        }
        .info-value {
            color: #2d3748;
            font-weight: 600;
        }
        .footer {
            color: #a0aec0;
            font-size: 14px;
            margin-top: 24px;
        }
        .footer a {
            color: #667eea;
            text-decoration: none;
        }
        .footer a:hover {
            text-decoration: underline;
        }
        @media (max-width: 640px) {
            .container {
                padding: 32px 24px;
            }
            h1 {
                font-size: 24px;
            }
            .subtitle {
                font-size: 16px;
            }
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="icon">🚫</div>
        <h1>Access Denied</h1>
        <p class="subtitle">
            We're sorry, but access to this service is not available in your region.
        </p>
        <div class="info-box">
            <div class="info-row">
                <span class="info-label">Your IP Address:</span>
                <span class="info-value">` + ip + `</span>
            </div>
            <div class="info-row">
                <span class="info-label">Country/Region:</span>
                <span class="info-value">` + countryCode + `</span>
            </div>
            <div class="info-row">
                <span class="info-label">Error Code:</span>
                <span class="info-value">GEO_BLOCKED</span>
            </div>
        </div>
        <p class="footer">
            If you believe this is a mistake, please contact the system administrator.<br>
            <a href="mailto:support@example.com">support@example.com</a>
        </p>
    </div>
</body>
</html>`
}
