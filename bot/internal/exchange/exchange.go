// Package exchange defines the generic interface for any prediction market.
// Implementations (Polymarket, Kalshi, mock) satisfy this interface.
package exchange

import (
	"context"
	"time"
)

// Side represents the direction of a trade.
type Side int

const (
	Buy  Side = 1
	Sell Side = -1
)

// Tick is a single price update streamed from an exchange.
type Tick struct {
	MarketID  string
	Price     float64 // 0–1 (probability price)
	Volume    float64
	Timestamp time.Time
}

// OrderBook holds the current best bid/ask for a market.
type OrderBook struct {
	MarketID string
	BestBid  float64
	BestAsk  float64
	Spread   float64
}

// Order is a request to buy or sell shares.
type Order struct {
	MarketID   string
	Side       Side
	Shares     float64
	LimitPrice float64 // 0 = market order
}

// Fill is the result of a successfully executed order.
type Fill struct {
	Order     Order
	FillPrice float64
	Timestamp time.Time
}

// Exchange is the pluggable interface for any prediction market venue.
// Add a new exchange by satisfying this interface.
type Exchange interface {
	// Subscribe starts streaming price ticks for a market.
	Subscribe(ctx context.Context, marketID string) (<-chan Tick, error)

	// GetOrderBook returns the current order book snapshot.
	GetOrderBook(ctx context.Context, marketID string) (OrderBook, error)

	// PlaceOrder submits an order and returns the fill.
	PlaceOrder(ctx context.Context, order Order) (Fill, error)

	// Name returns the exchange identifier.
	Name() string
}
