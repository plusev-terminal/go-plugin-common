package wasmutils

import "time"

// Import the sleep_ms host function
//
//go:wasmimport extism:host/user sleep_ms
func hostSleepMs(ms uint64) uint64

// Sleep pauses execution for the given duration by delegating to the host's
// sleep_ms function.
//
// Deprecated: plugin instances run on the host's real clock; use time.Sleep.
// Kept only so that builds against it keep compiling.
func Sleep(d time.Duration) {
	ms := uint64(d.Milliseconds())
	if ms == 0 {
		return
	}
	hostSleepMs(ms)
}
