package plugin

import "runtime"

// yieldToRuntime hands the Go scheduler one turn at the end of an exported
// call. Every export the host calls per request goes through it.
//
// A plugin is a reactor (GOOS=wasip1 -buildmode=c-shared): between two host
// calls nothing runs, so the runtime's background goroutines — the GC's mark
// worker and sweeper, a plugin's own goroutines — only run when an exported
// function returns control to the scheduler. An export that never does leaves
// them starved: the heap is then reclaimed only by the lazy sweep on the
// allocation path, which keeps up for a while and then stops, and every
// further allocation is retained until memory.grow fails and the host sees
// the plugin die with "out of bounds memory access" (the same defect as
// inspektor-gadget#5917). Measured on the Orderly datasource, getOHLCV with
// 1000 candles: 2.5 GiB of linear memory after 3000 calls without this turn,
// 17 MiB with it.
//
// The turn costs one scheduler round-trip: with nothing runnable the export
// goroutine is picked straight back up.
func yieldToRuntime() {
	runtime.Gosched()
}
