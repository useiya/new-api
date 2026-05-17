package controller

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestRequestOfficialAlipayTopupPersistsProviderID(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	privateKeyPEM, publicKeyPEM := generateControllerAlipayRSAKeyPair(t)
	seedAlipayControllerUser(t, db, 5001, 0)
	seedOfficialAlipayProvider(t, db, privateKeyPEM, publicKeyPEM)
	configureOfficialAlipayTestState(t)

	var provider model.PaymentProviderInstance
	require.NoError(t, db.Where("provider_key = ?", model.PaymentProviderAlipay).First(&provider).Error)

	body := bytes.NewBufferString(`{"amount":50,"payment_method":"alipay"}`)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/pay", body)
	ctx.Request.Header.Set("Content-Type", "application/json")

	requestOfficialAlipayTopup(ctx, &EpayRequest{Amount: 50, PaymentMethod: model.PaymentTypeAlipay}, 5001, 365, nil)

	require.Equal(t, http.StatusOK, recorder.Code)

	var saved model.TopUp
	require.NoError(t, db.Where("user_id = ?", 5001).Last(&saved).Error)
	require.Equal(t, provider.Id, saved.ProviderId, "TopUp must carry the originating provider_id")
	require.Equal(t, model.PaymentProviderAlipay, saved.PaymentProvider)
}

