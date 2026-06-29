package middleware

import (
	"log"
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
	} else {
		// 未配置白名单
		if common.IsProductionLike() {
			// 生产环境必须配置白名单
			log.Fatal("CORS_ALLOW_ORIGINS must be set in production environment")
		}
		// 开发环境允许所有来源
		config.AllowAllOrigins = true
		log.Println("WARNING: CORS allows all origins (development mode)")
	}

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

func PoweredBy() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-New-Api-Version", common.Version)
		c.Next()
	}
}
