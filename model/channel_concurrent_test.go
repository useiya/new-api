package model

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUpdateChannelMaxConcurrentRequestsAllowsClearingLimit(t *testing.T) {
	truncateTables(t)

	limit := 3
	channel := Channel{
		Name:                  "channel-concurrent-limit-test",
		MaxConcurrentRequests: &limit,
	}
	require.NoError(t, DB.Create(&channel).Error)

	require.NoError(t, UpdateChannelMaxConcurrentRequests(channel.Id, nil))

	var cleared Channel
	require.NoError(t, DB.First(&cleared, channel.Id).Error)
	require.Nil(t, cleared.MaxConcurrentRequests)

	nextLimit := 5
	require.NoError(t, UpdateChannelMaxConcurrentRequests(channel.Id, &nextLimit))

	var updated Channel
	require.NoError(t, DB.First(&updated, channel.Id).Error)
	require.NotNil(t, updated.MaxConcurrentRequests)
	require.Equal(t, nextLimit, *updated.MaxConcurrentRequests)
}
