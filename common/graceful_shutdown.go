package common

import (
	"context"
	"sync"
	"sync/atomic"
)

type GracefulShutdownManager struct {
	draining        atomic.Bool
	activeRequests  atomic.Int64
	activeRequestWg sync.WaitGroup
}

var DefaultGracefulShutdownManager = NewGracefulShutdownManager()

func NewGracefulShutdownManager() *GracefulShutdownManager {
	return &GracefulShutdownManager{}
}

func (m *GracefulShutdownManager) BeginDraining() {
	if m == nil {
		return
	}
	m.draining.Store(true)
}

func (m *GracefulShutdownManager) IsDraining() bool {
	if m == nil {
		return false
	}
	return m.draining.Load()
}

func (m *GracefulShutdownManager) StartRequest() {
	if m == nil {
		return
	}
	m.activeRequestWg.Add(1)
	m.activeRequests.Add(1)
}

func (m *GracefulShutdownManager) FinishRequest() {
	if m == nil {
		return
	}
	m.activeRequests.Add(-1)
	m.activeRequestWg.Done()
}

func (m *GracefulShutdownManager) ActiveRequests() int64 {
	if m == nil {
		return 0
	}
	return m.activeRequests.Load()
}

func (m *GracefulShutdownManager) Wait(ctx context.Context) error {
	if m == nil {
		return nil
	}

	done := make(chan struct{})
	go func() {
		m.activeRequestWg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
