// Package mock provides a synthetic prediction market exchange for testing.
// Prices follow a mean-reverting OU process in logit space toward trueProb,
// mimicking how a real market converges as information accumulates.
package mock

import (
	"context"
	"math"
	"math/rand"
	"time"

	"github.com/gymmo/bot/internal/exchange"
)

// MockExchange simulates a prediction market feed.
type MockExchange struct {
	trueProb     float64
	processVol   float64       // noise per tick (logit space)
	tickInterval time.Duration
	rng          *rand.Rand
}

// New creates a mock exchange.
//
//	trueProb     – the probability the market will eventually converge to
//	processVol   – per-tick noise magnitude in logit space (e.g. 0.05)
//	tickInterval – how often a new price tick is emitted
func New(trueProb, processVol float64, tickInterval time.Duration) *MockExchange {
	return &MockExchange{
		trueProb:     trueProb,
		processVol:   processVol,
		tickInterval: tickInterval,
		rng:          rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Subscribe starts emitting Ticks on the returned channel.
// The channel is closed when ctx is cancelled.
func (m *MockExchange) Subscribe(ctx context.Context, marketID string) (<-chan exchange.Tick, error) {
	ch := make(chan exchange.Tick, 16)

	go func() {
		defer close(ch)

		price := 0.50 // start at 50/50
		ticker := time.NewTicker(m.tickInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				// OU mean-reversion toward trueProb in logit space.
				lp := logit(price)
				lt := logit(m.trueProb)
				lp += 0.10*(lt-lp) + m.processVol*m.rng.NormFloat64()
				price = clamp(sigmoid(lp), 0.01, 0.99)

				vol := 100 * math.Abs(price-m.trueProb) * m.rng.ExpFloat64()

				ch <- exchange.Tick{
					MarketID:  marketID,
					Price:     price,
					Volume:    vol,
					Timestamp: time.Now(),
				}
			}
		}
	}()

	return ch, nil
}

// GetOrderBook returns a synthetic order book with a fixed spread around the true prob.
func (m *MockExchange) GetOrderBook(_ context.Context, marketID string) (exchange.OrderBook, error) {
	const spread = 0.02
	return exchange.OrderBook{
		MarketID: marketID,
		BestBid:  clamp(m.trueProb-spread/2, 0.01, 0.98),
		BestAsk:  clamp(m.trueProb+spread/2, 0.02, 0.99),
		Spread:   spread,
	}, nil
}

// PlaceOrder simulates an immediate fill with a 1% spread crossing cost.
func (m *MockExchange) PlaceOrder(_ context.Context, order exchange.Order) (exchange.Fill, error) {
	fillPrice := m.trueProb
	if order.Side == exchange.Buy {
		fillPrice += 0.01
	} else {
		fillPrice -= 0.01
	}
	return exchange.Fill{
		Order:     order,
		FillPrice: clamp(fillPrice, 0.01, 0.99),
		Timestamp: time.Now(),
	}, nil
}

// Name identifies this exchange.
func (m *MockExchange) Name() string { return "mock" }

// --- math helpers ---

func logit(p float64) float64  { return math.Log(p / (1 - p)) }
func sigmoid(x float64) float64 { return 1.0 / (1.0 + math.Exp(-x)) }
func clamp(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}
