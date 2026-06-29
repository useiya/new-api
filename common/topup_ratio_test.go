package common

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUpdateTopupGroupRatioRejectsInvalidWithoutMutatingCurrentRatios(t *testing.T) {
	original := TopupGroupRatio2JSONString()
	t.Cleanup(func() {
		require.NoError(t, UpdateTopupGroupRatioByJSONString(original))
	})

	require.NoError(t, UpdateTopupGroupRatioByJSONString(`{"default":1,"vip":1.25}`))
	require.Equal(t, 1.25, GetTopupGroupRatio("vip"))

	require.Error(t, UpdateTopupGroupRatioByJSONString(`{"default":`))
	require.Equal(t, 1.25, GetTopupGroupRatio("vip"))

	require.Error(t, UpdateTopupGroupRatioByJSONString(`{"default":0}`))
	require.Equal(t, 1.25, GetTopupGroupRatio("vip"))

	require.Error(t, UpdateTopupGroupRatioByJSONString(`{}`))
	require.Equal(t, 1.25, GetTopupGroupRatio("vip"))
}

func TestValidateTopupGroupRatioJSONString(t *testing.T) {
	require.NoError(t, ValidateTopupGroupRatioJSONString(`{"default":1,"vip":2}`))
	require.Error(t, ValidateTopupGroupRatioJSONString(`[]`))
	require.Error(t, ValidateTopupGroupRatioJSONString(`{"":1}`))
	require.Error(t, ValidateTopupGroupRatioJSONString(`{"default":-1}`))
}
