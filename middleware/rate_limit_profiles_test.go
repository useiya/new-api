package middleware

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestLoginRateLimitUsesConfiguredThreshold(t *testing.T) {
	gin.SetMode(gin.TestMode)

	oldRedisEnabled := common.RedisEnabled
	oldRDB := common.RDB
	oldLimit := common.LoginRateLimitNum
	oldDuration := common.LoginRateLimitDuration
	oldStore := rateLimitStore
	oldStoreOnce := rateLimitStoreOnce

	common.RedisEnabled = false
	common.RDB = nil
	common.LoginRateLimitNum = 1
	common.LoginRateLimitDuration = 60
	rateLimitStore = nil
	rateLimitStoreOnce = sync.Once{}

	t.Cleanup(func() {
		common.RedisEnabled = oldRedisEnabled
		common.RDB = oldRDB
		common.LoginRateLimitNum = oldLimit
		common.LoginRateLimitDuration = oldDuration
		rateLimitStore = oldStore
		rateLimitStoreOnce = oldStoreOnce
	})

	router := gin.New()
	router.Use(LoginRateLimit())
	router.POST("/api/user/login", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	body := []byte(`{"username":"apiManager","password":"secret"}`)
	firstRecorder := httptest.NewRecorder()
	firstRequest := httptest.NewRequest(http.MethodPost, "/api/user/login", bytes.NewReader(body))
	firstRequest.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(firstRecorder, firstRequest)
	require.Equal(t, http.StatusNoContent, firstRecorder.Code)

	secondRecorder := httptest.NewRecorder()
	secondRequest := httptest.NewRequest(http.MethodPost, "/api/user/login", bytes.NewReader(body))
	secondRequest.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(secondRecorder, secondRequest)
	require.Equal(t, http.StatusTooManyRequests, secondRecorder.Code)
}

func TestSecurityHeadersCanBeConfiguredForDeployment(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("ENVIRONMENT", "local")
	t.Setenv("SECURITY_X_FRAME_OPTIONS", "SAMEORIGIN")
	t.Setenv("SECURITY_CSP_CONNECT_SRC", "'self' https://api.example.com wss:")
	t.Setenv("SECURITY_CSP_FRAME_ANCESTORS", "'self' https://admin.example.com")

	router := gin.New()
	router.Use(SecurityHeaders())
	router.GET("/", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	router.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusNoContent, recorder.Code)
	require.Equal(t, "SAMEORIGIN", recorder.Header().Get("X-Frame-Options"))
	csp := recorder.Header().Get("Content-Security-Policy")
	require.Contains(t, csp, "connect-src 'self' https://api.example.com wss:")
	require.Contains(t, csp, "frame-ancestors 'self' https://admin.example.com")
}
