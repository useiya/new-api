package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestParseLogTypeQueryAllowsExplicitUnknown(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest(http.MethodGet, "/api/log/?type=0", nil)
	require.Equal(t, model.LogTypeUnknown, parseLogTypeQuery(ctx, "type"))
}

func TestParseLogTypeQueryUsesUnsetForMissingOrInvalidValue(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest(http.MethodGet, "/api/log/?type=bad", nil)
	require.Equal(t, model.LogTypeUnset, parseLogTypeQuery(ctx, "type"))
	require.Equal(t, model.LogTypeUnset, parseLogTypeQuery(ctx, "exclude_type"))
}
