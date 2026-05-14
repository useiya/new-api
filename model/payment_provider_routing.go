package model

import (
	"strings"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

func ResolveVisiblePaymentProvider(method string) (*PaymentProviderInstance, error) {
	method = NormalizeVisiblePaymentMethod(method)
	if method == "" {
		return nil, ErrPaymentProviderNotFound
	}
	source := visibleMethodSource(method)
	providerKey := ProviderKeyForVisibleMethodSource(source)
	provider, err := FirstEnabledPaymentProviderByKey(providerKey)
	if err != nil {
		return nil, err
	}
	if !providerSupportsVisibleMethod(provider, method) {
		return nil, ErrPaymentProviderNotFound
	}
	return provider, nil
}

func HasEnabledVisiblePaymentProvider() bool {
	return hasEnabledVisiblePaymentProvider(PaymentTypeAlipay) ||
		hasEnabledVisiblePaymentProvider(PaymentTypeWxpay)
}

func HasEnabledVisiblePaymentProviderForMethod(method string) bool {
	return hasEnabledVisiblePaymentProvider(method)
}

func FirstEnabledPaymentProviderByKey(providerKey string) (*PaymentProviderInstance, error) {
	providerKey = strings.TrimSpace(providerKey)
	if providerKey == "" {
		return nil, ErrPaymentProviderNotFound
	}
	var provider PaymentProviderInstance
	err := DB.Where("provider_key = ? AND enabled = ?", providerKey, true).
		Order("sort_order asc, id asc").First(&provider).Error
	if err == nil {
		return &provider, nil
	}
	if err == gorm.ErrRecordNotFound {
		return nil, ErrPaymentProviderNotFound
	}
	return nil, err
}

func NormalizeVisiblePaymentMethod(method string) string {
	switch strings.ToLower(strings.TrimSpace(method)) {
	case PaymentTypeAlipay:
		return PaymentTypeAlipay
	case PaymentTypeWxpay:
		return PaymentTypeWxpay
	default:
		return ""
	}
}

func ProviderKeyForVisibleMethodSource(source string) string {
	switch source {
	case VisibleMethodSourceOfficialAlipay:
		return PaymentProviderAlipay
	case VisibleMethodSourceOfficialWxpay:
		return PaymentProviderWxpay
	default:
		return PaymentProviderEpay
	}
}

func NormalizeVisibleMethodSource(method, source string) string {
	method = NormalizeVisiblePaymentMethod(method)
	source = strings.ToLower(strings.TrimSpace(source))
	if isVisibleMethodSourceAllowed(method, source) {
		return source
	}
	if method == PaymentTypeWxpay {
		return VisibleMethodSourceEasyPayWxpay
	}
	return VisibleMethodSourceEasyPayAlipay
}

func visibleMethodSource(method string) string {
	key := PaymentVisibleMethodAlipaySourceKey
	if method == PaymentTypeWxpay {
		key = PaymentVisibleMethodWxpaySourceKey
	}
	return NormalizeVisibleMethodSource(method, common.OptionMap[key])
}

func providerSupportsVisibleMethod(provider *PaymentProviderInstance, method string) bool {
	if provider == nil {
		return false
	}
	for _, item := range strings.Split(provider.SupportedTypes, ",") {
		if strings.TrimSpace(item) == method {
			return true
		}
	}
	return false
}

func hasEnabledVisiblePaymentProvider(method string) bool {
	if !isVisibleMethodEnabled(method) {
		return false
	}
	_, err := ResolveVisiblePaymentProvider(method)
	return err == nil
}

func isVisibleMethodEnabled(method string) bool {
	key := PaymentVisibleMethodAlipayEnabledKey
	if method == PaymentTypeWxpay {
		key = PaymentVisibleMethodWxpayEnabledKey
	}
	return common.OptionMap[key] == "true"
}

func isVisibleMethodSourceAllowed(method, source string) bool {
	switch method {
	case PaymentTypeAlipay:
		return source == VisibleMethodSourceEasyPayAlipay ||
			source == VisibleMethodSourceOfficialAlipay
	case PaymentTypeWxpay:
		return source == VisibleMethodSourceEasyPayWxpay ||
			source == VisibleMethodSourceOfficialWxpay
	default:
		return false
	}
}
