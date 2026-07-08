package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestSessionActivityCheckAllowsLoginWithExpiredCookie(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(sessions.Sessions("session", cookie.NewStore([]byte("session-timeout-test"))))
	router.Use(SessionActivityCheck())
	router.GET("/seed-expired-session", func(c *gin.Context) {
		session := sessions.Default(c)
		session.Set(sessionKeyUserId, 1)
		session.Set(sessionKeyCreatedAt, time.Now().Add(-SessionAbsoluteTimeout-time.Hour).Format(time.RFC3339))
		require.NoError(t, session.Save())
		c.Status(http.StatusNoContent)
	})
	router.POST("/api/user/login", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"success": true})
	})

	seedRecorder := httptest.NewRecorder()
	seedRequest := httptest.NewRequest(http.MethodGet, "/seed-expired-session", nil)
	router.ServeHTTP(seedRecorder, seedRequest)
	require.Equal(t, http.StatusNoContent, seedRecorder.Code)

	loginRecorder := httptest.NewRecorder()
	loginRequest := httptest.NewRequest(http.MethodPost, "/api/user/login", nil)
	for _, cookie := range seedRecorder.Result().Cookies() {
		loginRequest.AddCookie(cookie)
	}
	router.ServeHTTP(loginRecorder, loginRequest)

	require.Equal(t, http.StatusOK, loginRecorder.Code)
}
