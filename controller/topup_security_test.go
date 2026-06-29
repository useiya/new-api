package controller

import (
	"os"
	"testing"

	"github.com/Calcium-Ion/go-epay/epay"
	"github.com/stretchr/testify/require"
)

func TestSafeEpayLogSummariesDoNotExposeRawSignatureOrPayload(t *testing.T) {
	params := map[string]string{
		"sign":         "super-secret-signature",
		"sign_type":    "MD5",
		"trade_no":     "provider-order",
		"out_trade_no": "local-order",
		"type":         "alipay",
		"trade_status": epay.StatusTradeSuccess,
		"money":        "1.23",
		"name":         "private product name",
	}
	paramsSummary := safeEpayParamsSummary(params)
	require.NotContains(t, paramsSummary, "super-secret-signature")
	require.NotContains(t, paramsSummary, "private product name")
	require.Contains(t, paramsSummary, "has_sign=true")

	verifySummary := safeEpayVerifySummary(&epay.VerifyRes{
		Type:           "alipay",
		TradeNo:        "provider-order",
		ServiceTradeNo: "local-order",
		Name:           "private product name",
		Money:          "1.23",
		TradeStatus:    epay.StatusTradeSuccess,
		VerifyStatus:   true,
	})
	require.NotContains(t, verifySummary, "private product name")
	require.Contains(t, verifySummary, "verify_status=true")
}

func TestEpayWebhookLogsDoNotIncludeRawParamsOrVerifyInfo(t *testing.T) {
	source, err := os.ReadFile("topup.go")
	require.NoError(t, err)

	src := string(source)
	forbidden := []string{
		"params=%q",
		"verify_info=%q",
		"common.GetJsonString(params)",
		"common.GetJsonString(verifyInfo)",
	}
	for _, token := range forbidden {
		require.NotContains(t, src, token)
	}
}
