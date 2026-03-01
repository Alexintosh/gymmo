package engine

// Ensemble combines probability estimates from multiple sources via a
// weighted average. Add new model sources by registering them in the
// weights map — the weights need not sum to 1 (they are normalised).
type Ensemble struct {
	weights map[string]float64
	total   float64
}

// NewEnsemble creates an ensemble with named source weights.
//
// Example:
//
//	eng := NewEnsemble(map[string]float64{
//	    "particle": 0.60,  // particle filter (real-time)
//	    "mc":       0.30,  // Monte Carlo simulation
//	    "baseline": 0.10,  // calibration prior
//	})
func NewEnsemble(weights map[string]float64) *Ensemble {
	total := 0.0
	for _, w := range weights {
		total += w
	}
	return &Ensemble{weights: weights, total: total}
}

// Estimate returns the normalised weighted average of the provided estimates.
// Sources not present in the weights map are silently ignored.
func (e *Ensemble) Estimate(estimates map[string]float64) float64 {
	sum, wsum := 0.0, 0.0
	for name, est := range estimates {
		if w, ok := e.weights[name]; ok {
			sum += w * est
			wsum += w
		}
	}
	if wsum == 0 {
		return 0
	}
	return sum / wsum
}
