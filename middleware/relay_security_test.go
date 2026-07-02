package middleware

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
)

func setupRelaySecurityTest(t *testing.T) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	oldRelayRequestBodyLimitEnabled := common.RelayRequestBodyLimitEnabled
	oldRelayTextBodyLimitMB := common.RelayTextBodyLimitMB
	oldRelayImageBodyLimitMB := common.RelayImageBodyLimitMB
	oldCompressedRequestGuardEnabled := common.CompressedRequestGuardEnabled
	oldCompressedRequestMaxRatio := common.CompressedRequestMaxRatio
	oldRelayAttackModeEnabled := common.RelayAttackModeEnabled
	oldRelayDownstreamEnabled := common.RelayDownstreamEnabled
	oldAttackModeDisableModels := common.AttackModeDisableModels
	oldAttackModeBodyLimitPercent := common.AttackModeBodyLimitPercent
	oldRelayActiveConnectionLimitEnabled := common.RelayActiveConnectionLimitEnabled
	oldRelayRealtimeActiveConnLimit := common.RelayRealtimeActiveConnLimit
	oldRelayStreamActiveConnLimit := common.RelayStreamActiveConnLimit
	oldRedisEnabled := common.RedisEnabled
	oldRDB := common.RDB
	oldCounters := localConcurrentCounters.values

	common.RelayRequestBodyLimitEnabled = true
	common.RelayTextBodyLimitMB = 1
	common.RelayImageBodyLimitMB = 2
	common.CompressedRequestGuardEnabled = true
	common.CompressedRequestMaxRatio = 2
	common.RelayAttackModeEnabled = false
	common.RelayDownstreamEnabled = true
	common.AttackModeDisableModels = false
	common.AttackModeBodyLimitPercent = 50
	common.RelayActiveConnectionLimitEnabled = true
	common.RelayRealtimeActiveConnLimit = 1
	common.RelayStreamActiveConnLimit = 1
	common.RedisEnabled = false
	common.RDB = nil
	localConcurrentCounters.Lock()
	localConcurrentCounters.values = make(map[string]*localConcurrentCounter)
	localConcurrentCounters.Unlock()

	t.Cleanup(func() {
		common.RelayRequestBodyLimitEnabled = oldRelayRequestBodyLimitEnabled
		common.RelayTextBodyLimitMB = oldRelayTextBodyLimitMB
		common.RelayImageBodyLimitMB = oldRelayImageBodyLimitMB
		common.CompressedRequestGuardEnabled = oldCompressedRequestGuardEnabled
		common.CompressedRequestMaxRatio = oldCompressedRequestMaxRatio
		common.RelayAttackModeEnabled = oldRelayAttackModeEnabled
		common.RelayDownstreamEnabled = oldRelayDownstreamEnabled
		common.AttackModeDisableModels = oldAttackModeDisableModels
		common.AttackModeBodyLimitPercent = oldAttackModeBodyLimitPercent
		common.RelayActiveConnectionLimitEnabled = oldRelayActiveConnectionLimitEnabled
		common.RelayRealtimeActiveConnLimit = oldRelayRealtimeActiveConnLimit
		common.RelayStreamActiveConnLimit = oldRelayStreamActiveConnLimit
		common.RedisEnabled = oldRedisEnabled
		common.RDB = oldRDB
		localConcurrentCounters.Lock()
		localConcurrentCounters.values = oldCounters
		localConcurrentCounters.Unlock()
	})
}

func TestRelayRequestBodyLimitUsesRouteClassCaps(t *testing.T) {
	setupRelaySecurityTest(t)

	router := gin.New()
	router.Use(RelayRequestBodyLimit())
	router.POST("/v1/chat/completions", func(c *gin.Context) {
		_, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.Status(http.StatusRequestEntityTooLarge)
			return
		}
		c.Status(http.StatusNoContent)
	})
	router.POST("/v1/images/generations", func(c *gin.Context) {
		_, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.Status(http.StatusRequestEntityTooLarge)
			return
		}
		c.Status(http.StatusNoContent)
	})

	largeBody := strings.NewReader(strings.Repeat("a", 1<<20+1))
	textRecorder := httptest.NewRecorder()
	router.ServeHTTP(textRecorder, httptest.NewRequest(http.MethodPost, "/v1/chat/completions", largeBody))
	if textRecorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("text body expected 413, got %d", textRecorder.Code)
	}

	imageRecorder := httptest.NewRecorder()
	imageReq := httptest.NewRequest(http.MethodPost, "/v1/images/generations", strings.NewReader(strings.Repeat("a", 1<<20+1)))
	router.ServeHTTP(imageRecorder, imageReq)
	if imageRecorder.Code != http.StatusNoContent {
		t.Fatalf("image body expected to pass larger cap, got %d", imageRecorder.Code)
	}
}

