package model

import (
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/stretchr/testify/require"
)

func resetCheckinStateForTest(t *testing.T) {
	t.Helper()
	originalDisplay := operation_setting.GetGeneralSetting().QuotaDisplayType
	originalSetting := *operation_setting.GetCheckinSetting()
	t.Cleanup(func() {
		operation_setting.GetGeneralSetting().QuotaDisplayType = originalDisplay
		*operation_setting.GetCheckinSetting() = originalSetting
	})
}

func TestCheckinAwardsScaledQuotaInTokensMode(t *testing.T) {
	truncateTables(t)
	resetCheckinStateForTest(t)
	operation_setting.GetGeneralSetting().QuotaDisplayType = operation_setting.QuotaDisplayTypeTokens
	setting := operation_setting.GetCheckinSetting()
	setting.Enabled = true
	setting.MinQuota = 50
	setting.MaxQuota = 50

	user := &User{Id: 8001, Username: "checkin_tokens", Password: "x", Status: common.UserStatusEnabled, Group: "default", Quota: 0}
	require.NoError(t, DB.Create(user).Error)

	checkin, err := UserCheckin(user.Id)
	require.NoError(t, err)
	require.NotNil(t, checkin)

	expected := 50 * int(common.QuotaPerUnit)
	require.Equal(t, expected, checkin.QuotaAwarded, "TOKENS mode: 50 token award scaled to %d raw quota", expected)

	var reloaded User
	require.NoError(t, DB.Where("id = ?", user.Id).First(&reloaded).Error)
	require.Equal(t, expected, reloaded.Quota, "user quota credited with scaled value")
}

func TestCheckinAwardsRawQuotaInUSDMode(t *testing.T) {
	truncateTables(t)
	resetCheckinStateForTest(t)
	operation_setting.GetGeneralSetting().QuotaDisplayType = operation_setting.QuotaDisplayTypeUSD
	setting := operation_setting.GetCheckinSetting()
	setting.Enabled = true
	setting.MinQuota = 1000
	setting.MaxQuota = 1000

	user := &User{Id: 8002, Username: "checkin_usd", Password: "x", Status: common.UserStatusEnabled, Group: "default", Quota: 0}
	require.NoError(t, DB.Create(user).Error)

	checkin, err := UserCheckin(user.Id)
	require.NoError(t, err)
	require.Equal(t, 1000, checkin.QuotaAwarded, "USD mode: raw value applied as-is")

	var reloaded User
	require.NoError(t, DB.Where("id = ?", user.Id).First(&reloaded).Error)
	require.Equal(t, 1000, reloaded.Quota)
}

func TestCheckinRandomBetweenMinAndMaxStillScaled(t *testing.T) {
	truncateTables(t)
	resetCheckinStateForTest(t)
	operation_setting.GetGeneralSetting().QuotaDisplayType = operation_setting.QuotaDisplayTypeTokens
	setting := operation_setting.GetCheckinSetting()
	setting.Enabled = true
	setting.MinQuota = 10
	setting.MaxQuota = 20

	user := &User{Id: 8003, Username: "checkin_range", Password: "x", Status: common.UserStatusEnabled, Group: "default", Quota: 0}
	require.NoError(t, DB.Create(user).Error)

	checkin, err := UserCheckin(user.Id)
	require.NoError(t, err)
	minScaled := 10 * int(common.QuotaPerUnit)
	maxScaled := 20 * int(common.QuotaPerUnit)
	require.GreaterOrEqual(t, checkin.QuotaAwarded, minScaled)
	require.LessOrEqual(t, checkin.QuotaAwarded, maxScaled)
}

func TestCheckinDisabledRefuses(t *testing.T) {
	truncateTables(t)
	resetCheckinStateForTest(t)
	setting := operation_setting.GetCheckinSetting()
	setting.Enabled = false

	user := &User{Id: 8004, Username: "checkin_off", Password: "x", Status: common.UserStatusEnabled, Group: "default", Quota: 0}
	require.NoError(t, DB.Create(user).Error)

	_, err := UserCheckin(user.Id)
	require.Error(t, err)
	require.Contains(t, err.Error(), "未启用")
}

var _ = time.Now