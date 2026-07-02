package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCORSProductionWithoutWhitelistDisablesCrossOrigin(t *testing.T) {
	t.Setenv("ENVIRONMENT", "production")
	t.Setenv("CORS_ALLOW_ORIGINS", "")
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(CORS())
	router.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})

	sameOrigin := httptest.NewRequest(http.MethodGet, "/ping", nil)
	sameOrigin.Host = "example.com"
	sameOrigin.Header.Set("Origin", "https://example.com")
	sameRecorder := httptest.NewRecorder()
	router.ServeHTTP(sameRecorder, sameOrigin)
	if sameRecorder.Code != http.StatusOK {
		t.Fatalf("same-origin request status = %d, want %d", sameRecorder.Code, http.StatusOK)
	}

	crossOrigin := httptest.NewRequest(http.MethodGet, "/ping", nil)
	crossOrigin.Host = "example.com"
	crossOrigin.Header.Set("Origin", "https://evil.example")
	crossRecorder := httptest.NewRecorder()
	router.ServeHTTP(crossRecorder, crossOrigin)
	if crossRecorder.Code != http.StatusForbidden {
		t.Fatalf("cross-origin request status = %d, want %d", crossRecorder.Code, http.StatusForbidden)
	}
}

func TestCORSDevelopmentWithoutWhitelistAllowsCrossOrigin(t *testing.T) {
	t.Setenv("ENVIRONMENT", "local")
	t.Setenv("CORS_ALLOW_ORIGINS", "")
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(CORS())
	router.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, "pong")
	})

	request := httptest.NewRequest(http.MethodGet, "/ping", nil)
	request.Host = "example.com"
	request.Header.Set("Origin", "https://dev.example")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("development cross-origin request status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want *", got)
	}
}
