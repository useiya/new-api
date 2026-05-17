package common

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestScaleQuotaForDisplayModeWithoutGetterReturnsRaw(t *testing.T) {
	original := quotaDisplayTypeGetter
	t.Cleanup(func() { quotaDisplayTypeGetter = original })
	quotaDisplayTypeGetter = nil

	require.Equal(t, 50, ScaleQuotaForDisplayMode(50), "no getter installed must default to raw pass-through")
}

func TestScaleQuotaForDisplayModeInTokensModeMultiplies(t *testing.T) {
	original := quotaDisplayTypeGetter
	t.Cleanup(func() { quotaDisplayTypeGetter = original })
	quotaDisplayTypeGetter = func() string { return QuotaDisplayTypeTokens }

	require.Equal(t, 50*int(QuotaPerUnit), ScaleQuotaForDisplayMode(50))
	require.Equal(t, int(QuotaPerUnit), ScaleQuotaForDisplayMode(1))
}

func TestScaleQuotaForDisplayModeInUSDModePassthrough(t *testing.T) {
	original := quotaDisplayTypeGetter
	t.Cleanup(func() { quotaDisplayTypeGetter = original })
	quotaDisplayTypeGetter = func() string { return "USD" }

	require.Equal(t, 1000, ScaleQuotaForDisplayMode(1000))
}

func TestScaleQuotaForDisplayModeClampsNegativeAndZero(t *testing.T) {
	original := quotaDisplayTypeGetter
	t.Cleanup(func() { quotaDisplayTypeGetter = original })
	quotaDisplayTypeGetter = func() string { return QuotaDisplayTypeTokens }

	require.Zero(t, ScaleQuotaForDisplayMode(0))
	require.Zero(t, ScaleQuotaForDisplayMode(-50), "negative input must clamp to zero, not multiply")
}

func TestRegisterQuotaDisplayTypeGetterOverridesPriorRegistration(t *testing.T) {
	original := quotaDisplayTypeGetter
	t.Cleanup(func() { quotaDisplayTypeGetter = original })

	RegisterQuotaDisplayTypeGetter(func() string { return "USD" })
	require.Equal(t, 100, ScaleQuotaForDisplayMode(100))

	RegisterQuotaDisplayTypeGetter(func() string { return QuotaDisplayTypeTokens })
	require.Equal(t, 100*int(QuotaPerUnit), ScaleQuotaForDisplayMode(100))
}
