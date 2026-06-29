package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
)

func setupRelayRateLimitTest(t *testing.T) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	oldEnabled := common.RelayRateLimitEnabled
	oldRedisEnabled := common.RedisEnabled
	oldRDB := common.RDB
	oldPreAuthNum := common.RelayPreAuthRateLimitNum
	oldPreAuthDuration := common.RelayPreAuthRateLimitDuration
	oldTextNum := common.RelayTextRateLimitNum
	oldTextDuration := common.RelayTextRateLimitDuration
	oldImageNum := common.RelayImageRateLimitNum
	oldImageDuration := common.RelayImageRateLimitDuration
	oldModelsNum := common.RelayModelsRateLimitNum
	oldModelsDuration := common.RelayModelsRateLimitDuration
	oldEmbeddingNum := common.RelayEmbeddingRateLimitNum
	oldEmbeddingDuration := common.RelayEmbeddingRateLimitDuration
	oldAudioNum := common.RelayAudioRateLimitNum
	oldAudioDuration := common.RelayAudioRateLimitDuration
	oldRealtimeNum := common.RelayRealtimeRateLimitNum
	oldRealtimeDuration := common.RelayRealtimeRateLimitDuration
	oldTaskNum := common.RelayTaskRateLimitNum
	oldTaskDuration := common.RelayTaskRateLimitDuration
	oldMemoryLimiter := inMemoryRateLimiter

	common.RedisEnabled = false
	common.RDB = nil
	common.RelayRateLimitEnabled = true
	common.RelayPreAuthRateLimitNum = 1
	common.RelayPreAuthRateLimitDuration = 60
	common.RelayTextRateLimitNum = 1
	common.RelayTextRateLimitDuration = 60
	common.RelayImageRateLimitNum = 1
	common.RelayImageRateLimitDuration = 60
	common.RelayModelsRateLimitNum = 1
	common.RelayModelsRateLimitDuration = 60
	common.RelayEmbeddingRateLimitNum = 1
	common.RelayEmbeddingRateLimitDuration = 60
	common.RelayAudioRateLimitNum = 1
	common.RelayAudioRateLimitDuration = 60
	common.RelayRealtimeRateLimitNum = 1
	common.RelayRealtimeRateLimitDuration = 60
	common.RelayTaskRateLimitNum = 1
	common.RelayTaskRateLimitDuration = 60
	inMemoryRateLimiter = common.InMemoryRateLimiter{}

	t.Cleanup(func() {
		common.RelayRateLimitEnabled = oldEnabled
		common.RedisEnabled = oldRedisEnabled
		common.RDB = oldRDB
		common.RelayPreAuthRateLimitNum = oldPreAuthNum
		common.RelayPreAuthRateLimitDuration = oldPreAuthDuration
		common.RelayTextRateLimitNum = oldTextNum
		common.RelayTextRateLimitDuration = oldTextDuration
		common.RelayImageRateLimitNum = oldImageNum
		common.RelayImageRateLimitDuration = oldImageDuration
		common.RelayModelsRateLimitNum = oldModelsNum
		common.RelayModelsRateLimitDuration = oldModelsDuration
		common.RelayEmbeddingRateLimitNum = oldEmbeddingNum
		common.RelayEmbeddingRateLimitDuration = oldEmbeddingDuration
		common.RelayAudioRateLimitNum = oldAudioNum
		common.RelayAudioRateLimitDuration = oldAudioDuration
		common.RelayRealtimeRateLimitNum = oldRealtimeNum
		common.RelayRealtimeRateLimitDuration = oldRealtimeDuration
		common.RelayTaskRateLimitNum = oldTaskNum
		common.RelayTaskRateLimitDuration = oldTaskDuration
		inMemoryRateLimiter = oldMemoryLimiter
	})
}

