package wasmutils

import (
	"encoding/json"
	"time"

	"github.com/extism/go-pdk"
)

// Import the time_now host function
//
//go:wasmimport extism:host/user time_now
func hostTimeNow(_ uint64) uint64

// Now returns the current time from the host's time_now function: a zero
// time and no error when the host did not answer.
//
// It is the clock to read wherever a wrong time would matter on a Terminal
// that predates the plugin clock (2026-12-28): those run the module on a
// clock frozen in 2022, so time.Now is not enough there. Fall back to it:
//
//	t, err := wasmutils.Now()
//	if err != nil || t.IsZero() {
//		t = time.Now()
//	}
//
// Measure elapsed times on the same clock (t.Sub(start)), never with
// time.Since.
func Now() (time.Time, error) {
	// Call the host function to get current time (pass 0 as dummy parameter)
	offset := hostTimeNow(0)
	if offset == 0 {
		// Host function failed, return zero time
		return time.Time{}, nil
	}

	// Read the time data from memory
	timeMem := pdk.FindMemory(offset)
	timeBytes := timeMem.ReadBytes()

	// Unmarshal the JSON time
	var t time.Time
	if err := json.Unmarshal(timeBytes, &t); err != nil {
		return time.Time{}, err
	}

	return t, nil
}
