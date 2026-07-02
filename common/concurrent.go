package common

import "sync/atomic"

const RelayGlobalConcurrentKey = "concurrent:relay:global"

var localRelayCurrentConcurrent int64

func AddLocalRelayCurrentConcurrent(delta int64) int64 {
	current := atomic.AddInt64(&localRelayCurrentConcurrent, delta)
	if current < 0 {
		atomic.StoreInt64(&localRelayCurrentConcurrent, 0)
		return 0
	}
	return current
}

func GetLocalRelayCurrentConcurrent() int64 {
	return atomic.LoadInt64(&localRelayCurrentConcurrent)
}

func ResetLocalRelayCurrentConcurrentForTest() {
	atomic.StoreInt64(&localRelayCurrentConcurrent, 0)
}
