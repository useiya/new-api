package controller

import (
	"net/http"

	"github.com/QuantumNous/new-api/middleware"
	"github.com/gin-gonic/gin"
)

// GetConcurrentStatus 获取用户级并发状态
func GetConcurrentStatus(c *gin.Context) {
	userId := c.GetInt("id")

	if userId == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid user ID",
		})
		return
	}

	userCurrent, userLimit, effectiveLimit, err := middleware.GetConcurrentStatus(userId)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	// 计算可用数量（基于实际生效限制）
	userAvailable := 0
	if effectiveLimit > 0 {
		userAvailable = effectiveLimit - userCurrent
		if userAvailable < 0 {
			userAvailable = 0
		}
	}

	// 计算使用率
	var userUsage float64
	if effectiveLimit > 0 {
		userUsage = float64(userCurrent) / float64(effectiveLimit) * 100
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"user": gin.H{
				"current":   userCurrent,
				"limit":     userLimit,
				"effective": effectiveLimit,
				"available": userAvailable,
				"usage":     userUsage,
			},
			"effective": gin.H{
				"limit": effectiveLimit,
				"type":  "user",
			},
		},
	})
}

// GetTokenConcurrentStatus 获取 Token 当前并发状态（保持向后兼容）
func GetTokenConcurrentStatus(c *gin.Context) {
	tokenId := c.GetInt("token_id")
	if tokenId == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Invalid token ID",
		})
		return
	}

	current, limit, err := middleware.GetTokenConcurrentStatus(tokenId)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	available := limit - current
	if available < 0 {
		available = 0
	}

	var usage float64
	if limit > 0 {
		usage = float64(current) / float64(limit) * 100
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"current":   current,
			"limit":     limit,
			"available": available,
			"usage":     usage,
		},
	})
}
