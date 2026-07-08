package common

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGracefulShutdownManagerWaitsForActiveRequests(t *testing.T) {
	manager := NewGracefulShutdownManager()
	manager.StartRequest()

	waitDone := make(chan error, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		waitDone <- manager.Wait(ctx)
	}()

	select {
	case err := <-waitDone:
		t.Fatalf("wait returned too early: %v", err)
	case <-time.After(50 * time.Millisecond):
	}

	require.Equal(t, int64(1), manager.ActiveRequests())
	manager.FinishRequest()

	require.NoError(t, <-waitDone)
	assert.Equal(t, int64(0), manager.ActiveRequests())
}

func TestGracefulShutdownManagerWaitHonorsContextDeadline(t *testing.T) {
	manager := NewGracefulShutdownManager()
	manager.StartRequest()
	defer manager.FinishRequest()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	err := manager.Wait(ctx)
	require.Error(t, err)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}
