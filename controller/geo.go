package controller

import (
	"net"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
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
	rangeCount, err := model.CountGeoIPCountryRanges()
	if err == nil {
		stats["range_count"] = rangeCount
	}
	stats["auto_update_enabled"] = constant.GeoIPAutoUpdateEnabled
	stats["source_configured"] = constant.GeoIPSourceURL != ""
	stats["update_interval_hours"] = constant.GeoIPUpdateIntervalHours
	stats["cache_ttl_seconds"] = constant.GeoIPCacheTTLSeconds
	common.ApiSuccess(c, stats)
}

// ClearGeoCache 清除地理位置缓存
func ClearGeoCache(c *gin.Context) {
	middleware.ClearGeoCache()
	common.ApiSuccess(c, gin.H{
		"message": "GeoIP cache cleared successfully",
	})
}

func StartGeoIPUpdate(c *gin.Context) {
	task, _, err := startGeoIPUpdateTask(true)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, task.ToResponse())
}

func GetCurrentGeoIPUpdateTask(c *gin.Context) {
	task, err := model.GetActiveSystemTask(model.SystemTaskTypeGeoIPUpdate)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if task == nil {
		common.ApiSuccess(c, nil)
		return
	}
	common.ApiSuccess(c, task.ToResponse())
}
