package engine

import (
	"math"
	"math/rand"
	"sort"
	"sync"
)

// ParticleFilter maintains a posterior distribution over the "true" probability
// of a prediction market contract using Sequential Monte Carlo in logit space.
//
// Why logit space?
//   - Probabilities are bounded (0, 1); a random walk in probability space would
//     leak outside that range. Logit maps (0,1) → (-∞, +∞), making an unbounded
//     random walk natural, with sigmoid mapping back when needed.
//
// Why resample?
//   - After many updates, all weight concentrates on a few particles (weight
//     degeneracy). Systematic resampling re-diversifies the particle population
//     while preserving the weighted distribution exactly.
type ParticleFilter struct {
	n          int
	logitParts []float64 // particles in logit(probability) space
	weights    []float64
	processVol float64 // state transition noise (logit space, per update)
	obsNoise   float64 // observation noise (probability space)
	rng        *rand.Rand
	mu         sync.Mutex
	history    []float64 // sequence of filtered probability estimates
}

// NewParticleFilter creates a filter ready to receive observations.
//
//	nParticles – particle count (5000 is a good default)
//	priorProb  – initial belief (e.g. Polymarket opening price)
//	processVol – how quickly the true probability can change per tick (e.g. 0.03)
//	obsNoise   – how noisy market prices are as observations (e.g. 0.03)
func NewParticleFilter(nParticles int, priorProb, processVol, obsNoise float64) *ParticleFilter {
	rng := rand.New(rand.NewSource(99))
	lp := logit(priorProb)

	parts := make([]float64, nParticles)
	weights := make([]float64, nParticles)
	for i := range parts {
		parts[i] = lp + rng.NormFloat64()*0.25 // 0.25 logit ≈ ±0.06 in prob space
		weights[i] = 1.0 / float64(nParticles)
	}

	return &ParticleFilter{
		n:          nParticles,
		logitParts: parts,
		weights:    weights,
		processVol: processVol,
		obsNoise:   obsNoise,
		rng:        rng,
	}
}

// Update incorporates a new observation (market price, poll result, vote count, …).
// Runs: propagate → reweight → normalize → resample-if-needed.
func (pf *ParticleFilter) Update(obs float64) {
	pf.mu.Lock()
	defer pf.mu.Unlock()

	// 1. Propagate: logit random walk.
	for i := range pf.logitParts {
		pf.logitParts[i] += pf.rng.NormFloat64() * pf.processVol
	}

	// 2. Reweight: Gaussian likelihood p(obs | particle).
	logWeights := make([]float64, pf.n)
	maxLW := math.Inf(-1)
	for i, lp := range pf.logitParts {
		p := sigmoid(lp)
		lw := math.Log(pf.weights[i]+1e-300) - 0.5*sq((obs-p)/pf.obsNoise)
		logWeights[i] = lw
		if lw > maxLW {
			maxLW = lw
		}
	}

	// 3. Normalize using log-sum-exp trick (numerical stability).
	sum := 0.0
	for i, lw := range logWeights {
		pf.weights[i] = math.Exp(lw - maxLW)
		sum += pf.weights[i]
	}
	for i := range pf.weights {
		pf.weights[i] /= sum
	}

	// 4. Resample when ESS < N/2 (particle degeneracy).
	ess := 0.0
	for _, w := range pf.weights {
		ess += w * w
	}
	ess = 1.0 / ess
	if ess < float64(pf.n)/2 {
		pf.systematicResample()
	}

	pf.history = append(pf.history, pf.estimate())
}

// Estimate returns the weighted mean probability.
func (pf *ParticleFilter) Estimate() float64 {
	pf.mu.Lock()
	defer pf.mu.Unlock()
	return pf.estimate()
}

func (pf *ParticleFilter) estimate() float64 {
	s := 0.0
	for i, lp := range pf.logitParts {
		s += sigmoid(lp) * pf.weights[i]
	}
	return s
}

// CredibleInterval returns the weighted (alpha/2, 1-alpha/2) quantile interval.
// E.g. alpha=0.05 gives a 95% credible interval.
func (pf *ParticleFilter) CredibleInterval(alpha float64) (lo, hi float64) {
	pf.mu.Lock()
	defer pf.mu.Unlock()

	type pw struct{ p, w float64 }
	pairs := make([]pw, pf.n)
	for i, lp := range pf.logitParts {
		pairs[i] = pw{sigmoid(lp), pf.weights[i]}
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].p < pairs[j].p })

	cum := 0.0
	lo, hi = pairs[0].p, pairs[pf.n-1].p
	loFound := false
	for _, pw := range pairs {
		cum += pw.w
		if !loFound && cum >= alpha/2 {
			lo = pw.p
			loFound = true
		}
		if cum >= 1-alpha/2 {
			hi = pw.p
			break
		}
	}
	return lo, hi
}

// History returns all probability estimates recorded after each Update call.
func (pf *ParticleFilter) History() []float64 {
	pf.mu.Lock()
	defer pf.mu.Unlock()
	out := make([]float64, len(pf.history))
	copy(out, pf.history)
	return out
}

// systematicResample draws N new particles proportional to weights with a
// single uniform draw — lower variance than multinomial resampling.
func (pf *ParticleFilter) systematicResample() {
	cs := make([]float64, pf.n)
	cs[0] = pf.weights[0]
	for i := 1; i < pf.n; i++ {
		cs[i] = cs[i-1] + pf.weights[i]
	}

	newParts := make([]float64, pf.n)
	u := pf.rng.Float64() / float64(pf.n)
	for i := 0; i < pf.n; i++ {
		ui := u + float64(i)/float64(pf.n)
		j := sort.SearchFloat64s(cs, ui)
		if j >= pf.n {
			j = pf.n - 1
		}
		newParts[i] = pf.logitParts[j]
	}

	pf.logitParts = newParts
	for i := range pf.weights {
		pf.weights[i] = 1.0 / float64(pf.n)
	}
}

// --- shared math helpers for the engine package ---

func logit(p float64) float64 {
	p = math.Max(1e-9, math.Min(1-1e-9, p))
	return math.Log(p / (1 - p))
}

func sigmoid(x float64) float64 { return 1.0 / (1.0 + math.Exp(-x)) }
