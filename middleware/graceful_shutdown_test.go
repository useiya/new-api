package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGracefulShutdownAllowsRequestsBeforeDrain(t *testing.T) {
	gin.SetMode(gin.TestMode)

	manager := common.NewGracefulShutdownManager()
	router := gin.New()
	router.Use(GracefulShutdown(manager))
	router.GET("/api/test", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/test", nil)
	router.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusNoContent, recorder.Code)
	assert.Equal(t, int64(0), manager.ActiveRequests())
}

func TestGracefulShutdownRejectsNewRequestsDuringDrain(t *testing.T) {
	gin.SetMode(gin.TestMode)

	manager := common.NewGracefulShutdownManager()
	manager.BeginDraining()

	router := gin.New()
	router.Use(GracefulShutdown(manager))
	router.GET("/api/test", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/test", nil)
	router.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusServiceUnavailable, recorder.Code)
	assert.Equal(t, "close", recorder.Header().Get("Connection"))
	assert.Equal(t, "10", recorder.Header().Get("Retry-After"))
	assert.Contains(t, recorder.Body.String(), "instance is shutting down")
	assert.Equal(t, int64(0), manager.ActiveRequests())
}

func TestGracefulShutdownAllowsHealthChecksDuringDrain(t *testing.T) {
	gin.SetMode(gin.TestMode)

	manager := common.NewGracefulShutdownManager()
	manager.BeginDraining()

	router := gin.New()
	router.Use(GracefulShutdown(manager))
	router.GET("/api/health/live", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	router.GET("/api/health/ready", func(c *gin.Context) {
		c.Status(http.StatusServiceUnavailable)
	})

	liveRecorder := httptest.NewRecorder()
	liveRequest := httptest.NewRequest(http.MethodGet, "/api/health/live", nil)
	router.ServeHTTP(liveRecorder, liveRequest)
	require.Equal(t, http.StatusOK, liveRecorder.Code)

	readyRecorder := httptest.NewRecorder()
	readyRequest := httptest.NewRequest(http.MethodGet, "/api/health/ready", nil)
	router.ServeHTTP(readyRecorder, readyRequest)
	require.Equal(t, http.StatusServiceUnavailable, readyRecorder.Code)

	assert.Equal(t, int64(0), manager.ActiveRequests())
}
