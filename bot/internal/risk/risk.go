// Package risk implements position sizing, drawdown control, and portfolio
// risk metrics (VaR, Expected Shortfall) for the prediction market bot.
package risk

import (
	"math"
	"sort"
)

// Config holds all risk management parameters.
type Config struct {
	MaxPositionFraction float64 // max fraction of bankroll per bet (e.g. 0.05)
	KellyFraction       float64 // fractional Kelly multiplier (e.g. 0.25 = quarter Kelly)
	MaxDrawdown         float64 // halt trading if drawdown exceeds this (e.g. 0.20)
	MinEdge             float64 // minimum |model_prob - market_price| to trade (e.g. 0.02)
}

// DefaultConfig returns conservative, production-grade defaults.
func DefaultConfig() Config {
	return Config{
		MaxPositionFraction: 0.05,
		KellyFraction:       0.25,
		MaxDrawdown:         0.20,
		MinEdge:             0.02,
	}
}

// Manager enforces risk limits and sizes positions.
type Manager struct {
	cfg      Config
	bankroll float64
	peak     float64 // highest bankroll observed (for drawdown calculation)
}

// NewManager creates a risk manager with initial bankroll.
func NewManager(initialBankroll float64, cfg Config) *Manager {
	return &Manager{cfg: cfg, bankroll: initialBankroll, peak: initialBankroll}
}

// PositionFraction returns the fraction of bankroll to commit using fractional Kelly.
//
//	modelProb   – model's estimated YES probability
//	marketPrice – current market price of YES share (= cost to win $1)
//	buyYES      – true = long YES, false = short YES (buy NO)
//
// Kelly derivation:
//
//	Buying YES:  f* = (p - q) / (1 - q)
//	Selling YES: equivalent to buying NO at price (1-q).
//	             f* = ((1-p) - (1-q)) / (1-(1-q))  =  (q - p) / q
func (m *Manager) PositionFraction(modelProb, marketPrice float64, buyYES bool) float64 {
	if marketPrice <= 0 || marketPrice >= 1 {
		return 0
	}

	var kelly float64
	if buyYES {
		edge := modelProb - marketPrice
		if edge <= 0 {
			return 0
		}
		kelly = edge / (1 - marketPrice)
	} else {
		// Selling YES = buying NO at price (1-marketPrice).
		edge := marketPrice - modelProb
		if edge <= 0 {
			return 0
		}
		kelly = edge / marketPrice
	}

	size := kelly * m.cfg.KellyFraction
	if size > m.cfg.MaxPositionFraction {
		size = m.cfg.MaxPositionFraction
	}
	return size
}

// HasMinEdge reports whether the edge clears the minimum trading threshold.
func (m *Manager) HasMinEdge(modelProb, marketPrice float64) bool {
	return math.Abs(modelProb-marketPrice) >= m.cfg.MinEdge
}

// CheckDrawdown reports whether the bot should continue trading.
// Returns false if peak-to-trough drawdown exceeds the configured limit.
func (m *Manager) CheckDrawdown() bool {
	if m.bankroll > m.peak {
		m.peak = m.bankroll
	}
	if m.peak == 0 {
		return true
	}
	dd := (m.peak - m.bankroll) / m.peak
	return dd < m.cfg.MaxDrawdown
}

// UpdateBankroll records a P&L event.
func (m *Manager) UpdateBankroll(delta float64) { m.bankroll += delta }

// Bankroll returns the current bankroll.
func (m *Manager) Bankroll() float64 { return m.bankroll }

// Drawdown returns the current peak-to-trough drawdown fraction.
func (m *Manager) Drawdown() float64 {
	if m.peak == 0 {
		return 0
	}
	return (m.peak - m.bankroll) / m.peak
}

// PortfolioVaR computes portfolio Value-at-Risk at the given confidence level
// from a copula-simulated outcome matrix.
//
//	positions  – dollar notional per contract
//	prices     – current market prices (cost of YES share)
//	outcomes   – [nPaths][nContracts] simulated resolution booleans
//	confidence – e.g. 0.95 for 95% VaR
//
// Returns the loss at the (1-confidence) left tail quantile.
// A positive return value means a loss.
func PortfolioVaR(positions, prices []float64, outcomes [][]bool, confidence float64) float64 {
	pnls := portfolioPnLs(positions, prices, outcomes)
	sort.Float64s(pnls)
	idx := int(math.Max(0, float64(len(pnls))*(1-confidence)-1))
	return -pnls[idx] // return as a positive loss
}

// ExpectedShortfall (CVaR) is the average loss beyond the VaR threshold.
// More informative than VaR for fat-tailed distributions.
func ExpectedShortfall(positions, prices []float64, outcomes [][]bool, confidence float64) float64 {
	pnls := portfolioPnLs(positions, prices, outcomes)
	sort.Float64s(pnls)
	cutoff := int(float64(len(pnls)) * (1 - confidence))
	if cutoff <= 0 {
		return 0
	}
	sum := 0.0
	for i := 0; i < cutoff; i++ {
		sum += pnls[i]
	}
	return -(sum / float64(cutoff)) // return as a positive loss
}

func portfolioPnLs(positions, prices []float64, outcomes [][]bool) []float64 {
	pnls := make([]float64, len(outcomes))
	for i, row := range outcomes {
		pnl := 0.0
		for j, resolved := range row {
			if resolved {
				pnl += positions[j] * (1 - prices[j]) // win: gain the (1 - cost)
			} else {
				pnl -= positions[j] * prices[j] // lose: lose the cost
			}
		}
		pnls[i] = pnl
	}
	return pnls
}
