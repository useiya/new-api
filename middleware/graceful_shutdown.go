package middleware

import (
	"net/http"

	"github.com/QuantumNous/new-api/common"

	"github.com/gin-gonic/gin"
)

func GracefulShutdown(manager *common.GracefulShutdownManager) gin.HandlerFunc {
	if manager == nil {
		manager = common.DefaultGracefulShutdownManager
	}

	return func(c *gin.Context) {
		manager.StartRequest()
		defer manager.FinishRequest()

		if manager.IsDraining() && !isGracefulShutdownExemptPath(c.Request.URL.Path) {
			c.Header("Connection", "close")
			c.Header("Retry-After", "10")
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"success": false,
				"message": "instance is shutting down",
			})
			return
		}

		c.Next()
	}
}

func isGracefulShutdownExemptPath(path string) bool {
	switch path {
	case "/api/health/live", "/api/health/ready", "/metrics":
		return true
	default:
		return false
	}
}
