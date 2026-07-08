package controller

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseChannelTypeFilter(t *testing.T) {
	assert.Equal(t, 24, parseChannelTypeFilter("24"))
	assert.Equal(t, 14, parseChannelTypeFilter(" 14 "))
	assert.Equal(t, -1, parseChannelTypeFilter(""))
	assert.Equal(t, -1, parseChannelTypeFilter("other"))
}

func TestParseChannelTypeListFilter(t *testing.T) {
	got := parseChannelTypeListFilter("1, 14, bad, 24, 14,,0")

	require.Equal(t, []int{1, 14, 24, 0}, got)
}

func TestChannelMatchesTypeFilters(t *testing.T) {
	assert.True(t, channelMatchesTypeFilters(24, 24, nil))
	assert.False(t, channelMatchesTypeFilters(14, 24, nil))
	assert.True(t, channelMatchesTypeFilters(43, -1, []int{1, 14, 24}))
	assert.False(t, channelMatchesTypeFilters(1, -1, []int{1, 14, 24}))
}