func TestRequestOfficialAlipayTopupReturnsErrorWhenNoProvider(t *testing.T) {
	setupAlipayControllerTestDB(t)
	seedAlipayControllerUser(t, model.DB, 5002, 0)
	configureOfficialAlipayTestState(t)

	body := bytes.NewBufferString(`{"amount":50,"payment_method":"alipay"}`)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/pay", body)
	ctx.Request.Header.Set("Content-Type", "application/json")

	requestOfficialAlipayTopup(ctx, &EpayRequest{Amount: 50, PaymentMethod: model.PaymentTypeAlipay}, 5002, 365, nil)

	require.Equal(t, http.StatusOK, recorder.Code)
	var response struct {
		Message string `json:"message"`
		Data    string `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	require.Equal(t, "error", response.Message)
	require.Contains(t, response.Data, "未配置")
}

func TestAlipayNotifyIsIdempotentForRepeatedNotifications(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	privateKeyPEM, publicKeyPEM := generateControllerAlipayRSAKeyPair(t)
	seedAlipayControllerUser(t, db, 5003, 0)
	seedOfficialAlipayProvider(t, db, privateKeyPEM, publicKeyPEM)

	var provider model.PaymentProviderInstance
	require.NoError(t, db.Where("provider_key = ?", model.PaymentProviderAlipay).First(&provider).Error)

	topUp := &model.TopUp{
		UserId:          5003,
		Amount:          50,
		Money:           365,
		TradeNo:         "USR5003_IDEMPOTENT",
		PaymentMethod:   model.PaymentTypeAlipay,
		PaymentProvider: model.PaymentProviderAlipay,
		ProviderId:      provider.Id,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	form := buildSignedAlipayNotify(t, privateKeyPEM, topUp.TradeNo, "365.00", "2026000000000001", "2088000000000001")

	for i := 0; i < 3; i++ {
		recorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)
		ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/alipay/notify", strings.NewReader(form.Encode()))
		ctx.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		AlipayNotify(ctx)
		require.Equalf(t, "success", recorder.Body.String(), "notify attempt #%d should return success", i+1)
	}

	var user model.User
	require.NoError(t, db.Where("id = ?", 5003).First(&user).Error)
	require.Equal(t, 25000000, user.Quota, "quota must only be credited once across repeated notifications")
}

func TestAlipayNotifyAllowsAnySellerWhenNotConfigured(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	privateKeyPEM, publicKeyPEM := generateControllerAlipayRSAKeyPair(t)
	seedAlipayControllerUser(t, db, 5004, 0)
	seedOfficialAlipayProvider(t, db, privateKeyPEM, publicKeyPEM)

	var provider model.PaymentProviderInstance
	require.NoError(t, db.Where("provider_key = ?", model.PaymentProviderAlipay).First(&provider).Error)

	topUp := &model.TopUp{
		UserId:          5004,
		Amount:          50,
		Money:           365,
		TradeNo:         "USR5004_NO_SELLER_CFG",
		PaymentMethod:   model.PaymentTypeAlipay,
		PaymentProvider: model.PaymentProviderAlipay,
		ProviderId:      provider.Id,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	form := buildSignedAlipayNotify(t, privateKeyPEM, topUp.TradeNo, "365.00", "2026000000000001", "2088999999999999")

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/alipay/notify", strings.NewReader(form.Encode()))
	ctx.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	AlipayNotify(ctx)

	require.Equal(t, "success", recorder.Body.String(), "without sellerId configured, any seller_id must be accepted")

	var saved model.TopUp
	require.NoError(t, db.Where("trade_no = ?", topUp.TradeNo).First(&saved).Error)
	require.Equal(t, common.TopUpStatusSuccess, saved.Status)
}

func TestAlipayNotifyAcceptsMatchingSellerID(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	privateKeyPEM, publicKeyPEM := generateControllerAlipayRSAKeyPair(t)
	seedAlipayControllerUser(t, db, 5005, 0)

	provider := &model.PaymentProviderInstance{
		ProviderKey:    model.PaymentProviderAlipay,
		Name:           "alipay with seller whitelist",
		Config:         fmt.Sprintf(`{"appId":"2026000000000001","privateKey":%q,"publicKey":%q,"sellerId":"2088000000000077"}`, privateKeyPEM, publicKeyPEM),
		SupportedTypes: model.PaymentTypeAlipay,
		Enabled:        true,
	}
	require.NoError(t, db.Create(provider).Error)

	topUp := &model.TopUp{
		UserId:          5005,
		Amount:          50,
		Money:           365,
		TradeNo:         "USR5005_MATCH_SELLER",
		PaymentMethod:   model.PaymentTypeAlipay,
		PaymentProvider: model.PaymentProviderAlipay,
		ProviderId:      provider.Id,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	form := buildSignedAlipayNotify(t, privateKeyPEM, topUp.TradeNo, "365.00", "2026000000000001", "2088000000000077")

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/alipay/notify", strings.NewReader(form.Encode()))
	ctx.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	AlipayNotify(ctx)

	require.Equal(t, "success", recorder.Body.String())
	var saved model.TopUp
	require.NoError(t, db.Where("trade_no = ?", topUp.TradeNo).First(&saved).Error)
	require.Equal(t, common.TopUpStatusSuccess, saved.Status)

	var user model.User
	require.NoError(t, db.Where("id = ?", 5005).First(&user).Error)
	require.Equal(t, 25000000, user.Quota)
}

func TestAlipayNotifyAllowsLegacyTopUpWithZeroProviderID(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	privateKeyPEM, publicKeyPEM := generateControllerAlipayRSAKeyPair(t)
	seedAlipayControllerUser(t, db, 5006, 0)
	seedOfficialAlipayProvider(t, db, privateKeyPEM, publicKeyPEM)

	topUp := &model.TopUp{
		UserId:          5006,
		Amount:          50,
		Money:           365,
		TradeNo:         "USR5006_LEGACY",
		PaymentMethod:   model.PaymentTypeAlipay,
		PaymentProvider: model.PaymentProviderAlipay,
		ProviderId:      0,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	form := buildSignedAlipayNotify(t, privateKeyPEM, topUp.TradeNo, "365.00", "2026000000000001", "2088000000000001")

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/alipay/notify", strings.NewReader(form.Encode()))
	ctx.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	AlipayNotify(ctx)

	require.Equal(t, "success", recorder.Body.String(), "legacy TopUp with provider_id=0 must still settle")
}

func TestAlipayNotifyRejectsMissingTopUp(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	privateKeyPEM, publicKeyPEM := generateControllerAlipayRSAKeyPair(t)
	seedAlipayControllerUser(t, db, 5007, 0)
	seedOfficialAlipayProvider(t, db, privateKeyPEM, publicKeyPEM)

	form := buildSignedAlipayNotify(t, privateKeyPEM, "NEVER_CREATED_TRADE_NO", "365.00", "2026000000000001", "2088000000000001")

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/alipay/notify", strings.NewReader(form.Encode()))
	ctx.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	AlipayNotify(ctx)

	require.Equal(t, "fail", recorder.Body.String())
}

func TestAlipayNotifyAcknowledgesNonSuccessTradeStatusWithoutCrediting(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	privateKeyPEM, publicKeyPEM := generateControllerAlipayRSAKeyPair(t)
	seedAlipayControllerUser(t, db, 5008, 0)
	seedOfficialAlipayProvider(t, db, privateKeyPEM, publicKeyPEM)

	var provider model.PaymentProviderInstance
	require.NoError(t, db.Where("provider_key = ?", model.PaymentProviderAlipay).First(&provider).Error)

	topUp := &model.TopUp{
		UserId:          5008,
		Amount:          50,
		Money:           365,
		TradeNo:         "USR5008_WAIT_BUYER_PAY",
		PaymentMethod:   model.PaymentTypeAlipay,
		PaymentProvider: model.PaymentProviderAlipay,
		ProviderId:      provider.Id,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	params := map[string]string{
		"app_id":       "2026000000000001",
		"buyer_id":     "2088000000000000",
		"charset":      "utf-8",
		"out_trade_no": topUp.TradeNo,
		"seller_id":    "2088000000000001",
		"subject":      "TUC50",
		"total_amount": "365.00",
		"trade_no":     "2026051400000000000000005",
		"trade_status": "WAIT_BUYER_PAY",
	}
	signature, err := signControllerAlipayParams(privateKeyPEM, params)
	require.NoError(t, err)
	params["sign"] = signature
	params["sign_type"] = "RSA2"

	form := url.Values{}
	for _, key := range sortedAlipayKeys(params) {
		form.Set(key, params[key])
	}

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/alipay/notify", strings.NewReader(form.Encode()))
	ctx.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	AlipayNotify(ctx)

	require.Equal(t, "success", recorder.Body.String())

	var saved model.TopUp
	require.NoError(t, db.Where("trade_no = ?", topUp.TradeNo).First(&saved).Error)
	require.Equal(t, common.TopUpStatusPending, saved.Status, "non-success trade_status must not settle the order")

	var user model.User
	require.NoError(t, db.Where("id = ?", 5008).First(&user).Error)
	require.Zero(t, user.Quota)
}

func TestAlipayNotifyRejectsUnknownAppID(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	privateKeyPEM, publicKeyPEM := generateControllerAlipayRSAKeyPair(t)
	seedAlipayControllerUser(t, db, 5009, 0)
	seedOfficialAlipayProvider(t, db, privateKeyPEM, publicKeyPEM)

	form := buildSignedAlipayNotify(t, privateKeyPEM, "USR5009_UNKNOWN_APP", "365.00", "9999999999999999", "2088000000000001")

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/alipay/notify", strings.NewReader(form.Encode()))
	ctx.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	AlipayNotify(ctx)

	require.Equal(t, "fail", recorder.Body.String())
}

func TestAlipayNotifyRejectsEmptyForm(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	_, _ = generateControllerAlipayRSAKeyPair(t)
	_ = db

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/alipay/notify", strings.NewReader(""))
	ctx.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	AlipayNotify(ctx)

	require.Equal(t, "fail", recorder.Body.String())
}

func TestAlipayNotifyDoesNotInterfereWithEpayFlow(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	seedAlipayControllerUser(t, db, 5010, 0)
	seedEasyPayProvider(t, db)
	configureEpayCallbackTestState(t)

	topUp := &model.TopUp{
		UserId:          5010,
		Amount:          50,
		Money:           365,
		TradeNo:         "USR5010_EPAY",
		PaymentMethod:   model.PaymentTypeAlipay,
		PaymentProvider: model.PaymentProviderEpay,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = newEpayNotifyRequest(t, topUp.TradeNo, "365.00")
	EpayNotify(ctx)

	require.Equal(t, "success", recorder.Body.String())

	var saved model.TopUp
	require.NoError(t, db.Where("trade_no = ?", topUp.TradeNo).First(&saved).Error)
	require.Equal(t, common.TopUpStatusSuccess, saved.Status)

	var user model.User
	require.NoError(t, db.Where("id = ?", 5010).First(&user).Error)
	require.Equal(t, 25000000, user.Quota)
}

func TestAlipayNotifyDisabledProviderIsIgnored(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	privateKeyPEM, publicKeyPEM := generateControllerAlipayRSAKeyPair(t)
	seedAlipayControllerUser(t, db, 5011, 0)

	disabledProvider := &model.PaymentProviderInstance{
		ProviderKey:    model.PaymentProviderAlipay,
		Name:           "disabled alipay",
		Config:         fmt.Sprintf(`{"appId":"2026000000000001","privateKey":%q,"publicKey":%q}`, privateKeyPEM, publicKeyPEM),
		SupportedTypes: model.PaymentTypeAlipay,
		Enabled:        false,
	}
	require.NoError(t, db.Create(disabledProvider).Error)

	form := buildSignedAlipayNotify(t, privateKeyPEM, "USR5011_TRADE_NO", "365.00", "2026000000000001", "2088000000000001")

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/alipay/notify", strings.NewReader(form.Encode()))
	ctx.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	AlipayNotify(ctx)

	require.Equal(t, "fail", recorder.Body.String(), "disabled providers must not receive callbacks")
}

func TestAlipayNotifyMultipleProvidersRouteByAppID(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	privateKeyPEMA, publicKeyPEMA := generateControllerAlipayRSAKeyPair(t)
	privateKeyPEMB, publicKeyPEMB := generateControllerAlipayRSAKeyPair(t)
	seedAlipayControllerUser(t, db, 5012, 0)

	providerA := &model.PaymentProviderInstance{
		ProviderKey:    model.PaymentProviderAlipay,
		Name:           "merchant A",
		Config:         fmt.Sprintf(`{"appId":"2026000000000A","privateKey":%q,"publicKey":%q}`, privateKeyPEMA, publicKeyPEMA),
		SupportedTypes: model.PaymentTypeAlipay,
		Enabled:        true,
	}
	require.NoError(t, db.Create(providerA).Error)
	providerB := &model.PaymentProviderInstance{
		ProviderKey:    model.PaymentProviderAlipay,
		Name:           "merchant B",
		Config:         fmt.Sprintf(`{"appId":"2026000000000B","privateKey":%q,"publicKey":%q}`, privateKeyPEMB, publicKeyPEMB),
		SupportedTypes: model.PaymentTypeAlipay,
		Enabled:        true,
	}
	require.NoError(t, db.Create(providerB).Error)

	topUp := &model.TopUp{
		UserId:          5012,
		Amount:          50,
		Money:           365,
		TradeNo:         "USR5012_OWNED_BY_B",
		PaymentMethod:   model.PaymentTypeAlipay,
		PaymentProvider: model.PaymentProviderAlipay,
		ProviderId:      providerB.Id,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	form := buildSignedAlipayNotify(t, privateKeyPEMB, topUp.TradeNo, "365.00", "2026000000000B", "2088000000000001")

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/alipay/notify", strings.NewReader(form.Encode()))
	ctx.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	AlipayNotify(ctx)

	require.Equal(t, "success", recorder.Body.String())
	var saved model.TopUp
	require.NoError(t, db.Where("trade_no = ?", topUp.TradeNo).First(&saved).Error)
	require.Equal(t, common.TopUpStatusSuccess, saved.Status)
	require.Equal(t, providerB.Id, saved.ProviderId)
}

func buildSignedAlipayNotify(t *testing.T, privateKeyPEM, tradeNo, totalAmount, appID, sellerID string) url.Values {
	t.Helper()
	params := map[string]string{
		"app_id":       appID,
		"buyer_id":     "2088000000000000",
		"charset":      "utf-8",
		"gmt_payment":  "2026-05-14 10:00:00",
		"notify_time":  "2026-05-14 10:00:01",
		"out_trade_no": tradeNo,
		"seller_id":    sellerID,
		"subject":      "TUC50",
		"total_amount": totalAmount,
		"trade_no":     "2026051400000000999999999",
		"trade_status": "TRADE_SUCCESS",
	}
	signature, err := signControllerAlipayParams(privateKeyPEM, params)
	require.NoError(t, err)
	params["sign"] = signature
	params["sign_type"] = "RSA2"

	form := url.Values{}
	for _, key := range sortedAlipayKeys(params) {
		form.Set(key, params[key])
	}
	return form
}
