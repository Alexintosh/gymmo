// Package monitor tracks model calibration and trading performance.
// The primary calibration metric is the Brier Score:
//
//	BS = (1/N) Σ (p_i - o_i)²
//
//	< 0.20  good
//	< 0.10  excellent
//	0.06–0.12  top election forecasters (538, Economist)
//
// Model drift detection compares recent Brier scores against a rolling baseline,
// flagging when model quality has degraded significantly.
package monitor

import (
	"fmt"
	"math"
	"sync"
	"time"
)

// PnLPoint is a timestamped cumulative P&L observation.
type PnLPoint struct {
	Time       time.Time
	Cumulative float64
}

// Monitor tracks predictions, outcomes, P&L, and detects model drift.
// All methods are goroutine-safe.
type Monitor struct {
	mu          sync.Mutex
	predictions []float64
	outcomes    []float64
	pnlHistory  []PnLPoint
	tradeCount  int
}

// New returns a ready Monitor.
func New() *Monitor { return &Monitor{} }

// RecordPrediction stores a model probability for a contract at trade time.
// Must be paired with a later RecordOutcome call.
func (m *Monitor) RecordPrediction(prob float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.predictions = append(m.predictions, prob)
	m.tradeCount++
}

// RecordOutcome records the resolved outcome (0 = NO, 1 = YES) for the
// oldest unmatched prediction.
func (m *Monitor) RecordOutcome(outcome float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.outcomes = append(m.outcomes, outcome)
}

// BrierScore computes the Brier Score across all matched prediction-outcome pairs.
// Returns NaN if no pairs are available.
func (m *Monitor) BrierScore() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.brierScore()
}

func (m *Monitor) brierScore() float64 {
	n := min(len(m.predictions), len(m.outcomes))
	if n == 0 {
		return math.NaN()
	}
	sum := 0.0
	for i := 0; i < n; i++ {
		d := m.predictions[i] - m.outcomes[i]
		sum += d * d
	}
	return sum / float64(n)
}

// RecentBrierScore returns the Brier Score over the last `window` predictions.
func (m *Monitor) RecentBrierScore(window int) float64 {
	m.mu.Lock()
	defer m.mu.Unlock()

	n := min(len(m.predictions), len(m.outcomes))
	if n == 0 {
		return math.NaN()
	}
	start := max(0, n-window)
	sum := 0.0
	for i := start; i < n; i++ {
		d := m.predictions[i] - m.outcomes[i]
		sum += d * d
	}
	return sum / float64(n-start)
}

// RecordPnL appends a cumulative P&L observation.
func (m *Monitor) RecordPnL(cumPnL float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pnlHistory = append(m.pnlHistory, PnLPoint{Time: time.Now(), Cumulative: cumPnL})
}

// MaxDrawdown returns the maximum peak-to-trough drawdown fraction observed.
func (m *Monitor) MaxDrawdown() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.pnlHistory) == 0 {
		return 0
	}
	peak := m.pnlHistory[0].Cumulative
	maxDD := 0.0
	for _, p := range m.pnlHistory {
		if p.Cumulative > peak {
			peak = p.Cumulative
		}
		if peak != 0 {
			dd := (peak - p.Cumulative) / math.Abs(peak)
			if dd > maxDD {
				maxDD = dd
			}
		}
	}
	return maxDD
}

// IsDrifting reports whether recent model quality has significantly degraded
// compared to the overall baseline (recent Brier > baseline + threshold).
func (m *Monitor) IsDrifting(window int, threshold float64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	overall := m.brierScore()
	if math.IsNaN(overall) {
		return false
	}
	n := min(len(m.predictions), len(m.outcomes))
	if n < window {
		return false
	}
	start := n - window
	sum := 0.0
	for i := start; i < n; i++ {
		d := m.predictions[i] - m.outcomes[i]
		sum += d * d
	}
	recent := sum / float64(window)
	return recent > overall+threshold
}

// Report prints a human-readable performance summary.
func (m *Monitor) Report() {
	m.mu.Lock()
	defer m.mu.Unlock()

	bs := m.brierScore()
	dd := 0.0
	if len(m.pnlHistory) > 0 {
		// recompute without lock re-entrant call
		peak := m.pnlHistory[0].Cumulative
		for _, p := range m.pnlHistory {
			if p.Cumulative > peak {
				peak = p.Cumulative
			}
			if peak != 0 {
				d := (peak - p.Cumulative) / math.Abs(peak)
				if d > dd {
					dd = d
				}
			}
		}
	}

	bsStr := "N/A"
	if !math.IsNaN(bs) {
		bsStr = fmt.Sprintf("%.4f", bs)
	}
	fmt.Printf("[Monitor] Trades=%d  Brier=%s  MaxDrawdown=%.2f%%  P&L points=%d\n",
		m.tradeCount, bsStr, dd*100, len(m.pnlHistory))
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
