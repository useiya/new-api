package middleware

import (
	"net/http"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
)

const (
	relayClassModels    = "models"
	relayClassText      = "text"
	relayClassEmbedding = "embedding"
	relayClassImage     = "image"
	relayClassAudio     = "audio"
	relayClassRealtime  = "realtime"
	relayClassTask      = "task"
)

// GlobalRelayRateLimit applies a coarse IP-based rate limit before TokenAuth.
// It protects expensive auth/cache/DB work from unauthenticated floods.
func GlobalRelayRateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !common.RelayRateLimitEnabled {
			c.Next()
			return
		}
		limit := common.RelayPreAuthRateLimitNum
		if common.RelayAttackModeEnabled {
			limit = tightenPositiveLimit(limit, common.AttackModeRateLimitPercent)
		}
		applyRelayRateLimit(c, "RG:", limit, common.RelayPreAuthRateLimitDuration)
	}
}

// RelayRouteClassRateLimit applies a finer IP-based rate limit by Relay route class.
// It is intended to run before TokenAuth as a second pre-auth guardrail.
func RelayRouteClassRateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !common.RelayRateLimitEnabled {
			c.Next()
			return
		}

		class := classifyRelayRoute(c.Request.URL.Path)
		maxRequestNum, duration := relayClassLimit(class)
		if common.RelayAttackModeEnabled {
			maxRequestNum = tightenPositiveLimit(maxRequestNum, common.AttackModeRateLimitPercent)
		}
		applyRelayRateLimit(c, "RC:"+class+":", maxRequestNum, duration)
	}
}

func applyRelayRateLimit(c *gin.Context, mark string, maxRequestNum int, duration int64) {
	if maxRequestNum <= 0 || duration <= 0 {
		c.Next()
		return
	}

	beforeAbort := c.IsAborted()
	if common.RedisEnabled {
		redisRateLimiter(c, maxRequestNum, duration, mark)
	} else {
		memoryRateLimiter(c, maxRequestNum, duration, mark)
	}

	if !beforeAbort && c.IsAborted() && c.Writer.Status() == http.StatusTooManyRequests {
		RecordRateLimitReject("relay", strings.TrimSuffix(mark, ":"))
		c.JSON(http.StatusTooManyRequests, gin.H{
			"error": gin.H{
				"message": "Relay rate limit exceeded",
				"type":    "rate_limit_exceeded",
				"code":    "rate_limit_exceeded",
			},
		})
	}
}

func relayClassLimit(class string) (int, int64) {
	switch class {
	case relayClassModels:
		return common.RelayModelsRateLimitNum, common.RelayModelsRateLimitDuration
	case relayClassEmbedding:
		return common.RelayEmbeddingRateLimitNum, common.RelayEmbeddingRateLimitDuration
	case relayClassImage:
		return common.RelayImageRateLimitNum, common.RelayImageRateLimitDuration
	case relayClassAudio:
		return common.RelayAudioRateLimitNum, common.RelayAudioRateLimitDuration
	case relayClassRealtime:
		return common.RelayRealtimeRateLimitNum, common.RelayRealtimeRateLimitDuration
	case relayClassTask:
		return common.RelayTaskRateLimitNum, common.RelayTaskRateLimitDuration
	default:
		return common.RelayTextRateLimitNum, common.RelayTextRateLimitDuration
	}
}

func classifyRelayRoute(path string) string {
	path = strings.ToLower(path)

	switch {
	case path == "/v1/models" || strings.HasPrefix(path, "/v1/models/") ||
		path == "/v1beta/models" || strings.HasPrefix(path, "/v1beta/openai/models"):
		return relayClassModels
	case strings.Contains(path, "/embeddings"):
		return relayClassEmbedding
	case strings.Contains(path, "/images/") || path == "/v1/edits":
		return relayClassImage
	case strings.Contains(path, "/audio/"):
		return relayClassAudio
	case strings.Contains(path, "/realtime"):
		return relayClassRealtime
	case strings.HasPrefix(path, "/mj") || strings.Contains(path, "/mj/") ||
		strings.HasPrefix(path, "/suno") || strings.Contains(path, "/suno/"):
		return relayClassTask
	default:
		return relayClassText
	}
}
