// Package copula models tail dependence between correlated prediction market
// contracts using copula theory (Sklar's theorem).
//
// Why copulas?
//
// Linear correlation matrices only capture symmetric, linear co-movement.
// They miss tail dependence — the tendency for extreme co-movements that
// Gaussian models assign zero probability to. The 2008 Gaussian copula
// failure is the canonical example: extreme joint defaults had probability
// ~0 under Gaussian assumptions but ~18% under a t-copula with ν=4.
//
// For prediction markets, this means the probability of "all swing states
// flip simultaneously" is 2-5× higher under a t-copula than Gaussian.
package copula

import (
	"math"
	"math/rand"
	"time"
)

// SimResult summarises the output of a copula simulation.
type SimResult struct {
	// Outcomes[path][contract] = true if contract resolved YES on that path.
	Outcomes  [][]bool
	PSweepAll float64 // P(all contracts resolve YES)
	PLoseAll  float64 // P(all contracts resolve NO)
}

// SimulateGaussian runs N paths through a Gaussian copula.
// Tail dependence λ_U = λ_L = 0 — extreme co-movements have zero probability.
// Baseline; use as a benchmark, not for production tail risk.
//
//	probs  – marginal YES probabilities for each contract
//	corr   – d×d correlation matrix (must be positive semi-definite)
//	nPaths – simulation paths
func SimulateGaussian(probs []float64, corr [][]float64, nPaths int) SimResult {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	L := cholesky(corr)
	d := len(probs)

	outcomes := make([][]bool, nPaths)
	sweepAll, loseAll := 0.0, 0.0

	for i := 0; i < nPaths; i++ {
		z := randNormVec(rng, d)
		x := matVec(L, z)
		u := make([]float64, d)
		for j := range u {
			u[j] = normCDF(x[j])
		}
		row, all, none := applyThresholds(u, probs)
		outcomes[i] = row
		if all {
			sweepAll++
		}
		if none {
			loseAll++
		}
	}

	n := float64(nPaths)
	return SimResult{Outcomes: outcomes, PSweepAll: sweepAll / n, PLoseAll: loseAll / n}
}

// SimulateStudentT runs N paths through a Student-t copula.
// Symmetric upper and lower tail dependence:
//
//	λ_U = λ_L = 2·t_{ν+1}(-√((ν+1)(1-ρ)/(1+ρ)))
//
// With ν=4, ρ=0.6: λ ≈ 0.18 vs Gaussian's 0.
// This is the model to use for correlated prediction market portfolios.
//
//	nu – degrees of freedom (lower = heavier tails; 4–6 is typical)
func SimulateStudentT(probs []float64, corr [][]float64, nu float64, nPaths int) SimResult {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	L := cholesky(corr)
	d := len(probs)
	nuInt := int(math.Round(nu)) // chi-squared draw requires integer df

	outcomes := make([][]bool, nPaths)
	sweepAll, loseAll := 0.0, 0.0

	for i := 0; i < nPaths; i++ {
		z := randNormVec(rng, d)
		x := matVec(L, z)

		// χ²(ν) / ν scaling turns the correlated normal into a t.
		chi2 := 0.0
		for k := 0; k < nuInt; k++ {
			n := rng.NormFloat64()
			chi2 += n * n
		}
		s := math.Sqrt(chi2 / nu)

		u := make([]float64, d)
		for j := range u {
			u[j] = studentTCDF(x[j]/s, nu)
		}
		row, all, none := applyThresholds(u, probs)
		outcomes[i] = row
		if all {
			sweepAll++
		}
		if none {
			loseAll++
		}
	}

	n := float64(nPaths)
	return SimResult{Outcomes: outcomes, PSweepAll: sweepAll / n, PLoseAll: loseAll / n}
}

// TailDependence returns the upper (= lower) tail dependence coefficient for
// a bivariate t-copula with correlation ρ and ν degrees of freedom.
//
//	λ_U = 2·t_{ν+1}(-√((ν+1)(1-ρ)/(1+ρ)))
//
// Returns 0 for Gaussian (ν → ∞).
func TailDependence(nu, rho float64) float64 {
	arg := -math.Sqrt((nu + 1) * (1 - rho) / (1 + rho))
	return 2 * studentTCDF(arg, nu+1)
}

