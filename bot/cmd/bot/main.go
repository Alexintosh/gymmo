// Bot is a production-grade prediction market trading bot that implements
// all five layers from the article:
//
//	Layer 1 – Data ingestion         (exchange feed via WebSocket-compatible interface)
//	Layer 2 – Probability engine     (particle filter + Monte Carlo ensemble)
//	Layer 3 – Dependency modelling   (Student-t copula for tail dependence)
//	Layer 4 – Risk management        (fractional Kelly + drawdown control + VaR)
//	Layer 5 – Monitoring             (Brier score + P&L + drift detection)
//
// For the thin-slice milestone the mock exchange emits synthetic prices that
// converge toward a hidden true probability. Swap mock.New(...) for a real
// exchange implementation to go live.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gymmo/bot/internal/copula"
	"github.com/gymmo/bot/internal/engine"
	"github.com/gymmo/bot/internal/exchange/mock"
	"github.com/gymmo/bot/internal/execution"
	"github.com/gymmo/bot/internal/monitor"
	"github.com/gymmo/bot/internal/risk"
	"github.com/gymmo/bot/internal/signals"
)

// --- configuration ---

const (
	marketID     = "will-fed-cut-march" // contract being traded
	trueProb     = 0.65                 // hidden "true" probability (mock only)
	tickInterval = 500 * time.Millisecond
	bankroll     = 10_000.0

	// Engine parameters
	nParticles  = 5_000
	priorProb   = 0.50  // starting belief (market opening price)
	processVol  = 0.03  // how fast the true prob moves per tick (logit space)
	obsNoise    = 0.03  // market price noise around true prob

	// Copula parameters
	copulaNU = 4.0 // degrees of freedom for Student-t copula (lower = heavier tails)

	// Signal parameters
	minEdge    = 0.02 // 2 cents minimum edge to trade
	maxCIWidth = 0.35 // suppress signal if 95% CI is wider than this

	// Reporting
	reportEvery = 5 * time.Second
	driftWindow = 20 // predictions in rolling Brier window
	driftThresh = 0.05
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// -------------------------------------------------------------------------
	// Layer 1: Data ingestion
	// Replace mock.New with a real exchange implementation for production.
	// -------------------------------------------------------------------------
	exch := mock.New(trueProb, processVol, tickInterval)
	feed, err := exch.Subscribe(ctx, marketID)
	if err != nil {
		slog.Error("failed to subscribe to feed", "err", err)
		os.Exit(1)
	}
	slog.Info("subscribed to market feed",
		"exchange", exch.Name(),
		"market", marketID,
		"trueProb", trueProb,
	)

	// -------------------------------------------------------------------------
	// Layer 2: Probability engine
	// -------------------------------------------------------------------------
	pf := engine.NewParticleFilter(nParticles, priorProb, processVol, obsNoise)
	mc := engine.NewMCEngine(engine.DefaultMCConfig())
	ens := engine.NewEnsemble(map[string]float64{
		"particle": 0.60, // particle filter: real-time, data-driven
		"mc":       0.40, // Monte Carlo: model-based prior
	})

	// -------------------------------------------------------------------------
	// Layer 3: Dependency modelling (single contract → trivial correlation matrix)
	// Scale to N contracts by expanding corrMatrix and probs below.
	// -------------------------------------------------------------------------
	corrMatrix := [][]float64{{1.0}}

	// -------------------------------------------------------------------------
	// Layer 4: Risk management
	// -------------------------------------------------------------------------
	riskMgr := risk.NewManager(bankroll, risk.DefaultConfig())

	// -------------------------------------------------------------------------
	// Signal generation
	// -------------------------------------------------------------------------
	sigGen := signals.NewGenerator(minEdge, maxCIWidth)

	// -------------------------------------------------------------------------
	// Layer 4 (cont.): Paper execution
	// -------------------------------------------------------------------------
	trader := execution.NewPaperTrader(bankroll)

	// -------------------------------------------------------------------------
	// Layer 5: Monitoring
	// -------------------------------------------------------------------------
	mon := monitor.New()

	// -------------------------------------------------------------------------
	// Main event loop
	// -------------------------------------------------------------------------
	reportTicker := time.NewTicker(reportEvery)
	defer reportTicker.Stop()

	var lastPrice float64 = priorProb

	slog.Info("bot started", "bankroll", bankroll, "minEdge", minEdge)

	for {
		select {
		case <-ctx.Done():
			shutdown(trader, mon, lastPrice, marketID)
			return

		case <-reportTicker.C:
			printStatus(trader, mon, pf, lastPrice, marketID, riskMgr)

		case tick, ok := <-feed:
			if !ok {
				slog.Info("feed closed")
				shutdown(trader, mon, lastPrice, marketID)
				return
			}

			lastPrice = tick.Price

			// --- Layer 2a: Particle filter update ---
			pf.Update(tick.Price)
			pfEst := pf.Estimate()
			ciLo, ciHi := pf.CredibleInterval(0.05)

			// --- Layer 2b: Monte Carlo estimate ---
			// We use the CI width as a volatility proxy for the GBM model.
			// In production: replace sigma with realised vol of the price series.
			sigma := (ciHi - ciLo) + 0.05
			mcResult := mc.SimulateBinaryContract(
				tick.Price,  // S0: current contract price
				tick.Price,  // K:  threshold = current price (P(>current) ≈ 0.5 baseline)
				0.0,         // mu: prediction markets are martingales
				sigma,       // sigma: uncertainty proxy
				1.0/365,     // T: 1-day horizon
			)

			// --- Layer 2c: Ensemble ---
			modelProb := ens.Estimate(map[string]float64{
				"particle": pfEst,
				"mc":       mcResult.Probability,
			})

			// Record prediction for Brier score tracking.
			mon.RecordPrediction(modelProb)

			// --- Layer 3: Tail risk via copula ---
			// Single contract here; extend probs slice for a portfolio.
			probs := []float64{modelProb}
			copulaResult := copula.SimulateStudentT(probs, corrMatrix, copulaNU, 10_000)
			tailRisk := 1 - copulaResult.PSweepAll // P(contract does NOT resolve YES)

			// --- Generate signal ---
			sig := sigGen.Generate(marketID, modelProb, tick.Price, ciLo, ciHi)
			if sig.Direction == signals.Hold {
				continue
			}

			// --- Layer 4: Risk checks ---
			if !riskMgr.CheckDrawdown() {
				slog.Warn("drawdown limit hit — no new positions",
					"drawdown", fmt.Sprintf("%.1f%%", riskMgr.Drawdown()*100))
				continue
			}
			if !riskMgr.HasMinEdge(modelProb, tick.Price) {
				continue
			}
			if tailRisk > 0.70 {
				// Suppress signal: copula says downside tail risk is too high.
				slog.Debug("tail risk too high — skipping", "tailRisk", tailRisk)
				continue
			}

			posSize := riskMgr.PositionFraction(modelProb, tick.Price, sig.Direction == signals.Buy)
			if posSize <= 0 {
				continue
			}

			// --- Execute paper trade ---
			fill, err := trader.Execute(marketID, sig.ExchangeSide(), posSize, tick.Price)
			if err != nil {
				slog.Warn("paper trade failed", "err", err)
				continue
			}

			slog.Info("trade executed",
				"side", sideStr(sig.Direction),
				"price", fmt.Sprintf("%.4f", fill.Price),
				"shares", fmt.Sprintf("%.2f", fill.Shares),
				"notional", fmt.Sprintf("$%.2f", fill.Notional),
				"edge", fmt.Sprintf("%.4f", sig.Edge),
				"model", fmt.Sprintf("%.4f", modelProb),
				"pf", fmt.Sprintf("%.4f", pfEst),
				"ci", fmt.Sprintf("[%.3f, %.3f]", ciLo, ciHi),
				"tailRisk", fmt.Sprintf("%.4f", tailRisk),
			)

			// --- Layer 5: Record P&L ---
			unrealised := trader.UnrealizedPnL(map[string]float64{marketID: tick.Price})
			mon.RecordPnL(unrealised)

			// Drift check.
			if mon.IsDrifting(driftWindow, driftThresh) {
				slog.Warn("model drift detected — review calibration",
					"recentBrier", fmt.Sprintf("%.4f", mon.RecentBrierScore(driftWindow)))
			}
		}
	}
}

