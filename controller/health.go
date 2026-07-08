package controller

import (
	"net/http"

	"github.com/QuantumNous/new-api/common"

	"github.com/gin-gonic/gin"
)

func GetLiveStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success":         true,
		"message":         "alive",
		"draining":        common.DefaultGracefulShutdownManager.IsDraining(),
		"active_requests": common.DefaultGracefulShutdownManager.ActiveRequests(),
	})
}

func GetReadyStatus(c *gin.Context) {
	if common.DefaultGracefulShutdownManager.IsDraining() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"success":         false,
			"message":         "instance is draining",
			"draining":        true,
			"active_requests": common.DefaultGracefulShutdownManager.ActiveRequests(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":         true,
		"message":         "ready",
		"draining":        false,
		"active_requests": common.DefaultGracefulShutdownManager.ActiveRequests(),
	})
}
