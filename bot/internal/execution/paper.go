// Package execution provides trade execution backends.
// PaperTrader is a zero-latency, zero-cost simulation layer for strategy
// validation before connecting to a live exchange.
package execution

import (
	"fmt"
	"sync"
	"time"

	"github.com/gymmo/bot/internal/exchange"
)

// Position tracks a single open market position.
type Position struct {
	MarketID  string
	Shares    float64   // positive = long YES, negative = short YES
	AvgPrice  float64   // average entry price
	EntryTime time.Time
}

// Fill records an executed trade.
type Fill struct {
	MarketID  string
	Side      exchange.Side
	Shares    float64
	Price     float64
	Notional  float64
	Timestamp time.Time
}

// PaperTrader records simulated trades and tracks P&L without touching real money.
// All methods are goroutine-safe.
type PaperTrader struct {
	mu        sync.Mutex
	bankroll  float64
	positions map[string]*Position
	fills     []Fill
}

// NewPaperTrader creates a paper trader with an initial bankroll.
func NewPaperTrader(initialBankroll float64) *PaperTrader {
	return &PaperTrader{
		bankroll:  initialBankroll,
		positions: make(map[string]*Position),
	}
}

// Execute opens or adds to a position.
//
//	marketID           – the prediction market contract identifier
//	side               – Buy (long YES) or Sell (short YES)
//	fractionOfBankroll – Kelly-sized fraction (e.g. 0.03 = 3% of bankroll)
//	marketPrice        – current market price (0–1)
func (pt *PaperTrader) Execute(
	marketID string,
	side exchange.Side,
	fractionOfBankroll, marketPrice float64,
) (Fill, error) {
	if marketPrice <= 0 || marketPrice >= 1 {
		return Fill{}, fmt.Errorf("invalid market price %.4f", marketPrice)
	}
	if fractionOfBankroll <= 0 {
		return Fill{}, fmt.Errorf("position size must be positive")
	}

	pt.mu.Lock()
	defer pt.mu.Unlock()

	notional := pt.bankroll * fractionOfBankroll
	shares := notional / marketPrice
	if side == exchange.Sell {
		shares = -shares
	}

	// Debit/credit the bankroll.
	if side == exchange.Buy {
		pt.bankroll -= notional
	} else {
		pt.bankroll += notional
	}

	// Update or create position.
	pos := pt.positions[marketID]
	if pos == nil {
		pos = &Position{MarketID: marketID, EntryTime: time.Now()}
		pt.positions[marketID] = pos
	}
	// Running average price.
	totalShares := pos.Shares + shares
	if totalShares != 0 {
		pos.AvgPrice = (pos.Shares*pos.AvgPrice + shares*marketPrice) / totalShares
	}
	pos.Shares = totalShares

	f := Fill{
		MarketID:  marketID,
		Side:      side,
		Shares:    absF(shares),
		Price:     marketPrice,
		Notional:  notional,
		Timestamp: time.Now(),
	}
	pt.fills = append(pt.fills, f)
	return f, nil
}

// Settle closes a position at the contract's final resolution (0 = NO, 1 = YES).
// Returns the realised P&L.
func (pt *PaperTrader) Settle(marketID string, resolution float64) float64 {
	pt.mu.Lock()
	defer pt.mu.Unlock()

	pos, ok := pt.positions[marketID]
	if !ok {
		return 0
	}
	// Realised P&L = shares × (resolution - avgEntry).
	pnl := pos.Shares * (resolution - pos.AvgPrice)
	pt.bankroll += pos.Shares * resolution
	delete(pt.positions, marketID)
	return pnl
}

// UnrealizedPnL computes mark-to-market P&L across all open positions
// given a map of current market prices keyed by marketID.
func (pt *PaperTrader) UnrealizedPnL(marketPrices map[string]float64) float64 {
	pt.mu.Lock()
	defer pt.mu.Unlock()

	total := 0.0
	for id, pos := range pt.positions {
		if price, ok := marketPrices[id]; ok {
			total += pos.Shares * (price - pos.AvgPrice)
		}
	}
	return total
}

// Bankroll returns the current available cash (bankroll minus open notional).
func (pt *PaperTrader) Bankroll() float64 {
	pt.mu.Lock()
	defer pt.mu.Unlock()
	return pt.bankroll
}

// Fills returns a copy of all executed fills.
func (pt *PaperTrader) Fills() []Fill {
	pt.mu.Lock()
	defer pt.mu.Unlock()
	out := make([]Fill, len(pt.fills))
	copy(out, pt.fills)
	return out
}

// OpenPositions returns a snapshot of all open positions.
func (pt *PaperTrader) OpenPositions() map[string]Position {
	pt.mu.Lock()
	defer pt.mu.Unlock()
	out := make(map[string]Position, len(pt.positions))
	for k, v := range pt.positions {
		out[k] = *v
	}
	return out
}

func absF(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
