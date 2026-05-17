package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func newWeChatTestServer(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	store := cookie.NewStore([]byte("test-session-secret"))
	router.Use(sessions.Sessions("session", store))
	router.GET("/oauth/wechat", WeChatAuth)
	return router
}

func TestWeChatAuthRejectsMissingState(t *testing.T) {
	originalEnabled := common.WeChatAuthEnabled
	t.Cleanup(func() { common.WeChatAuthEnabled = originalEnabled })
	common.WeChatAuthEnabled = true

	router := newWeChatTestServer(t)
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/oauth/wechat?code=abc", nil)
	router.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusForbidden, recorder.Code, "missing state must be rejected as CSRF")
	require.Contains(t, recorder.Body.String(), "state is empty or not same")
}

func TestWeChatAuthRejectsMismatchedState(t *testing.T) {
	originalEnabled := common.WeChatAuthEnabled
	t.Cleanup(func() { common.WeChatAuthEnabled = originalEnabled })
	common.WeChatAuthEnabled = true

	router := newWeChatTestServer(t)
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/oauth/wechat?code=abc&state=attacker_state", nil)
	router.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusForbidden, recorder.Code, "mismatched state must be rejected (no session.oauth_state)")
}

func TestWeChatAuthDisabledShortCircuits(t *testing.T) {
	originalEnabled := common.WeChatAuthEnabled
	t.Cleanup(func() { common.WeChatAuthEnabled = originalEnabled })
	common.WeChatAuthEnabled = false

	router := newWeChatTestServer(t)
	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/oauth/wechat?code=abc&state=x", nil)
	router.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Contains(t, recorder.Body.String(), "管理员未开启")
}
