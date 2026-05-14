package controller

import (
	"strconv"

	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"
)

func buildTopupPayMethods() []map[string]string {
	payMethods := filterConfiguredTopupPayMethods(operation_setting.PayMethods)
	payMethods = appendStripePayMethod(payMethods)
	payMethods = appendWaffoPayMethod(payMethods)
	return appendWaffoPancakePayMethod(payMethods)
}

func filterConfiguredTopupPayMethods(methods []map[string]string) []map[string]string {
	payMethods := make([]map[string]string, 0, len(methods))
	for _, method := range methods {
		if !isTopupPayMethodVisible(method["type"]) {
			continue
		}
		payMethods = append(payMethods, clonePayMethod(method))
	}
	return payMethods
}

func hasVisibleConfiguredTopupPayMethod(methods []map[string]string) bool {
	for _, method := range methods {
		if isTopupPayMethodVisible(method["type"]) {
			return true
		}
	}
	return false
}

func isTopupPayMethodVisible(methodType string) bool {
	if model.NormalizeVisiblePaymentMethod(methodType) == "" {
		return true
	}
	if model.DB == nil {
		return false
	}
	return model.HasEnabledVisiblePaymentProviderForMethod(methodType)
}

func isRequestableTopupPayMethod(methodType string) bool {
	return operation_setting.ContainsPayMethod(methodType) &&
		isTopupPayMethodVisible(methodType)
}

func clonePayMethod(method map[string]string) map[string]string {
	cloned := make(map[string]string, len(method))
	for key, value := range method {
		cloned[key] = value
	}
	return cloned
}

func appendStripePayMethod(payMethods []map[string]string) []map[string]string {
	if !isStripeTopUpEnabled() || hasPayMethod(payMethods, "stripe") {
		return payMethods
	}
	return append(payMethods, map[string]string{
		"name":      "Stripe",
		"type":      "stripe",
		"color":     "rgba(var(--semi-purple-5), 1)",
		"min_topup": strconv.Itoa(setting.StripeMinTopUp),
	})
}

func appendWaffoPayMethod(payMethods []map[string]string) []map[string]string {
	if !isWaffoTopUpEnabled() || hasPayMethod(payMethods, model.PaymentMethodWaffo) {
		return payMethods
	}
	return append(payMethods, map[string]string{
		"name":      "Waffo (Global Payment)",
		"type":      model.PaymentMethodWaffo,
		"color":     "rgba(var(--semi-blue-5), 1)",
		"min_topup": strconv.Itoa(setting.WaffoMinTopUp),
	})
}

func appendWaffoPancakePayMethod(payMethods []map[string]string) []map[string]string {
	if !isWaffoPancakeTopUpEnabled() || hasPayMethod(payMethods, model.PaymentMethodWaffoPancake) {
		return payMethods
	}
	return append(payMethods, map[string]string{
		"name":      "Waffo Pancake",
		"type":      model.PaymentMethodWaffoPancake,
		"color":     "rgba(var(--semi-orange-5), 1)",
		"min_topup": strconv.Itoa(setting.WaffoPancakeMinTopUp),
	})
}

func hasPayMethod(payMethods []map[string]string, methodType string) bool {
	for _, method := range payMethods {
		if method["type"] == methodType {
			return true
		}
	}
	return false
}
