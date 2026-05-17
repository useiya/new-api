package controller

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Calcium-Ion/go-epay/epay"
	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func seedEpayProviderWith(t *testing.T, db *gorm.DB, name, pid, pkey string) *model.PaymentProviderInstance {
	t.Helper()
	provider := &model.PaymentProviderInstance{
		ProviderKey:    model.PaymentProviderEpay,
		Name:           name,
		Config:         `{"pid":"` + pid + `","pkey":"` + pkey + `","apiBase":"https://pay.example.com"}`,
		SupportedTypes: model.PaymentTypeAlipay + "," + model.PaymentTypeWxpay,
		Enabled:        true,
	}
	require.NoError(t, db.Create(provider).Error)
	return provider
}

func newEpayNotifyRequestWithKey(t *testing.T, tradeNo string, money string, pid string, pkey string) *epayTestRequest {
	t.Helper()
	params := epay.GenerateParams(map[string]string{
		"pid":          pid,
		"type":         model.PaymentTypeAlipay,
		"trade_no":     "20260517000000000000",
		"out_trade_no": tradeNo,
		"name":         "TUC50",
		"money":        money,
		"trade_status": epay.StatusTradeSuccess,
	}, pkey)
	form := url.Values{}
	for key, value := range params {
		form.Set(key, value)
	}
	return &epayTestRequest{body: form.Encode()}
}

type epayTestRequest struct {
	body string
}

func TestEpayNotifyRejectsForeignProviderSignature(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	seedAlipayControllerUser(t, db, 6001, 0)
	providerA := seedEpayProviderWith(t, db, "merchant A", "PIDA", "SECRETA")
	_ = seedEpayProviderWith(t, db, "merchant B", "PIDB", "SECRETB")
	configureEpayCallbackTestState(t)

	topUp := &model.TopUp{
		UserId:          6001,
		Amount:          50,
		Money:           365,
		TradeNo:         "USR6001_OWNED_BY_A",
		PaymentMethod:   model.PaymentTypeAlipay,
		PaymentProvider: model.PaymentProviderEpay,
		ProviderId:      providerA.Id,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	// Provider B 用自己的密钥签名同一个订单号
	reqB := newEpayNotifyRequestWithKey(t, topUp.TradeNo, "365.00", "PIDB", "SECRETB")

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest("POST", "/api/user/epay/notify", strings.NewReader(reqB.body))
	ctx.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	EpayNotify(ctx)

	require.Equal(t, "fail", recorder.Body.String(), "merchant B 用自己的密钥签名不能完成 merchant A 的订单")

	var saved model.TopUp
	require.NoError(t, db.Where("trade_no = ?", topUp.TradeNo).First(&saved).Error)
	require.Equal(t, common.TopUpStatusPending, saved.Status)
	require.Zero(t, saved.CompleteTime)
}

func TestEpayNotifyAcceptsCorrectProviderSignature(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	seedAlipayControllerUser(t, db, 6002, 0)
	providerA := seedEpayProviderWith(t, db, "merchant A", "PIDA", "SECRETA")
	configureEpayCallbackTestState(t)

	topUp := &model.TopUp{
		UserId:          6002,
		Amount:          50,
		Money:           365,
		TradeNo:         "USR6002_OWNED_BY_A_OK",
		PaymentMethod:   model.PaymentTypeAlipay,
		PaymentProvider: model.PaymentProviderEpay,
		ProviderId:      providerA.Id,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	reqA := newEpayNotifyRequestWithKey(t, topUp.TradeNo, "365.00", "PIDA", "SECRETA")
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest("POST", "/api/user/epay/notify", strings.NewReader(reqA.body))
	ctx.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	EpayNotify(ctx)

	require.Equal(t, "success", recorder.Body.String())
	var saved model.TopUp
	require.NoError(t, db.Where("trade_no = ?", topUp.TradeNo).First(&saved).Error)
	require.Equal(t, common.TopUpStatusSuccess, saved.Status)
}

func TestEpayNotifyLegacyTopUpWithoutProviderID(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	seedAlipayControllerUser(t, db, 6003, 0)
	seedEasyPayProvider(t, db)
	configureEpayCallbackTestState(t)

	topUp := &model.TopUp{
		UserId:          6003,
		Amount:          50,
		Money:           365,
		TradeNo:         "USR6003_LEGACY_EPAY",
		PaymentMethod:   model.PaymentTypeAlipay,
		PaymentProvider: model.PaymentProviderEpay,
		ProviderId:      0,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = newEpayNotifyRequest(t, topUp.TradeNo, "365.00")
	EpayNotify(ctx)

	require.Equal(t, "success", recorder.Body.String(), "legacy topup (provider_id=0) 必须继续可结算")
}
