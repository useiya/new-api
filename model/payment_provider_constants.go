package model

import "errors"

const (
	PaymentProviderAlipay = "alipay"
	PaymentProviderWxpay  = "wxpay"
)

const (
	PaymentTypeAlipay = "alipay"
	PaymentTypeWxpay  = "wxpay"
)

const (
	PaymentVisibleMethodAlipaySourceKey  = "payment_visible_method_alipay_source"
	PaymentVisibleMethodWxpaySourceKey   = "payment_visible_method_wxpay_source"
	PaymentVisibleMethodAlipayEnabledKey = "payment_visible_method_alipay_enabled"
	PaymentVisibleMethodWxpayEnabledKey  = "payment_visible_method_wxpay_enabled"
)

const (
	VisibleMethodSourceEasyPayAlipay  = "easypay_alipay"
	VisibleMethodSourceEasyPayWxpay   = "easypay_wxpay"
	VisibleMethodSourceOfficialAlipay = "official_alipay"
	VisibleMethodSourceOfficialWxpay  = "official_wxpay"
)

var ErrPaymentProviderNotFound = errors.New("payment provider not found")
