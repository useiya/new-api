package model

import (
	"encoding/json"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"gorm.io/gorm"
)

func EnsureLegacyEpayProviderInstance() error {
	if strings.TrimSpace(operation_setting.EpayId) == "" ||
		strings.TrimSpace(operation_setting.EpayKey) == "" ||
		strings.TrimSpace(operation_setting.PayAddress) == "" {
		return nil
	}
	if _, err := FirstEnabledPaymentProviderByKey(PaymentProviderEpay); err == nil {
		return ensureLegacyVisibleMethodOptions()
	}
	config, err := json.Marshal(legacyEpayConfig())
	if err != nil {
		return err
	}
	provider := &PaymentProviderInstance{
		ProviderKey:    PaymentProviderEpay,
		Name:           "EasyPay",
		Config:         string(config),
		SupportedTypes: strings.Join(legacySupportedPaymentTypes(), ","),
		Enabled:        true,
		PaymentMode:    "qrcode",
	}
	if err := CreatePaymentProviderInstance(provider); err != nil {
		return err
	}
	return ensureLegacyVisibleMethodOptions()
}

func legacyEpayConfig() map[string]string {
	return map[string]string{
		"pid":     operation_setting.EpayId,
		"pkey":    operation_setting.EpayKey,
		"apiBase": strings.TrimRight(operation_setting.PayAddress, "/"),
	}
}

func ensureLegacyVisibleMethodOptions() error {
	if legacyPayMethodsContain(PaymentTypeAlipay) {
		if err := ensureVisibleMethodOption(PaymentVisibleMethodAlipaySourceKey, VisibleMethodSourceEasyPayAlipay); err != nil {
			return err
		}
		if err := ensureVisibleMethodOption(PaymentVisibleMethodAlipayEnabledKey, "true"); err != nil {
			return err
		}
	}
	if legacyPayMethodsContain(PaymentTypeWxpay) {
		if err := ensureVisibleMethodOption(PaymentVisibleMethodWxpaySourceKey, VisibleMethodSourceEasyPayWxpay); err != nil {
			return err
		}
		return ensureVisibleMethodOption(PaymentVisibleMethodWxpayEnabledKey, "true")
	}
	return nil
}

func ensureVisibleMethodOption(key, value string) error {
	if DB == nil {
		if strings.TrimSpace(common.OptionMap[key]) != "" {
			return nil
		}
		common.OptionMap[key] = value
		return nil
	}
	var option Option
	err := DB.Where(&Option{Key: key}).First(&option).Error
	if err == nil && strings.TrimSpace(option.Value) != "" {
		return nil
	}
	if err != nil && err != gorm.ErrRecordNotFound {
		return err
	}
	return UpdateOption(key, value)
}

func legacySupportedPaymentTypes() []string {
	types := make([]string, 0, 2)
	if legacyPayMethodsContain(PaymentTypeAlipay) {
		types = append(types, PaymentTypeAlipay)
	}
	if legacyPayMethodsContain(PaymentTypeWxpay) {
		types = append(types, PaymentTypeWxpay)
	}
	return types
}

func legacyPayMethodsContain(paymentType string) bool {
	for _, method := range operation_setting.PayMethods {
		if strings.TrimSpace(method["type"]) == paymentType {
			return true
		}
	}
	return false
}
