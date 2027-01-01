package account

import (
	"encoding/json"
	"testing"
)

func TestOrderStatusDone(t *testing.T) {
	for _, status := range []OrderStatus{OrderStatusFilled, OrderStatusCanceled, OrderStatusRejected, OrderStatusExpired, OrderStatusCompleted} {
		if !status.Done() {
			t.Errorf("%q.Done() = false, want true", status)
		}
	}

	for _, status := range []OrderStatus{OrderStatusNew, OrderStatusPartiallyFilled, OrderStatusIncomplete, OrderStatusUnknown, ""} {
		if status.Done() {
			t.Errorf("%q.Done() = true, want false", status)
		}
	}
}

// An event with nothing set is the sign of life, and stays an object on the
// wire: a null would not reach the host.
func TestEmptyAccountEventMarshalsAsObject(t *testing.T) {
	raw, err := json.Marshal(AccountEvent{})
	if err != nil {
		t.Fatal(err)
	}

	if string(raw) != "{}" {
		t.Errorf("empty event = %s, want {}", raw)
	}
}
