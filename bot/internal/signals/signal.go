// Package signals converts model probability estimates into actionable
// trading signals with edge and confidence metadata.
package signals

import "github.com/gymmo/bot/internal/exchange"

// Direction is the recommended trading action.
type Direction int

const (
	Hold Direction = 0
	Buy  Direction = 1  // model thinks YES is underpriced
	Sell Direction = -1 // model thinks YES is overpriced
)

// Signal captures everything needed to make a trade decision.
type Signal struct {
	MarketID   string
	Direction  Direction
	Edge       float64 // modelProb - marketPrice (signed)
	ModelProb  float64 // ensemble probability estimate
	MarketPrice float64
	// CIWidth is the 95% credible interval width from the particle filter.
	// Narrower = more confident estimate.
	CIWidth float64
}

// ExchangeSide converts the signal direction to an exchange.Side.
// Callers should check Direction != Hold before calling this.
func (s Signal) ExchangeSide() exchange.Side {
	if s.Direction == Buy {
		return exchange.Buy
	}
	return exchange.Sell
}

// Generator produces trading signals from model output.
type Generator struct {
	minEdge       float64 // minimum |edge| to generate a non-Hold signal
	maxCIWidth    float64 // suppress signal if CI is too wide (low confidence)
}

// NewGenerator creates a signal generator.
//
//	minEdge    – minimum edge required to trade (e.g. 0.02 = 2 cents)
//	maxCIWidth – maximum 95% CI width to trust the estimate (e.g. 0.30)
func NewGenerator(minEdge, maxCIWidth float64) *Generator {
	return &Generator{minEdge: minEdge, maxCIWidth: maxCIWidth}
}

// Generate produces a Signal from the ensemble probability and current market state.
//
//	modelProb  – ensemble probability estimate
//	marketPrice – current mid-market price
//	ciLow, ciHigh – 95% credible interval from the particle filter
func (g *Generator) Generate(
	marketID string,
	modelProb, marketPrice float64,
	ciLow, ciHigh float64,
) Signal {
	edge := modelProb - marketPrice
	ciWidth := ciHigh - ciLow

	dir := Hold
	if ciWidth <= g.maxCIWidth {
		switch {
		case edge > g.minEdge:
			dir = Buy
		case edge < -g.minEdge:
			dir = Sell
		}
	}

	return Signal{
		MarketID:    marketID,
		Direction:   dir,
		Edge:        edge,
		ModelProb:   modelProb,
		MarketPrice: marketPrice,
		CIWidth:     ciWidth,
	}
}