func TestAttackModeTightensBodyLimit(t *testing.T) {
	setupRelaySecurityTest(t)
	common.RelayAttackModeEnabled = true
	common.AttackModeBodyLimitPercent = 50

	router := gin.New()
	router.Use(RelayRequestBodyLimit())
	router.POST("/v1/chat/completions", func(c *gin.Context) {
		_, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.Status(http.StatusRequestEntityTooLarge)
			return
		}
		c.Status(http.StatusNoContent)
	})

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(strings.Repeat("a", (1<<19)+1)))
	router.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("attack mode tightened body expected 413, got %d", recorder.Code)
	}
}

func TestCompressedRequestGuardRejectsExpansionRatio(t *testing.T) {
	setupRelaySecurityTest(t)

	var compressed bytes.Buffer
	gz := gzip.NewWriter(&compressed)
	_, _ = gz.Write([]byte(strings.Repeat("a", 128)))
	_ = gz.Close()

	router := gin.New()
	router.Use(DecompressRequestMiddleware())
	router.Use(CompressedRequestGuard())
	router.POST("/v1/chat/completions", func(c *gin.Context) {
		_, err := io.ReadAll(c.Request.Body)
		if errors.Is(err, common.ErrRequestBodyTooLarge) {
			c.Status(http.StatusRequestEntityTooLarge)
			return
		}
		if err != nil {
			c.Status(http.StatusBadRequest)
			return
		}
		c.Status(http.StatusNoContent)
	})

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewReader(compressed.Bytes()))
	req.Header.Set("Content-Encoding", "gzip")
	req.ContentLength = int64(compressed.Len())
	router.ServeHTTP(recorder, req)
	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("compressed ratio expected 413, got %d", recorder.Code)
	}
}

func TestAttackModeCanDisableModelListing(t *testing.T) {
	setupRelaySecurityTest(t)
	common.RelayAttackModeEnabled = true
	common.AttackModeDisableModels = true

	router := gin.New()
	router.Use(AttackModeGuard())
	router.GET("/v1/models", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/v1/models", nil))
	if recorder.Code != http.StatusTooManyRequests {
		t.Fatalf("attack mode models expected 429, got %d", recorder.Code)
	}
}

func TestRelayDownstreamGuard(t *testing.T) {
	setupRelaySecurityTest(t)
	common.RelayDownstreamEnabled = false

	router := gin.New()
	router.Use(RelayDownstreamGuard())
	router.POST("/v1/chat/completions", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil))
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("downstream disabled expected 503, got %d", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "downstream_disabled") {
		t.Fatalf("expected downstream_disabled response, got %s", recorder.Body.String())
	}
}

func TestRelayActiveConnectionLimit(t *testing.T) {
	setupRelaySecurityTest(t)

	entered := make(chan struct{}, 1)
	release := make(chan struct{})
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("id", 42)
		c.Next()
	})
	router.Use(RelayActiveConnectionLimit())
	router.GET("/v1/realtime", func(c *gin.Context) {
		entered <- struct{}{}
		<-release
		c.Status(http.StatusNoContent)
	})

	first := httptest.NewRecorder()
	firstDone := make(chan struct{})
	go func() {
		router.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/v1/realtime", nil))
		close(firstDone)
	}()
	<-entered

	second := httptest.NewRecorder()
	router.ServeHTTP(second, httptest.NewRequest(http.MethodGet, "/v1/realtime", nil))
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("second realtime request expected 429, got %d", second.Code)
	}

	close(release)
	<-firstDone
	if first.Code != http.StatusNoContent {
		t.Fatalf("first realtime request expected 204, got %d", first.Code)
	}
}
