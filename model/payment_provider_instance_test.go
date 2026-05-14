package model

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/stretchr/testify/require"
)

func TestEnsureLegacyEpayProviderInstanceMigratesOptions(t *testing.T) {
	truncateTables(t)
	common.OptionMap = map[string]string{
		PaymentVisibleMethodAlipaySourceKey:  "",
		PaymentVisibleMethodWxpaySourceKey:   "",
		PaymentVisibleMethodAlipayEnabledKey: "false",
		PaymentVisibleMethodWxpayEnabledKey:  "false",
	}
	operation_setting.PayAddress = "https://pay.example.com"
	operation_setting.EpayId = "1001"
	operation_setting.EpayKey = "secret"
	operation_setting.PayMethods = []map[string]string{
		{"name": "支付宝", "type": PaymentTypeAlipay, "color": "blue"},
		{"name": "微信", "type": PaymentTypeWxpay, "color": "green"},
	}

	require.NoError(t, EnsureLegacyEpayProviderInstance())

	instances, err := ListPaymentProviderInstances()
	require.NoError(t, err)
	require.Len(t, instances, 1)
	require.Equal(t, PaymentProviderEpay, instances[0].ProviderKey)
	require.Equal(t, "alipay,wxpay", instances[0].SupportedTypes)

	cfg, err := instances[0].ConfigMap()
	require.NoError(t, err)
	require.Equal(t, "1001", cfg["pid"])
	require.Equal(t, "secret", cfg["pkey"])
	require.Equal(t, "https://pay.example.com", cfg["apiBase"])

	require.Equal(t, VisibleMethodSourceEasyPayAlipay, common.OptionMap[PaymentVisibleMethodAlipaySourceKey])
	require.Equal(t, VisibleMethodSourceEasyPayWxpay, common.OptionMap[PaymentVisibleMethodWxpaySourceKey])
	require.Equal(t, "true", common.OptionMap[PaymentVisibleMethodAlipayEnabledKey])
	require.Equal(t, "true", common.OptionMap[PaymentVisibleMethodWxpayEnabledKey])
}

func TestResolveVisiblePaymentProviderUsesConfiguredSource(t *testing.T) {
	truncateTables(t)
	common.OptionMap = map[string]string{
		PaymentVisibleMethodAlipaySourceKey: VisibleMethodSourceOfficialAlipay,
		PaymentVisibleMethodWxpaySourceKey:  VisibleMethodSourceEasyPayWxpay,
	}

	require.NoError(t, CreatePaymentProviderInstance(&PaymentProviderInstance{
		ProviderKey:    PaymentProviderAlipay,
		Name:           "official alipay",
		Config:         `{"appId":"appid","privateKey":"private","publicKey":"public"}`,
		SupportedTypes: PaymentTypeAlipay,
		Enabled:        true,
	}))
	require.NoError(t, CreatePaymentProviderInstance(&PaymentProviderInstance{
		ProviderKey:    PaymentProviderEpay,
		Name:           "epay",
		Config:         `{"pid":"1001","pkey":"secret","apiBase":"https://pay.example.com"}`,
		SupportedTypes: "alipay,wxpay",
		Enabled:        true,
	}))

	alipay, err := ResolveVisiblePaymentProvider(PaymentTypeAlipay)
	require.NoError(t, err)
	require.Equal(t, PaymentProviderAlipay, alipay.ProviderKey)

	wxpay, err := ResolveVisiblePaymentProvider(PaymentTypeWxpay)
	require.NoError(t, err)
	require.Equal(t, PaymentProviderEpay, wxpay.ProviderKey)
}

func TestUpdateOptionMapSupportsDecimalMinTopUp(t *testing.T) {
	originalMinTopUp := operation_setting.MinTopUp
	t.Cleanup(func() {
		operation_setting.MinTopUp = originalMinTopUp
	})

	require.NoError(t, updateOptionMap("MinTopUp", "0.1"))

	require.Equal(t, 0.1, operation_setting.MinTopUp)
}
