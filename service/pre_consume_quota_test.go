package service

import (
	"net/http/httptest"
	"testing"

	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestPreConsumeQuotaErrorsAreRecordable(t *testing.T) {
	testCases := []struct {
		name          string
		setup         func(t *testing.T)
		relayInfo     *relaycommon.RelayInfo
		preConsume    int
		expectedCode  types.ErrorCode
		expectedError string
	}{
		{
			name: "user quota insufficient",
			setup: func(t *testing.T) {
				seedUser(t, 91001, 0)
			},
			relayInfo: &relaycommon.RelayInfo{
				UserId: 91001,
			},
			preConsume:    1,
			expectedCode:  types.ErrorCodeInsufficientUserQuota,
			expectedError: "用户额度不足",
		},
		{
			name: "token quota insufficient",
			setup: func(t *testing.T) {
				seedUser(t, 91002, 20)
				seedToken(t, 91002, 91002, "sk-limited", 1)
			},
			relayInfo: &relaycommon.RelayInfo{
				UserId:   91002,
				TokenId:  91002,
				TokenKey: "sk-limited",
			},
			preConsume:    10,
			expectedCode:  types.ErrorCodePreConsumeTokenQuotaFailed,
			expectedError: "token quota is not enough",
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			truncate(t)
			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(w)
			tc.setup(t)

			err := PreConsumeQuota(ctx, tc.preConsume, tc.relayInfo)

			require.NotNil(t, err)
			require.Equal(t, tc.expectedCode, err.GetErrorCode())
			require.Contains(t, err.Error(), tc.expectedError)
			require.True(t, types.IsRecordErrorLog(err))
		})
	}
}
