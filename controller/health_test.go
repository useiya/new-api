package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetLiveStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)

	previousManager := common.DefaultGracefulShutdownManager
	manager := common.NewGracefulShutdownManager()
	common.DefaultGracefulShutdownManager = manager
	t.Cleanup(func() {
		common.DefaultGracefulShutdownManager = previousManager
	})

	router := gin.New()
	router.GET("/api/health/live", GetLiveStatus)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/health/live", nil)
	router.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusOK, recorder.Code)
	assert.Contains(t, recorder.Body.String(), "\"message\":\"alive\"")
	assert.Contains(t, recorder.Body.String(), "\"draining\":false")
}

func TestGetReadyStatusReturnsServiceUnavailableDuringDrain(t *testing.T) {
	gin.SetMode(gin.TestMode)

	previousManager := common.DefaultGracefulShutdownManager
	manager := common.NewGracefulShutdownManager()
	manager.BeginDraining()
	common.DefaultGracefulShutdownManager = manager
	t.Cleanup(func() {
		common.DefaultGracefulShutdownManager = previousManager
	})

	router := gin.New()
	router.GET("/api/health/ready", GetReadyStatus)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/health/ready", nil)
	router.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusServiceUnavailable, recorder.Code)
	assert.Contains(t, recorder.Body.String(), "\"message\":\"instance is draining\"")
	assert.Contains(t, recorder.Body.String(), "\"draining\":true")
}
