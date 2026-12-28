package plugin

import (
	"testing"

	m "github.com/plusev-terminal/go-plugin-common/v2/meta"
)

func noop(map[string]any) Response { return Response{} }

func TestCommandPrioritiesListIndependence(t *testing.T) {
	r := NewCommandRouter()
	if got := r.CommandPriorities(); got != nil {
		t.Fatalf("no declarations, got %v", got)
	}

	r.RegisterWithPriority("fetchHistory", noop, m.PriorityBackground)
	r.Register("createOrders", noop)
	r.MarkIndependent("createOrders")
	r.Register("getPositions", noop) // registered only: not declared

	got := r.CommandPriorities()
	want := []m.CommandInfo{
		{Name: "createOrders", Independent: true},
		{Name: "fetchHistory", Priority: m.PriorityBackground},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("declared commands = %+v, want %+v", got, want)
	}

	// A command may be both (sorted by name, cancelOrders comes first).
	r.RegisterWithPriority("cancelOrders", noop, m.PriorityTrading)
	r.MarkIndependent("cancelOrders")
	got = r.CommandPriorities()
	if len(got) != 3 || got[0] != (m.CommandInfo{Name: "cancelOrders", Priority: m.PriorityTrading, Independent: true}) {
		t.Fatalf("declared commands = %+v", got)
	}
}
