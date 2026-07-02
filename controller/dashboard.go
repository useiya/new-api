package controller

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

// GetDashboardStats 获取仪表板统计数据
func GetDashboardStats(c *gin.Context) {
	// 检查是否是管理员
	role := c.GetInt("role")
	if role < common.RoleAdminUser {
		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"message": "无权限访问",
		})
		return
	}

	// 是否使用缓存
	useCache := true
	if c.Query("no_cache") == "1" {
		useCache = false
	}

	// 获取统计数据
	ctx := context.Background()
	stats, err := service.GetDashboardStats(ctx, useCache)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "获取统计数据失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}

// GetDashboardStatsSSE 实时推送统计数据（SSE）
func GetDashboardStatsSSE(c *gin.Context) {
	// 检查是否是管理员
	role := c.GetInt("role")
	if role < common.RoleAdminUser {
		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"message": "无权限访问",
		})
		return
	}

	// 设置 SSE 响应头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")

	// 刷新间隔（秒）
	interval := 60
	if intervalStr := c.Query("interval"); intervalStr != "" {
		if i, err := strconv.Atoi(intervalStr); err == nil && i >= 1 && i <= 300 {
			interval = i
		}
	}

	ctx := c.Request.Context()
	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	// 立即发送一次数据
	sendStats(c, ctx)

	// 定时推送
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			sendStats(c, ctx)
		}
	}
}

func sendStats(c *gin.Context, ctx context.Context) {
	stats, err := service.GetDashboardStats(ctx, true)
	if err != nil {
		common.SysError("SSE get stats error: " + err.Error())
		return
	}

	data, err := common.Marshal(stats)
	if err != nil {
		common.SysError("SSE marshal error: " + err.Error())
		return
	}

	c.SSEvent("stats", string(data))
	c.Writer.Flush()
}
