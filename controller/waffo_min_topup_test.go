package controller

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/stretchr/testify/require"
)

func TestGetWaffoMinTopupAppliesDisplayModeScaling(t *testing.T) {
	originalDisplay := operation_setting.GetGeneralSetting().QuotaDisplayType
	originalMin := setting.WaffoMinTopUp
	t.Cleanup(func() {
		operation_setting.GetGeneralSetting().QuotaDisplayType = originalDisplay
		setting.WaffoMinTopUp = originalMin
	})

	setting.WaffoMinTopUp = 10

	operation_setting.GetGeneralSetting().QuotaDisplayType = operation_setting.QuotaDisplayTypeUSD
	require.Equal(t, 10, getWaffoMinTopup(), "USD mode: raw value")

	operation_setting.GetGeneralSetting().QuotaDisplayType = operation_setting.QuotaDisplayTypeTokens
	require.Equal(t, 10*int(common.QuotaPerUnit), getWaffoMinTopup(), "TOKENS mode: scaled by QuotaPerUnit")
}

func TestGetWaffoPancakeMinTopupAppliesDisplayModeScaling(t *testing.T) {
	originalDisplay := operation_setting.GetGeneralSetting().QuotaDisplayType
	originalMin := setting.WaffoPancakeMinTopUp
	t.Cleanup(func() {
		operation_setting.GetGeneralSetting().QuotaDisplayType = originalDisplay
		setting.WaffoPancakeMinTopUp = originalMin
	})

	setting.WaffoPancakeMinTopUp = 5

	operation_setting.GetGeneralSetting().QuotaDisplayType = operation_setting.QuotaDisplayTypeCNY
	require.Equal(t, 5, getWaffoPancakeMinTopup(), "CNY mode: raw value")

	operation_setting.GetGeneralSetting().QuotaDisplayType = operation_setting.QuotaDisplayTypeTokens
	require.Equal(t, 5*int(common.QuotaPerUnit), getWaffoPancakeMinTopup(), "TOKENS mode: scaled by QuotaPerUnit")
}

func TestGetWaffoMinTopupReturnsZeroForUnset(t *testing.T) {
	originalDisplay := operation_setting.GetGeneralSetting().QuotaDisplayType
	originalMin := setting.WaffoMinTopUp
	t.Cleanup(func() {
		operation_setting.GetGeneralSetting().QuotaDisplayType = originalDisplay
		setting.WaffoMinTopUp = originalMin
	})

	setting.WaffoMinTopUp = 0
	operation_setting.GetGeneralSetting().QuotaDisplayType = operation_setting.QuotaDisplayTypeTokens
	require.Zero(t, getWaffoMinTopup())
}
