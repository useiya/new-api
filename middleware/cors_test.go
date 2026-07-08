package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCORSDisabledWithoutConfiguration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setCorsEnv(t, "", "")

	router := gin.New()
	router.Use(CORS())
	router.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/test", nil)
	request.Header.Set("Origin", "https://example.com")
	router.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusNoContent, recorder.Code)
	assert.Empty(t, recorder.Header().Get("Access-Control-Allow-Origin"))
}

func TestCORSWhitelistModeAllowsConfiguredOrigin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setCorsEnv(t, "https://example.com,https://admin.example.com", "")

	router := gin.New()
	router.Use(CORS())
	router.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/test", nil)
	request.Header.Set("Origin", "https://admin.example.com")
	router.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusNoContent, recorder.Code)
	assert.Equal(t, "https://admin.example.com", recorder.Header().Get("Access-Control-Allow-Origin"))
}

func TestCORSAllowAllOriginsMode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setCorsEnv(t, "", "true")

	router := gin.New()
	router.Use(CORS())
	router.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/test", nil)
	request.Header.Set("Origin", "https://example.com")
	router.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusNoContent, recorder.Code)
	assert.NotEmpty(t, recorder.Header().Get("Access-Control-Allow-Origin"))
}

func setCorsEnv(t *testing.T, origins string, allowAll string) {
	t.Helper()
	previousOrigins, hasOrigins := os.LookupEnv("CORS_ALLOW_ORIGINS")
	previousAllowAll, hasAllowAll := os.LookupEnv("CORS_ALLOW_ALL_ORIGINS")

	if origins == "" {
		require.NoError(t, os.Unsetenv("CORS_ALLOW_ORIGINS"))
	} else {
		require.NoError(t, os.Setenv("CORS_ALLOW_ORIGINS", origins))
	}

	if allowAll == "" {
		require.NoError(t, os.Unsetenv("CORS_ALLOW_ALL_ORIGINS"))
	} else {
		require.NoError(t, os.Setenv("CORS_ALLOW_ALL_ORIGINS", allowAll))
	}

	t.Cleanup(func() {
		if hasOrigins {
			_ = os.Setenv("CORS_ALLOW_ORIGINS", previousOrigins)
		} else {
			_ = os.Unsetenv("CORS_ALLOW_ORIGINS")
		}

		if hasAllowAll {
			_ = os.Setenv("CORS_ALLOW_ALL_ORIGINS", previousAllowAll)
		} else {
			_ = os.Unsetenv("CORS_ALLOW_ALL_ORIGINS")
		}
	})
}
