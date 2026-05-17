package common

import (
	"github.com/shopspring/decimal"
)

func GetTrustQuota() int {
	return int(10 * QuotaPerUnit)
}

// QuotaDisplayTypeTokens mirrors operation_setting.QuotaDisplayTypeTokens.
// Defined locally to avoid a circular import (operation_setting depends on
// common, so common cannot depend on operation_setting).
const QuotaDisplayTypeTokens = "TOKENS"

// quotaDisplayTypeGetter is wired by operation_setting.init so common can
// query the current display mode without importing operation_setting.
var quotaDisplayTypeGetter func() string

// RegisterQuotaDisplayTypeGetter wires the display-mode lookup. Called once
// from operation_setting init().
func RegisterQuotaDisplayTypeGetter(fn func() string) {
	quotaDisplayTypeGetter = fn
}

func currentQuotaDisplayType() string {
	if quotaDisplayTypeGetter == nil {
		return ""
	}
	return quotaDisplayTypeGetter()
}

// ScaleQuotaForDisplayMode converts an admin-entered quota value into the
// canonical raw quota unit stored in user.Quota / user.AffQuota / topup.Amount.
//
// Background: the codebase has two display units — raw quota (USD/CNY/Custom
// modes treat the admin input as raw quota directly) and tokens (TOKENS mode
// treats the admin input as a token-equivalent dollar amount). This helper
// centralises the conversion to keep the unit semantics consistent across
// new-user grants, invite rewards, checkin rewards, quota-warning thresholds,
// and minimum top-up checks.
//
// Returns 0 for any value <= 0 to keep callers from accidentally awarding
// negative quota.
func ScaleQuotaForDisplayMode(configured int) int {
	if configured <= 0 {
		return 0
	}
	if currentQuotaDisplayType() != QuotaDisplayTypeTokens {
		return configured
	}
	scaled := decimal.NewFromInt(int64(configured)).Mul(decimal.NewFromFloat(QuotaPerUnit))
	return int(scaled.IntPart())
}
