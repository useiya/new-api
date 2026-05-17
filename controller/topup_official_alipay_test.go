package controller

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/Calcium-Ion/go-epay/epay"
	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/QuantumNous/new-api/setting/system_setting"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestRequestOfficialAlipayTopupReturnsGatewayForm(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	privateKeyPEM, publicKeyPEM := generateControllerAlipayRSAKeyPair(t)
	seedAlipayControllerUser(t, db, 11, 0)
	seedOfficialAlipayProvider(t, db, privateKeyPEM, publicKeyPEM)
	configureOfficialAlipayTestState(t)

	body := bytes.NewBufferString(`{"amount":50,"payment_method":"alipay"}`)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/pay", body)
	ctx.Request.Header.Set("Content-Type", "application/json")

	requestOfficialAlipayTopup(ctx, &EpayRequest{Amount: 50, PaymentMethod: model.PaymentTypeAlipay}, 11, 365, nil)

	require.Equal(t, http.StatusOK, recorder.Code)
	var response struct {
		Message string `json:"message"`
		URL     string `json:"url"`
		Data    struct {
			Method    string `json:"method"`
			ReturnURL string `json:"return_url"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	require.Equal(t, "success", response.Message)
	require.Equal(t, service.DefaultAlipayGatewayURL, response.URL)
	require.Equal(t, "alipay.trade.page.pay", response.Data.Method)
	require.Equal(t, "https://merchant.example.com/console/topup", response.Data.ReturnURL)

	var saved model.TopUp
	require.NoError(t, db.Where("payment_provider = ?", model.PaymentProviderAlipay).Last(&saved).Error)
	require.Equal(t, common.TopUpStatusPending, saved.Status)
	require.Equal(t, model.PaymentProviderAlipay, saved.PaymentProvider)
	require.Equal(t, model.PaymentTypeAlipay, saved.PaymentMethod)
}

func TestAlipayNotifyCompletesPendingTopUp(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	privateKeyPEM, publicKeyPEM := generateControllerAlipayRSAKeyPair(t)
	seedAlipayControllerUser(t, db, 12, 0)
	seedOfficialAlipayProvider(t, db, privateKeyPEM, publicKeyPEM)

	topUp := &model.TopUp{
		UserId:          12,
		Amount:          50,
		Money:           365,
		TradeNo:         "USR12NO123456",
		PaymentMethod:   model.PaymentTypeAlipay,
		PaymentProvider: model.PaymentProviderAlipay,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	params := map[string]string{
		"app_id":       "2026000000000001",
		"buyer_id":     "2088000000000000",
		"charset":      "utf-8",
		"gmt_payment":  "2026-05-14 10:00:00",
		"notify_time":  "2026-05-14 10:00:01",
		"out_trade_no": topUp.TradeNo,
		"seller_id":    "2088000000000001",
		"subject":      "TUC50",
		"total_amount": "365.00",
		"trade_no":     "2026051400000000000000001",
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

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/alipay/notify", strings.NewReader(form.Encode()))
	ctx.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	AlipayNotify(ctx)

	require.Equal(t, "success", recorder.Body.String())
	var saved model.TopUp
	require.NoError(t, db.Where("trade_no = ?", topUp.TradeNo).First(&saved).Error)
	require.Equal(t, common.TopUpStatusSuccess, saved.Status)
	require.Greater(t, saved.CompleteTime, int64(0))

	var user model.User
	require.NoError(t, db.Where("id = ?", 12).First(&user).Error)
	require.Equal(t, 25000000, user.Quota)
}

func TestAlipayNotifyRejectsAmountMismatch(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	privateKeyPEM, publicKeyPEM := generateControllerAlipayRSAKeyPair(t)
	seedAlipayControllerUser(t, db, 13, 100)
	seedOfficialAlipayProvider(t, db, privateKeyPEM, publicKeyPEM)

	topUp := &model.TopUp{
		UserId:          13,
		Amount:          50,
		Money:           365,
		TradeNo:         "USR13NO123456",
		PaymentMethod:   model.PaymentTypeAlipay,
		PaymentProvider: model.PaymentProviderAlipay,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	params := map[string]string{
		"app_id":       "2026000000000001",
		"buyer_id":     "2088000000000000",
		"charset":      "utf-8",
		"gmt_payment":  "2026-05-14 10:00:00",
		"notify_time":  "2026-05-14 10:00:01",
		"out_trade_no": topUp.TradeNo,
		"seller_id":    "2088000000000001",
		"subject":      "TUC50",
		"total_amount": "1.00",
		"trade_no":     "2026051400000000000000002",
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

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/alipay/notify", strings.NewReader(form.Encode()))
	ctx.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	AlipayNotify(ctx)

	require.Equal(t, "fail", recorder.Body.String())
	var saved model.TopUp
	require.NoError(t, db.Where("trade_no = ?", topUp.TradeNo).First(&saved).Error)
	require.Equal(t, common.TopUpStatusPending, saved.Status)
	require.Zero(t, saved.CompleteTime)

	var user model.User
	require.NoError(t, db.Where("id = ?", 13).First(&user).Error)
	require.Equal(t, 100, user.Quota)
}

func TestAlipayNotifyRejectsProviderOwnershipMismatch(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	privateKeyPEM, publicKeyPEM := generateControllerAlipayRSAKeyPair(t)
	seedAlipayControllerUser(t, db, 21, 0)
	seedOfficialAlipayProvider(t, db, privateKeyPEM, publicKeyPEM)

	var providerA model.PaymentProviderInstance
	require.NoError(t, db.Where("provider_key = ?", model.PaymentProviderAlipay).First(&providerA).Error)

	providerB := &model.PaymentProviderInstance{
		ProviderKey:    model.PaymentProviderAlipay,
		Name:           "other alipay merchant",
		Config:         fmt.Sprintf(`{"appId":"2026000000000999","privateKey":%q,"publicKey":%q}`, privateKeyPEM, publicKeyPEM),
		SupportedTypes: model.PaymentTypeAlipay,
		Enabled:        true,
	}
	require.NoError(t, db.Create(providerB).Error)

	topUp := &model.TopUp{
		UserId:          21,
		Amount:          50,
		Money:           365,
		TradeNo:         "USR21NO_OWNED_BY_A",
		PaymentMethod:   model.PaymentTypeAlipay,
		PaymentProvider: model.PaymentProviderAlipay,
		ProviderId:      providerA.Id,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	params := map[string]string{
		"app_id":       "2026000000000999",
		"buyer_id":     "2088000000000000",
		"charset":      "utf-8",
		"gmt_payment":  "2026-05-14 10:00:00",
		"notify_time":  "2026-05-14 10:00:01",
		"out_trade_no": topUp.TradeNo,
		"seller_id":    "2088000000000999",
		"subject":      "TUC50",
		"total_amount": "365.00",
		"trade_no":     "2026051400000000000000099",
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

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/alipay/notify", strings.NewReader(form.Encode()))
	ctx.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	AlipayNotify(ctx)

	require.Equal(t, "fail", recorder.Body.String())
	var saved model.TopUp
	require.NoError(t, db.Where("trade_no = ?", topUp.TradeNo).First(&saved).Error)
	require.Equal(t, common.TopUpStatusPending, saved.Status)
	require.Zero(t, saved.CompleteTime)
}

func TestAlipayNotifyRejectsSellerIdMismatch(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	privateKeyPEM, publicKeyPEM := generateControllerAlipayRSAKeyPair(t)
	seedAlipayControllerUser(t, db, 22, 0)

	provider := &model.PaymentProviderInstance{
		ProviderKey:    model.PaymentProviderAlipay,
		Name:           "official alipay with seller",
		Config:         fmt.Sprintf(`{"appId":"2026000000000001","privateKey":%q,"publicKey":%q,"sellerId":"2088000000000001"}`, privateKeyPEM, publicKeyPEM),
		SupportedTypes: model.PaymentTypeAlipay,
		Enabled:        true,
	}
	require.NoError(t, db.Create(provider).Error)

	topUp := &model.TopUp{
		UserId:          22,
		Amount:          50,
		Money:           365,
		TradeNo:         "USR22NO_SELLER_CHECK",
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
		"gmt_payment":  "2026-05-14 10:00:00",
		"notify_time":  "2026-05-14 10:00:01",
		"out_trade_no": topUp.TradeNo,
		"seller_id":    "2088000000000999",
		"subject":      "TUC50",
		"total_amount": "365.00",
		"trade_no":     "2026051400000000000000098",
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

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/alipay/notify", strings.NewReader(form.Encode()))
	ctx.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	AlipayNotify(ctx)

	require.Equal(t, "fail", recorder.Body.String())
	var saved model.TopUp
	require.NoError(t, db.Where("trade_no = ?", topUp.TradeNo).First(&saved).Error)
	require.Equal(t, common.TopUpStatusPending, saved.Status)
	require.Zero(t, saved.CompleteTime)
}

func TestTopupReturnURLUsesConsoleTopupPath(t *testing.T) {
	setupAlipayControllerTestDB(t)
	configureEpayCallbackTestState(t)

	require.Equal(t, "https://merchant.example.com/console/topup", topupReturnURL().String())
}

func TestEpayNotifyCompletesPendingTopUp(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	seedAlipayControllerUser(t, db, 15, 0)
	seedEasyPayProvider(t, db)
	configureEpayCallbackTestState(t)

	topUp := &model.TopUp{
		UserId:          15,
		Amount:          50,
		Money:           365,
		TradeNo:         "USR15NO123456",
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
	require.Greater(t, saved.CompleteTime, int64(0))

	var user model.User
	require.NoError(t, db.Where("id = ?", 15).First(&user).Error)
	require.Equal(t, 25000000, user.Quota)
}

func TestEpayNotifyRejectsAmountMismatch(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	seedAlipayControllerUser(t, db, 16, 200)
	seedEasyPayProvider(t, db)
	configureEpayCallbackTestState(t)

	topUp := &model.TopUp{
		UserId:          16,
		Amount:          50,
		Money:           365,
		TradeNo:         "USR16NO123456",
		PaymentMethod:   model.PaymentTypeAlipay,
		PaymentProvider: model.PaymentProviderEpay,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = newEpayNotifyRequest(t, topUp.TradeNo, "1.00")

	EpayNotify(ctx)

	require.Equal(t, "fail", recorder.Body.String())
	var saved model.TopUp
	require.NoError(t, db.Where("trade_no = ?", topUp.TradeNo).First(&saved).Error)
	require.Equal(t, common.TopUpStatusPending, saved.Status)
	require.Zero(t, saved.CompleteTime)

	var user model.User
	require.NoError(t, db.Where("id = ?", 16).First(&user).Error)
	require.Equal(t, 200, user.Quota)
}

func setupAlipayControllerTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	gin.SetMode(gin.TestMode)
	common.UsingSQLite = true
	common.UsingMySQL = false
	common.UsingPostgreSQL = false
	common.RedisEnabled = false
	common.OptionMap = map[string]string{}
	common.UpdateTopupGroupRatioByJSONString(`{"default":1}`)

	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", strings.ReplaceAll(t.Name(), "/", "_"))), &gorm.Config{})
	require.NoError(t, err)
	model.DB = db
	model.LOG_DB = db
	require.NoError(t, db.AutoMigrate(&model.User{}, &model.TopUp{}, &model.PaymentProviderInstance{}, &model.Option{}, &model.Log{}))
	return db
}

func seedAlipayControllerUser(t *testing.T, db *gorm.DB, id int, quota int) {
	t.Helper()
	user := &model.User{
		Id:       id,
		Username: fmt.Sprintf("user_%d", id),
		Password: "password123",
		Status:   common.UserStatusEnabled,
		Group:    "default",
		Quota:    quota,
	}
	require.NoError(t, db.Create(user).Error)
}

func seedOfficialAlipayProvider(t *testing.T, db *gorm.DB, privateKeyPEM, publicKeyPEM string) {
	t.Helper()
	provider := &model.PaymentProviderInstance{
		ProviderKey:    model.PaymentProviderAlipay,
		Name:           "official alipay",
		Config:         fmt.Sprintf(`{"appId":"2026000000000001","privateKey":%q,"publicKey":%q}`, privateKeyPEM, publicKeyPEM),
		SupportedTypes: model.PaymentTypeAlipay,
		Enabled:        true,
	}
	require.NoError(t, db.Create(provider).Error)
}

func configureOfficialAlipayTestState(t *testing.T) {
	t.Helper()
	system_setting.ServerAddress = "https://merchant.example.com"
	operation_setting.CustomCallbackAddress = "https://merchant.example.com"
	operation_setting.Price = 7.3
	operation_setting.MinTopUp = 1
	operation_setting.PayMethods = []map[string]string{
		{"name": "支付宝", "type": model.PaymentTypeAlipay},
	}
	common.OptionMap[model.PaymentVisibleMethodAlipaySourceKey] = model.VisibleMethodSourceOfficialAlipay
	common.OptionMap[model.PaymentVisibleMethodAlipayEnabledKey] = "true"
}

func configureEpayCallbackTestState(t *testing.T) {
	t.Helper()
	system_setting.ServerAddress = "https://merchant.example.com"
	operation_setting.CustomCallbackAddress = "https://merchant.example.com"
	operation_setting.Price = 7.3
	operation_setting.MinTopUp = 1
	operation_setting.PayMethods = []map[string]string{
		{"name": "支付宝", "type": model.PaymentTypeAlipay},
	}
	common.OptionMap[model.PaymentVisibleMethodAlipaySourceKey] = model.VisibleMethodSourceEasyPayAlipay
	common.OptionMap[model.PaymentVisibleMethodAlipayEnabledKey] = "true"
}

func newEpayNotifyRequest(t *testing.T, tradeNo string, money string) *http.Request {
	t.Helper()
	params := epay.GenerateParams(map[string]string{
		"pid":          "1001",
		"type":         model.PaymentTypeAlipay,
		"trade_no":     "2026051400000000000000003",
		"out_trade_no": tradeNo,
		"name":         "TUC50",
		"money":        money,
		"trade_status": epay.StatusTradeSuccess,
	}, "secret")
	form := url.Values{}
	for key, value := range params {
		form.Set(key, value)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/user/epay/notify", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return req
}

func generateControllerAlipayRSAKeyPair(t *testing.T) (string, string) {
	t.Helper()
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	privateDER, err := x509.MarshalPKCS8PrivateKey(privateKey)
	require.NoError(t, err)
	publicDER, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	require.NoError(t, err)
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privateDER})),
		string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicDER}))
}

func signControllerAlipayParams(privateKeyPEM string, params map[string]string) (string, error) {
	block, _ := pem.Decode([]byte(privateKeyPEM))
	privateAny, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256([]byte(strings.Join(formAlipayPairs(params), "&")))
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateAny.(*rsa.PrivateKey), crypto.SHA256, hash[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(signature), nil
}

func sortedAlipayKeys(params map[string]string) []string {
	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func formAlipayPairs(params map[string]string) []string {
	keys := sortedAlipayKeys(params)
	pairs := make([]string, 0, len(keys))
	for _, key := range keys {
		pairs = append(pairs, key+"="+params[key])
	}
	return pairs
}
