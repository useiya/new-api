package model

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/stretchr/testify/require"
)

func resetQuotaConfigForTest(t *testing.T) {
	t.Helper()
	originalNew := common.QuotaForNewUser
	originalInviter := common.QuotaForInviter
	originalInvitee := common.QuotaForInvitee
	originalDisplayMode := operation_setting.GetGeneralSetting().QuotaDisplayType
	t.Cleanup(func() {
		common.QuotaForNewUser = originalNew
		common.QuotaForInviter = originalInviter
		common.QuotaForInvitee = originalInvitee
		operation_setting.GetGeneralSetting().QuotaDisplayType = originalDisplayMode
	})
}

func setDisplayMode(t *testing.T, mode string) {
	t.Helper()
	operation_setting.GetGeneralSetting().QuotaDisplayType = mode
}

func TestUserInsertAppliesQuotaForNewUserInUSDMode(t *testing.T) {
	truncateTables(t)
	resetQuotaConfigForTest(t)
	setDisplayMode(t, operation_setting.QuotaDisplayTypeUSD)
	common.QuotaForNewUser = 25000000

	user := &User{
		Username: "new_user_usd_mode",
		Password: "secret-password",
		Role:     common.RoleCommonUser,
		Status:   common.UserStatusEnabled,
		Group:    "default",
	}
	require.NoError(t, user.Insert(0))

	var loaded User
	require.NoError(t, DB.Where("username = ?", "new_user_usd_mode").First(&loaded).Error)
	require.Equal(t, 25000000, loaded.Quota, "USD mode: configured value is raw quota and must be applied as-is")
}

func TestUserInsertAppliesQuotaForNewUserInTokensMode(t *testing.T) {
	truncateTables(t)
	resetQuotaConfigForTest(t)
	setDisplayMode(t, operation_setting.QuotaDisplayTypeTokens)
	common.QuotaForNewUser = 50

	user := &User{
		Username: "new_user_tokens_mode",
		Password: "secret-password",
		Role:     common.RoleCommonUser,
		Status:   common.UserStatusEnabled,
		Group:    "default",
	}
	require.NoError(t, user.Insert(0))

	var loaded User
	require.NoError(t, DB.Where("username = ?", "new_user_tokens_mode").First(&loaded).Error)
	expected := 50 * int(common.QuotaPerUnit)
	require.Equal(t, expected, loaded.Quota, "TOKENS mode: configured value 50 must be scaled by QuotaPerUnit")
}

func TestUserInsertAppliesQuotaForNewUserInCNYMode(t *testing.T) {
	truncateTables(t)
	resetQuotaConfigForTest(t)
	setDisplayMode(t, operation_setting.QuotaDisplayTypeCNY)
	common.QuotaForNewUser = 1000

	user := &User{
		Username: "new_user_cny_mode",
		Password: "secret-password",
		Role:     common.RoleCommonUser,
		Status:   common.UserStatusEnabled,
		Group:    "default",
	}
	require.NoError(t, user.Insert(0))

	var loaded User
	require.NoError(t, DB.Where("username = ?", "new_user_cny_mode").First(&loaded).Error)
	require.Equal(t, 1000, loaded.Quota, "CNY mode treats configured value as raw quota (same as USD mode)")
}

func TestUserInsertGrantsZeroWhenQuotaForNewUserUnset(t *testing.T) {
	truncateTables(t)
	resetQuotaConfigForTest(t)
	setDisplayMode(t, operation_setting.QuotaDisplayTypeTokens)
	common.QuotaForNewUser = 0

	user := &User{
		Username: "new_user_zero",
		Password: "secret-password",
		Role:     common.RoleCommonUser,
		Status:   common.UserStatusEnabled,
		Group:    "default",
	}
	require.NoError(t, user.Insert(0))

	var loaded User
	require.NoError(t, DB.Where("username = ?", "new_user_zero").First(&loaded).Error)
	require.Zero(t, loaded.Quota)
}

