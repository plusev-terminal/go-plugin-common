package account

import tt "github.com/plusev-terminal/go-plugin-common/v2/trading"

// AccountEvent is a change of the account as the venue pushed it: the data a
// plugin returns from HandleStreamMessage on a stream the accountStream
// command opened. Rows have the shapes getPositions and getOrders answer
// with, grouped by scope the same way; fills are getRecentFills' records.
//
// The host relies on a stream only while it hears from it. An event with
// nothing set says the stream is alive: a plugin returns one when the venue
// confirms the subscription and then at least every 20 seconds (usually for
// the venue's answer to the heartbeat ping). While a stream is silent the
// host reads the account by polling, as it does without one.
type AccountEvent struct {
	// Orders are whole order rows, identified by OrderID within their scope.
	// A row whose Status is Done leaves the account.
	Orders map[ScopeType][]Order `json:"orders,omitempty"`

	// Positions are whole position rows. A row replaces the symbol's
	// position — only its side's when Hedged. Quantity zero closes: the row of
	// Side when Side is set, else every row of the symbol.
	Positions map[ScopeType][]Position `json:"positions,omitempty"`

	// Fills are new executions, identified by TxID.
	Fills []tt.TradeRecord `json:"fills,omitempty"`

	// BalancesChanged asks the host to read the balances again.
	BalancesChanged bool `json:"balancesChanged,omitempty"`

	// Error says the venue refused the stream (credentials, permissions). The
	// host ends it, polls, and asks again much later.
	Error string `json:"error,omitempty"`
}