// --- linear algebra ---

// cholesky returns the lower Cholesky factor L such that A = L·Lᵀ.
func cholesky(A [][]float64) [][]float64 {
	n := len(A)
	L := make([][]float64, n)
	for i := range L {
		L[i] = make([]float64, n)
	}
	for i := 0; i < n; i++ {
		for j := 0; j <= i; j++ {
			s := A[i][j]
			for k := 0; k < j; k++ {
				s -= L[i][k] * L[j][k]
			}
			if i == j {
				L[i][j] = math.Sqrt(math.Max(s, 0))
			} else if L[j][j] > 0 {
				L[i][j] = s / L[j][j]
			}
		}
	}
	return L
}

func matVec(L [][]float64, z []float64) []float64 {
	n := len(z)
	x := make([]float64, n)
	for i := 0; i < n; i++ {
		for j := 0; j <= i; j++ {
			x[i] += L[i][j] * z[j]
		}
	}
	return x
}

func randNormVec(rng *rand.Rand, d int) []float64 {
	v := make([]float64, d)
	for i := range v {
		v[i] = rng.NormFloat64()
	}
	return v
}

// applyThresholds converts uniform[0,1] draws to binary outcomes via marginal probs.
func applyThresholds(u, probs []float64) (row []bool, allTrue, allFalse bool) {
	row = make([]bool, len(probs))
	allTrue, allFalse = true, true
	for j := range row {
		row[j] = u[j] < probs[j]
		allTrue = allTrue && row[j]
		allFalse = allFalse && !row[j]
	}
	return row, allTrue, allFalse
}

// --- probability distributions ---

// normCDF computes Φ(x) via the complementary error function.
func normCDF(x float64) float64 {
	return 0.5 * math.Erfc(-x/math.Sqrt2)
}

// studentTCDF computes the CDF of the Student-t distribution using a
// regularised incomplete beta function.
func studentTCDF(t, nu float64) float64 {
	x := nu / (nu + t*t)
	ib := regularisedIncompleteBeta(nu/2, 0.5, x)
	if t >= 0 {
		return 1 - 0.5*ib
	}
	return 0.5 * ib
}

// regularisedIncompleteBeta computes I_x(a,b) via Lentz's continued fraction.
func regularisedIncompleteBeta(a, b, x float64) float64 {
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 1
	}
	// Use symmetry relation for numerical stability.
	if x > (a+1)/(a+b+2) {
		return 1 - regularisedIncompleteBeta(b, a, 1-x)
	}
	la, _ := math.Lgamma(a)
	lb, _ := math.Lgamma(b)
	lab, _ := math.Lgamma(a + b)
	front := math.Exp(lab-la-lb+a*math.Log(x)+b*math.Log(1-x)) / a
	return front * betaCF(a, b, x)
}

// betaCF evaluates the continued fraction for the incomplete beta function.
func betaCF(a, b, x float64) float64 {
	const (
		maxIter = 200
		eps     = 3e-7
		tiny    = 1e-30
	)
	qab := a + b
	qap := a + 1
	qam := a - 1
	c := 1.0
	d := 1 - qab*x/qap
	if math.Abs(d) < tiny {
		d = tiny
	}
	d = 1 / d
	h := d

	for m := 1; m <= maxIter; m++ {
		m2 := 2 * float64(m)

		// Even step.
		aa := float64(m) * (b - float64(m)) * x / ((qam + m2) * (a + m2))
		d = 1 + aa*d
		if math.Abs(d) < tiny {
			d = tiny
		}
		c = 1 + aa/c
		if math.Abs(c) < tiny {
			c = tiny
		}
		d = 1 / d
		h *= d * c

		// Odd step.
		aa = -(a + float64(m)) * (qab + float64(m)) * x / ((a + m2) * (qap + m2))
		d = 1 + aa*d
		if math.Abs(d) < tiny {
			d = tiny
		}
		c = 1 + aa/c
		if math.Abs(c) < tiny {
			c = tiny
		}
		d = 1 / d
		del := d * c
		h *= del

		if math.Abs(del-1) < eps {
			break
		}
	}
	return h
}