func TestUserInsertWithInviterGrantsInviteeQuotaInTokensMode(t *testing.T) {
	truncateTables(t)
	resetQuotaConfigForTest(t)
	setDisplayMode(t, operation_setting.QuotaDisplayTypeTokens)
	common.QuotaForNewUser = 50
	common.QuotaForInvitee = 100
	common.QuotaForInviter = 200

	inviter := &User{Username: "inviter_user", Password: "x", Role: common.RoleCommonUser, Status: common.UserStatusEnabled, Group: "default"}
	require.NoError(t, DB.Create(inviter).Error)

	invitee := &User{
		Username: "invitee_user",
		Password: "secret-password",
		Role:     common.RoleCommonUser,
		Status:   common.UserStatusEnabled,
		Group:    "default",
	}
	require.NoError(t, invitee.Insert(inviter.Id))

	var loadedInvitee User
	require.NoError(t, DB.Where("username = ?", "invitee_user").First(&loadedInvitee).Error)
	expectedNew := 50 * int(common.QuotaPerUnit)
	expectedInvitee := 100 * int(common.QuotaPerUnit)
	require.Equal(t, expectedNew+expectedInvitee, loadedInvitee.Quota, "invitee receives both new-user grant and invitee reward, both scaled")

	var loadedInviter User
	require.NoError(t, DB.Where("id = ?", inviter.Id).First(&loadedInviter).Error)
	expectedInviterAffQuota := 200 * int(common.QuotaPerUnit)
	require.Equal(t, expectedInviterAffQuota, loadedInviter.AffQuota, "inviter aff_quota must be scaled by QuotaPerUnit in TOKENS mode")
	require.Equal(t, expectedInviterAffQuota, loadedInviter.AffHistoryQuota, "inviter aff_history_quota tracks the same scaled total")
}

func TestUserInsertWithInviterGrantsRawValuesInUSDMode(t *testing.T) {
	truncateTables(t)
	resetQuotaConfigForTest(t)
	setDisplayMode(t, operation_setting.QuotaDisplayTypeUSD)
	common.QuotaForNewUser = 1000
	common.QuotaForInvitee = 2000
	common.QuotaForInviter = 3000

	inviter := &User{Username: "inviter_usd", Password: "x", Role: common.RoleCommonUser, Status: common.UserStatusEnabled, Group: "default"}
	require.NoError(t, DB.Create(inviter).Error)

	invitee := &User{
		Username: "invitee_usd",
		Password: "secret-password",
		Role:     common.RoleCommonUser,
		Status:   common.UserStatusEnabled,
		Group:    "default",
	}
	require.NoError(t, invitee.Insert(inviter.Id))

	var loadedInvitee User
	require.NoError(t, DB.Where("username = ?", "invitee_usd").First(&loadedInvitee).Error)
	require.Equal(t, 1000+2000, loadedInvitee.Quota, "USD mode: values applied as raw quota with no scaling")

	var loadedInviter User
	require.NoError(t, DB.Where("id = ?", inviter.Id).First(&loadedInviter).Error)
	require.Equal(t, 3000, loadedInviter.AffQuota, "USD mode: inviter aff_quota is raw value")
}

func TestEffectiveQuotaHelpersHandleZeroAndNegative(t *testing.T) {
	resetQuotaConfigForTest(t)

	setDisplayMode(t, operation_setting.QuotaDisplayTypeTokens)
	common.QuotaForNewUser = 0
	require.Zero(t, effectiveQuotaForNewUser())

	common.QuotaForInviter = -5
	require.Zero(t, effectiveQuotaForInviter(), "negative input must clamp to zero, not multiply")
}

func TestEffectiveQuotaHelpersTokensModeScaling(t *testing.T) {
	resetQuotaConfigForTest(t)
	setDisplayMode(t, operation_setting.QuotaDisplayTypeTokens)

	common.QuotaForNewUser = 1
	require.Equal(t, int(common.QuotaPerUnit), effectiveQuotaForNewUser(), "1 token → QuotaPerUnit quota")

	common.QuotaForInviter = 7
	require.Equal(t, 7*int(common.QuotaPerUnit), effectiveQuotaForInviter())
}

func TestEffectiveQuotaHelpersNonTokensModePassThrough(t *testing.T) {
	resetQuotaConfigForTest(t)

	for _, mode := range []string{
		operation_setting.QuotaDisplayTypeUSD,
		operation_setting.QuotaDisplayTypeCNY,
		operation_setting.QuotaDisplayTypeCustom,
	} {
		setDisplayMode(t, mode)
		common.QuotaForNewUser = 12345
		require.Equalf(t, 12345, effectiveQuotaForNewUser(), "mode=%s must pass configured value through unchanged", mode)
	}
}
