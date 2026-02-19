package simulator

import (
	"math"
	"math/rand/v2"
)

// Pattern identifies a traffic generation pattern.
type Pattern string

const (
	PatternDaily   Pattern = "daily"
	PatternSpike   Pattern = "spike"
	PatternRamp    Pattern = "ramp"
	PatternWeekend Pattern = "weekend"
)

// Generator produces synthetic metric values based on a pattern.
type Generator struct {
	pattern   Pattern
	baseLoad  float64
	peakLoad  float64
	noiseAmp  float64
	rng       *rand.Rand
}

// NewGenerator creates a traffic pattern generator.
// baseLoad is the minimum load, peakLoad is the maximum load.
func NewGenerator(pattern Pattern, baseLoad, peakLoad float64) *Generator {
	return &Generator{
		pattern:  pattern,
		baseLoad: baseLoad,
		peakLoad: peakLoad,
		noiseAmp: (peakLoad - baseLoad) * 0.05,
		rng:      rand.New(rand.NewPCG(42, 0)),
	}
}

// Value returns the synthetic metric value for the given simulated hour (0-23.999)
// and day of week (0=Sunday, 6=Saturday).
func (g *Generator) Value(hour float64, dayOfWeek int) float64 {
	var v float64
	switch g.pattern {
	case PatternDaily:
		v = g.daily(hour)
	case PatternSpike:
		v = g.spike(hour)
	case PatternRamp:
		v = g.ramp(hour)
	case PatternWeekend:
		v = g.weekend(hour, dayOfWeek)
	default:
		v = g.daily(hour)
	}
	// Add noise
	v += g.rng.Float64()*2*g.noiseAmp - g.noiseAmp
	return math.Max(g.baseLoad, math.Min(g.peakLoad, v))
}

// daily produces a sine wave peaking at 14:00 (2 PM) and bottoming at 04:00.
func (g *Generator) daily(hour float64) float64 {
	// Sine wave: peak at 14:00, trough at 02:00
	rad := (hour - 14.0) * math.Pi / 12.0
	normalized := (1.0 + math.Cos(rad)) / 2.0
	return g.baseLoad + (g.peakLoad-g.baseLoad)*normalized
}

// spike produces a daily pattern with random sharp spikes.
func (g *Generator) spike(hour float64) float64 {
	base := g.daily(hour)
	// 5% chance of a spike per sample
	if g.rng.Float64() < 0.05 {
		spike := (g.peakLoad - g.baseLoad) * (0.3 + g.rng.Float64()*0.7)
		return math.Min(g.peakLoad, base+spike)
	}
	return base
}

// ramp produces a steady increase over 24 hours.
func (g *Generator) ramp(hour float64) float64 {
	progress := hour / 24.0
	return g.baseLoad + (g.peakLoad-g.baseLoad)*progress
}

// weekend produces lower traffic on Saturday/Sunday.
func (g *Generator) weekend(hour float64, dayOfWeek int) float64 {
	base := g.daily(hour)
	if dayOfWeek == 0 || dayOfWeek == 6 {
		// Weekend: 40% of normal traffic
		return g.baseLoad + (base-g.baseLoad)*0.4
	}
	return base
}