func newRelayRateLimitRouter(middleware gin.HandlerFunc) *gin.Engine {
	router := gin.New()
	router.Use(middleware)
	router.GET("/v1/chat/completions", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	return router
}

func TestClassifyRelayRoute(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{path: "/v1/models", want: relayClassModels},
		{path: "/v1beta/openai/models/gemini-pro", want: relayClassModels},
		{path: "/v1/embeddings", want: relayClassEmbedding},
		{path: "/v1/images/generations", want: relayClassImage},
		{path: "/v1/audio/transcriptions", want: relayClassAudio},
		{path: "/v1/realtime", want: relayClassRealtime},
		{path: "/mj/submit/imagine", want: relayClassTask},
		{path: "/suno/submit/music", want: relayClassTask},
		{path: "/v1/chat/completions", want: relayClassText},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			if got := classifyRelayRoute(tt.path); got != tt.want {
				t.Fatalf("classifyRelayRoute(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}

func TestGlobalRelayRateLimitCanBeDisabled(t *testing.T) {
	setupRelayRateLimitTest(t)
	common.RelayRateLimitEnabled = false

	router := newRelayRateLimitRouter(GlobalRelayRateLimit())

	for i := 0; i < 2; i++ {
		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/v1/chat/completions", nil)
		req.RemoteAddr = "192.0.2.10:1234"
		router.ServeHTTP(recorder, req)
		if recorder.Code != http.StatusNoContent {
			t.Fatalf("request %d expected to pass when disabled, got status %d", i+1, recorder.Code)
		}
	}
}

func TestGlobalRelayRateLimitLimitsByClientIP(t *testing.T) {
	setupRelayRateLimitTest(t)

	router := newRelayRateLimitRouter(GlobalRelayRateLimit())

	first := httptest.NewRecorder()
	firstReq := httptest.NewRequest(http.MethodGet, "/v1/chat/completions", nil)
	firstReq.RemoteAddr = "192.0.2.20:1234"
	router.ServeHTTP(first, firstReq)
	if first.Code != http.StatusNoContent {
		t.Fatalf("first request expected to pass, got status %d body %q", first.Code, first.Body.String())
	}

	second := httptest.NewRecorder()
	secondReq := httptest.NewRequest(http.MethodGet, "/v1/chat/completions", nil)
	secondReq.RemoteAddr = "192.0.2.20:5678"
	router.ServeHTTP(second, secondReq)
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("second request expected to be limited, got status %d body %q", second.Code, second.Body.String())
	}
}

func TestRelayRouteClassRateLimitUsesSeparateClassBuckets(t *testing.T) {
	setupRelayRateLimitTest(t)

	router := gin.New()
	router.Use(RelayRouteClassRateLimit())
	router.GET("/v1/chat/completions", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	router.GET("/v1/images/generations", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	remoteAddr := "192.0.2.30:1234"
	text := httptest.NewRecorder()
	textReq := httptest.NewRequest(http.MethodGet, "/v1/chat/completions", nil)
	textReq.RemoteAddr = remoteAddr
	router.ServeHTTP(text, textReq)
	if text.Code != http.StatusNoContent {
		t.Fatalf("text request expected to pass, got status %d", text.Code)
	}

	image := httptest.NewRecorder()
	imageReq := httptest.NewRequest(http.MethodGet, "/v1/images/generations", nil)
	imageReq.RemoteAddr = remoteAddr
	router.ServeHTTP(image, imageReq)
	if image.Code != http.StatusNoContent {
		t.Fatalf("image request expected to pass independently, got status %d", image.Code)
	}

	secondText := httptest.NewRecorder()
	secondTextReq := httptest.NewRequest(http.MethodGet, "/v1/chat/completions", nil)
	secondTextReq.RemoteAddr = remoteAddr
	router.ServeHTTP(secondText, secondTextReq)
	if secondText.Code != http.StatusTooManyRequests {
		t.Fatalf("second text request expected to be limited, got status %d", secondText.Code)
	}
}
