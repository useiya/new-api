package model

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/stretchr/testify/require"
)

func TestUpdateOptionRejectsInvalidTopupGroupRatioWithoutPersistingOrMutating(t *testing.T) {
	require.NoError(t, DB.AutoMigrate(&Option{}))
	require.NoError(t, DB.Where("key = ?", "TopupGroupRatio").Delete(&Option{}).Error)

	originalRuntime := common.TopupGroupRatio2JSONString()
	common.OptionMapRWMutex.Lock()
	originalOptionMap := common.OptionMap
	common.OptionMap = map[string]string{}
	common.OptionMapRWMutex.Unlock()
	t.Cleanup(func() {
		require.NoError(t, common.UpdateTopupGroupRatioByJSONString(originalRuntime))
		common.OptionMapRWMutex.Lock()
		common.OptionMap = originalOptionMap
		common.OptionMapRWMutex.Unlock()
		_ = DB.Where("key = ?", "TopupGroupRatio").Delete(&Option{}).Error
	})

	validValue := `{"default":1,"vip":1.25}`
	require.NoError(t, UpdateOption("TopupGroupRatio", validValue))
	require.Equal(t, 1.25, common.GetTopupGroupRatio("vip"))
	require.Equal(t, validValue, getOptionValueForTest(t, "TopupGroupRatio"))
	require.Equal(t, validValue, getOptionMapValueForTest("TopupGroupRatio"))

	require.Error(t, UpdateOption("TopupGroupRatio", `{"default":`))
	require.Equal(t, 1.25, common.GetTopupGroupRatio("vip"))
	require.Equal(t, validValue, getOptionValueForTest(t, "TopupGroupRatio"))
	require.Equal(t, validValue, getOptionMapValueForTest("TopupGroupRatio"))

	require.Error(t, UpdateOption("TopupGroupRatio", `{"default":0}`))
	require.Equal(t, 1.25, common.GetTopupGroupRatio("vip"))
	require.Equal(t, validValue, getOptionValueForTest(t, "TopupGroupRatio"))
	require.Equal(t, validValue, getOptionMapValueForTest("TopupGroupRatio"))
}

func TestValidateOptionBeforePersistRejectsInvalidGroupNotes(t *testing.T) {
	require.NoError(t, validateOptionBeforePersist("group_ratio_setting.group_notes", `{}`))
	require.NoError(t, validateOptionBeforePersist("group_ratio_setting.group_notes", `{"vip":"大客户"}`))
	require.Error(t, validateOptionBeforePersist("group_ratio_setting.group_notes", `{"vip":1}`))
	require.Error(t, validateOptionBeforePersist("group_ratio_setting.group_notes", `{"vip":`))
}

func getOptionValueForTest(t *testing.T, key string) string {
	t.Helper()
	var option Option
	require.NoError(t, DB.First(&option, "key = ?", key).Error)
	return option.Value
}

func getOptionMapValueForTest(key string) string {
	common.OptionMapRWMutex.RLock()
	defer common.OptionMapRWMutex.RUnlock()
	return common.OptionMap[key]
}
