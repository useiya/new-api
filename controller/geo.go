package controller

import (
	"net"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/gin-gonic/gin"
)

// TestGeoIP 测试IP地理位置查询
func TestGeoIP(c *gin.Context) {
	ip := c.Query("ip")
	if ip == "" {
		ip = middleware.GetRealIP(c)
	}

	if ip == "" {
		common.ApiErrorMsg(c, "Cannot determine IP address")
		return
	}

	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		common.ApiErrorMsg(c, "Invalid IP address")
		return
	}

	countryCode, err := middleware.GetCountryCodeCached(parsedIP)
	if err != nil {
		common.ApiErrorMsg(c, "GeoIP lookup failed: "+err.Error())
		return
	}

	blocked := middleware.IsBlocked(countryCode)

	common.ApiSuccess(c, gin.H{
		"ip":             ip,
		"country_code":   countryCode,
		"blocked":        blocked,
		"filter_enabled": constant.GeoFilterEnabled,
		"filter_mode":    constant.GeoFilterMode,
		"blocked_list":   constant.GeoBlockedCountries,
		"allowed_list":   constant.GeoAllowedCountries,
	})
}

// GetGeoFilterStatus 获取地理位置过滤状态
func GetGeoFilterStatus(c *gin.Context) {
	stats := middleware.GetGeoCacheStats()
	common.ApiSuccess(c, stats)
}

// ClearGeoCache 清除地理位置缓存
func ClearGeoCache(c *gin.Context) {
	middleware.ClearGeoCache()
	common.ApiSuccess(c, gin.H{
		"message": "GeoIP cache cleared successfully",
	})
}
