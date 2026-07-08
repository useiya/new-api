package middleware

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func CORS() gin.HandlerFunc {
	config := cors.DefaultConfig()

	// 从环境变量读取白名单
	allowedOrigins := os.Getenv("CORS_ALLOW_ORIGINS")
	if allowedOrigins != "" {
		// 配置了白名单，使用白名单模式
		origins := strings.Split(allowedOrigins, ",")
		config.AllowOrigins = make([]string, 0, len(origins))
		for _, origin := range origins {
			trimmed := strings.TrimSpace(origin)
			if trimmed != "" {
				config.AllowOrigins = append(config.AllowOrigins, trimmed)
			}
		}
		log.Printf("CORS: Using whitelist mode with %d origins", len(config.AllowOrigins))
		config.AllowCredentials = true
		config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
		config.AllowHeaders = []string{
			"Content-Type",
			"Authorization",
			"X-Requested-With",
			"X-New-Api-Version",
		}
		return cors.New(config)
	}

	if os.Getenv("CORS_ALLOW_ALL_ORIGINS") == "true" {
		log.Println("WARNING: CORS allows all origins because CORS_ALLOW_ALL_ORIGINS=true")
		return func(c *gin.Context) {
			if c.GetHeader("Origin") != "" {
				c.Header("Access-Control-Allow-Origin", "*")
				c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, X-New-Api-Version")
			}
			if c.Request.Method == http.MethodOptions {
				c.AbortWithStatus(http.StatusNoContent)
				return
			}
			c.Next()
		}
	}

	log.Println("CORS: disabled because CORS_ALLOW_ORIGINS is not set; browser access is same-origin only")
	return func(c *gin.Context) {
		c.Next()
	}
}

func PoweredBy() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-New-Api-Version", common.Version)
		c.Next()
	}
}
