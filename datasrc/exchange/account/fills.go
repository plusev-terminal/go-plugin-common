package account

import (
	"encoding/json"
	"time"

	tt "github.com/plusev-terminal/go-plugin-common/v2/trading"
)

// FillsResponse is the response type of the getRecentFills command: the
// account's newest executions since the asked time. SymbolKey is the venue
// symbol the order and position rows carry.
//
// Unlike getTradeHistory it promises no completeness. It feeds live views and
// never bookkeeping.
type FillsResponse struct {
	FetchedAt time.Time `json:"fetchedAt,omitempty"`

	Fills []tt.TradeRecord `json:"fills,omitempty"`

	// Raw stores the unmodified exchange payload for debugging/support.
	Raw json.RawMessage `json:"raw,omitempty"`

	Extra map[string]any `json:"extra,omitempty"`
}