// printStatus logs a periodic status report.
func printStatus(
	trader *execution.PaperTrader,
	mon *monitor.Monitor,
	pf *engine.ParticleFilter,
	lastPrice float64,
	marketID string,
	riskMgr *risk.Manager,
) {
	unrealised := trader.UnrealizedPnL(map[string]float64{marketID: lastPrice})
	slog.Info("status",
		"bankroll", fmt.Sprintf("$%.2f", trader.Bankroll()),
		"unrealised", fmt.Sprintf("$%.2f", unrealised),
		"drawdown", fmt.Sprintf("%.1f%%", riskMgr.Drawdown()*100),
		"brier", brierStr(mon.BrierScore()),
		"pfEstimate", fmt.Sprintf("%.4f", pf.Estimate()),
		"marketPrice", fmt.Sprintf("%.4f", lastPrice),
		"fills", len(trader.Fills()),
	)
}

// shutdown prints the final report before exiting.
func shutdown(trader *execution.PaperTrader, mon *monitor.Monitor, lastPrice float64, marketID string) {
	slog.Info("shutting down…")
	mon.Report()
	unrealised := trader.UnrealizedPnL(map[string]float64{marketID: lastPrice})
	slog.Info("final state",
		"bankroll", fmt.Sprintf("$%.2f", trader.Bankroll()),
		"unrealised", fmt.Sprintf("$%.2f", unrealised),
		"fills", len(trader.Fills()),
	)
}

func sideStr(d signals.Direction) string {
	if d == signals.Buy {
		return "BUY"
	}
	return "SELL"
}

func brierStr(b float64) string {
	if b != b { // NaN check
		return "N/A"
	}
	return fmt.Sprintf("%.4f", b)
}
