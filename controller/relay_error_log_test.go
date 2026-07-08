package controller

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestProcessChannelErrorRecordsReasoningEffort(t *testing.T) {
	db := setupAuditControllerTestDB(t)
	previousErrorLogEnabled := constant.ErrorLogEnabled
	constant.ErrorLogEnabled = true
	t.Cleanup(func() {
		constant.ErrorLogEnabled = previousErrorLogEnabled
	})

	require.NoError(t, db.Create(&model.User{
		Id:          9,
		Username:    "relay-user",
		Role:        common.RoleCommonUser,
		Status:      common.UserStatusEnabled,
		DisplayName: "relay-user",
	}).Error)

	gin.SetMode(gin.TestMode)
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	ctx.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
	ctx.Set("id", 9)
	ctx.Set("username", "relay-user")
	ctx.Set("token_id", 12)
	ctx.Set("token_name", "relay-token")
	ctx.Set("original_model", "gpt-5.5")
	ctx.Set("group", "default")
	ctx.Set("channel_id", 36)
	ctx.Set("channel_name", "test-channel")
	ctx.Set("channel_type", 1)

	processChannelError(
		ctx,
		&relaycommon.RelayInfo{ReasoningEffort: "medium"},
		*types.NewChannelError(36, 1, "test-channel", false, "", false),
		types.NewOpenAIError(errors.New("upstream unavailable"), types.ErrorCodeBadResponseStatusCode, http.StatusServiceUnavailable),
	)

	var log model.Log
	require.NoError(t, db.First(&log).Error)
	require.Equal(t, model.LogTypeError, log.Type)

	other, err := common.StrToMap(log.Other)
	require.NoError(t, err)
	require.Equal(t, "medium", other["reasoning_effort"])
}
