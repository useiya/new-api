package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTopUpAmountScanAcceptsIntegerDecimalValues(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  TopUpAmount
	}{
		{name: "mysql decimal bytes", value: []byte("10.000000"), want: 10},
		{name: "decimal string", value: "500.000000", want: 500},
		{name: "plain integer string", value: "20", want: 20},
		{name: "integer value", value: int64(100), want: 100},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var amount TopUpAmount

			err := amount.Scan(tc.value)

			require.NoError(t, err)
			assert.Equal(t, tc.want, amount)
		})
	}
}

func TestTopUpAmountScanRejectsFractionalDecimalValues(t *testing.T) {
	var amount TopUpAmount

	err := amount.Scan([]byte("10.500000"))

	require.Error(t, err)
}
