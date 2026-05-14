package controller

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestGetTopUpInfoFiltersDisabledVisiblePaymentMethods(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	seedEasyPayProvider(t, db)
	configureVisibleMethodFilterTestState(t)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/api/user/topup", nil)

	GetTopUpInfo(ctx)

	require.Equal(t, http.StatusOK, recorder.Code)
	methodTypes := decodeTopupMethodTypes(t, recorder)
	require.Contains(t, methodTypes, model.PaymentTypeAlipay)
	require.Contains(t, methodTypes, "custom1")
	require.NotContains(t, methodTypes, model.PaymentTypeWxpay)
}

func TestRequestAmountSupportsDecimalTopup(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	seedAlipayControllerUser(t, db, 21, 0)
	configureDecimalTopupTestState(t, 0.1, 1)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Set("id", 21)
	ctx.Request = httptest.NewRequest(
		http.MethodPost,
		"/api/user/amount",
		bytes.NewBufferString(`{"amount":0.1}`),
	)
	ctx.Request.Header.Set("Content-Type", "application/json")

	RequestAmount(ctx)

	require.Equal(t, http.StatusOK, recorder.Code)
	var response struct {
		Message string `json:"message"`
		Data    string `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	require.Equal(t, "success", response.Message)
	require.Equal(t, "0.10", response.Data)
}

func TestRequestAmountAllowsConfiguredCentMinimum(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	seedAlipayControllerUser(t, db, 22, 0)
	configureDecimalTopupTestState(t, 0.01, 1)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Set("id", 22)
	ctx.Request = httptest.NewRequest(
		http.MethodPost,
		"/api/user/amount",
		bytes.NewBufferString(`{"amount":0.01}`),
	)
	ctx.Request.Header.Set("Content-Type", "application/json")

	RequestAmount(ctx)

	require.Equal(t, http.StatusOK, recorder.Code)
	var response struct {
		Message string `json:"message"`
		Data    string `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	require.Equal(t, "success", response.Message)
	require.Equal(t, "0.01", response.Data)
}

func TestRequestAmountRejectsZeroTopup(t *testing.T) {
	db := setupAlipayControllerTestDB(t)
	seedAlipayControllerUser(t, db, 23, 0)
	configureDecimalTopupTestState(t, 0, 1)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Set("id", 23)
	ctx.Request = httptest.NewRequest(
		http.MethodPost,
		"/api/user/amount",
		bytes.NewBufferString(`{"amount":0}`),
	)
	ctx.Request.Header.Set("Content-Type", "application/json")

	RequestAmount(ctx)

	require.Equal(t, http.StatusOK, recorder.Code)
	var response struct {
		Message string `json:"message"`
		Data    string `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	require.Equal(t, "error", response.Message)
	require.Equal(t, invalidTopupAmountError(), response.Data)
}

func seedEasyPayProvider(t *testing.T, db *gorm.DB) {
	t.Helper()
	provider := &model.PaymentProviderInstance{
		ProviderKey:    model.PaymentProviderEpay,
		Name:           "epay",
		Config:         `{"pid":"1001","pkey":"secret","apiBase":"https://pay.example.com"}`,
		SupportedTypes: "alipay,wxpay",
		Enabled:        true,
	}
	require.NoError(t, db.Create(provider).Error)
}

func configureDecimalTopupTestState(t *testing.T, minTopup float64, price float64) {
	t.Helper()
	originalMinTopUp := operation_setting.MinTopUp
	originalPrice := operation_setting.Price
	t.Cleanup(func() {
		operation_setting.MinTopUp = originalMinTopUp
		operation_setting.Price = originalPrice
	})
	operation_setting.MinTopUp = minTopup
	operation_setting.Price = price
}

func configureVisibleMethodFilterTestState(t *testing.T) {
	t.Helper()
	originalPayMethods := operation_setting.PayMethods
	t.Cleanup(func() {
		operation_setting.PayMethods = originalPayMethods
	})
	operation_setting.PayMethods = []map[string]string{
		{"name": "支付宝", "type": model.PaymentTypeAlipay},
		{"name": "微信", "type": model.PaymentTypeWxpay},
		{"name": "自定义1", "type": "custom1"},
	}
	common.OptionMap[model.PaymentVisibleMethodAlipaySourceKey] = model.VisibleMethodSourceEasyPayAlipay
	common.OptionMap[model.PaymentVisibleMethodAlipayEnabledKey] = "true"
	common.OptionMap[model.PaymentVisibleMethodWxpaySourceKey] = model.VisibleMethodSourceEasyPayWxpay
	common.OptionMap[model.PaymentVisibleMethodWxpayEnabledKey] = "false"
}

func decodeTopupMethodTypes(t *testing.T, recorder *httptest.ResponseRecorder) map[string]struct{} {
	t.Helper()
	var response struct {
		Success bool `json:"success"`
		Data    struct {
			PayMethods []map[string]any `json:"pay_methods"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	require.True(t, response.Success)

	types := make(map[string]struct{}, len(response.Data.PayMethods))
	for _, method := range response.Data.PayMethods {
		methodType, ok := method["type"].(string)
		require.True(t, ok)
		types[methodType] = struct{}{}
	}
	return types
}
