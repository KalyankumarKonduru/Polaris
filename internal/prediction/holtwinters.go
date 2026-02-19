package prediction

import (
	"context"
	"fmt"
	"math"
	"time"
)

// Default Holt-Winters parameters.
const (
	DefaultAlpha        = 0.3
	DefaultBeta         = 0.1
	DefaultGamma        = 0.1
	DefaultSeasonLength = 24 * time.Hour

	// gridStep controls the resolution of the grid search over [0,1].
	gridStep = 0.1
	// minObservationsMultiple is the minimum number of complete seasons
	// required before grid search optimisation is attempted.
	minObservationsMultiple = 2
)

// HoltWintersConfig holds tunable parameters for the Holt-Winters predictor.
type HoltWintersConfig struct {
	// Alpha is the level smoothing factor (0,1).
	Alpha float64
	// Beta is the trend smoothing factor (0,1).
	Beta float64
	// Gamma is the seasonal smoothing factor (0,1).
	Gamma float64
	// SeasonLength is the duration of one complete seasonal cycle.
	SeasonLength time.Duration
	// OptimizeParams enables grid search optimisation of alpha, beta, gamma
	// against historical data. When false the supplied (or default) values
	// are used directly.
	OptimizeParams bool
}

// HoltWinters implements Predictor using triple exponential smoothing with an
// additive seasonal model.
type HoltWinters struct {
	store  ObservationStore
	config HoltWintersConfig
}

var _ Predictor = (*HoltWinters)(nil)

// NewHoltWinters creates a Holt-Winters predictor backed by the given store.
// If cfg is nil, sensible defaults are used.
func NewHoltWinters(store ObservationStore, cfg *HoltWintersConfig) *HoltWinters {
	c := HoltWintersConfig{
		Alpha:          DefaultAlpha,
		Beta:           DefaultBeta,
		Gamma:          DefaultGamma,
		SeasonLength:   DefaultSeasonLength,
		OptimizeParams: true,
	}
	if cfg != nil {
		if cfg.Alpha > 0 && cfg.Alpha < 1 {
			c.Alpha = cfg.Alpha
		}
		if cfg.Beta > 0 && cfg.Beta < 1 {
			c.Beta = cfg.Beta
		}
		if cfg.Gamma > 0 && cfg.Gamma < 1 {
			c.Gamma = cfg.Gamma
		}
		if cfg.SeasonLength > 0 {
			c.SeasonLength = cfg.SeasonLength
		}
		c.OptimizeParams = cfg.OptimizeParams
	}
	return &HoltWinters{
		store:  store,
		config: c,
	}
}

// RecordObservation stores an observed metric value for a deployment.
func (hw *HoltWinters) RecordObservation(ctx context.Context, deploymentKey string, value float64) error {
	obs := Observation{
		Timestamp: time.Now().UTC(),
		Value:     value,
	}
	if err := hw.store.Store(ctx, deploymentKey, obs); err != nil {
		return fmt.Errorf("recording observation: %w", err)
	}
	return nil
}

// Predict forecasts the metric value at now + horizon for the given deployment.
// It loads historical observations spanning at least two full seasons, fits the
// additive Holt-Winters model (optionally optimising parameters via grid
// search), and extrapolates forward.
func (hw *HoltWinters) Predict(ctx context.Context, deploymentKey string, horizon time.Duration) (float64, error) {
	now := time.Now().UTC()
	seasonLen := hw.config.SeasonLength

	// We need at least two full seasons of history for meaningful
	// seasonality estimation plus some extra for initialisation.
	lookback := seasonLen * minObservationsMultiple
	if lookback < 2*seasonLen {
		lookback = 2 * seasonLen
	}

	observations, err := hw.store.Load(ctx, deploymentKey, now.Add(-lookback), now)
	if err != nil {
		return 0, fmt.Errorf("loading observations: %w", err)
	}

	if len(observations) < 2 {
		return 0, fmt.Errorf("insufficient observations (%d): need at least 2", len(observations))
	}

	// Resample observations into uniform buckets. Aim for ~12 buckets per
	// season, but never create buckets finer than the actual data resolution
	// to avoid filling most buckets via interpolation.
	bucketWidth := seasonLen / 12
	if bucketWidth <= 0 {
		bucketWidth = time.Second
	}
	if len(observations) >= 2 {
		avgInterval := observations[len(observations)-1].Timestamp.Sub(observations[0].Timestamp) / time.Duration(len(observations)-1)
		if avgInterval > bucketWidth {
			bucketWidth = avgInterval
		}
	}
	from := now.Add(-lookback)
	series := resample(observations, bucketWidth, from, now)

	// Trim trailing buckets beyond the last actual observation to avoid
	// distorting the model with forward-filled values.
	if len(observations) > 0 {
		lastIdx := int(observations[len(observations)-1].Timestamp.Sub(from)/bucketWidth) + 1
		if lastIdx > 0 && lastIdx < len(series) {
			series = series[:lastIdx]
		}
	}

	if len(series) < 4 {
		return 0, fmt.Errorf("resampled series too short (%d points)", len(series))
	}

	seasonPeriod := int(seasonLen / bucketWidth)
	if seasonPeriod < 2 {
		seasonPeriod = 2
	}

	// Choose parameters — optionally optimise.
	alpha, beta, gamma := hw.config.Alpha, hw.config.Beta, hw.config.Gamma
	if hw.config.OptimizeParams && len(series) >= seasonPeriod*minObservationsMultiple {
		alpha, beta, gamma = gridSearch(series, seasonPeriod)
	}

	// Number of steps to forecast into the future.
	stepsAhead := int(math.Ceil(float64(horizon) / float64(bucketWidth)))
	if stepsAhead < 1 {
		stepsAhead = 1
	}

	forecast, err := holtWintersForecast(series, seasonPeriod, alpha, beta, gamma, stepsAhead)
	if err != nil {
		return 0, fmt.Errorf("holt-winters forecast: %w", err)
	}
	return forecast, nil
}

// --------------------------------------------------------------------------
// Core Holt-Winters additive model
// --------------------------------------------------------------------------

// hwState holds the intermediate state of the Holt-Winters model.
type hwState struct {
	level    float64
	trend    float64
	seasonal []float64 // length = seasonPeriod
}

// initHW initialises the model from the first complete season of data.
// series must contain at least seasonPeriod elements.
func initHW(series []float64, L int) hwState {
	// Initial level: mean of the first season.
	var sum float64
	for i := 0; i < L; i++ {
		sum += series[i]
	}
	level := sum / float64(L)

	// Initial trend: average slope across complete seasons we have.
	nSeasons := len(series) / L
	var trend float64
	if nSeasons >= 2 {
		var trendSum float64
		for i := 0; i < L; i++ {
			trendSum += (series[L+i] - series[i]) / float64(L)
		}
		trend = trendSum / float64(L)
	}

	// Initial seasonal components: deviation from the level in the first
	// season.
	seasonal := make([]float64, L)
	for i := 0; i < L; i++ {
		seasonal[i] = series[i] - level
	}

	return hwState{level: level, trend: trend, seasonal: seasonal}
}

// fitHW runs the additive Holt-Winters recurrence over the series and returns
// the final state. fitted (if non-nil) receives one-step-ahead fitted values
// aligned with the input series.
func fitHW(series []float64, L int, alpha, beta, gamma float64, fitted []float64) hwState {
	st := initHW(series, L)

	for t := L; t < len(series); t++ {
		y := series[t]
		seasonIdx := t % L

		prevLevel := st.level
		prevTrend := st.trend
		prevSeasonal := st.seasonal[seasonIdx]

		// Level update.
		st.level = alpha*(y-prevSeasonal) + (1-alpha)*(prevLevel+prevTrend)
		// Trend update.
		st.trend = beta*(st.level-prevLevel) + (1-beta)*prevTrend
		// Seasonal update.
		st.seasonal[seasonIdx] = gamma*(y-st.level) + (1-gamma)*prevSeasonal

		if fitted != nil && t < len(fitted) {
			fitted[t] = prevLevel + prevTrend + prevSeasonal
		}
	}

	return st
}

// holtWintersForecast fits the model and returns the value m steps ahead.
func holtWintersForecast(series []float64, L int, alpha, beta, gamma float64, m int) (float64, error) {
	if len(series) < L {
		return 0, fmt.Errorf("series length %d shorter than season period %d", len(series), L)
	}

	st := fitHW(series, L, alpha, beta, gamma, nil)

	// Forecast m steps ahead.
	seasonIdx := (len(series) + m - 1) % L
	forecast := st.level + float64(m)*st.trend + st.seasonal[seasonIdx]
	return forecast, nil
}

// --------------------------------------------------------------------------
// Grid search optimisation
// --------------------------------------------------------------------------

// mape computes the Mean Absolute Percentage Error between fitted and actual
// values, skipping zero actuals to avoid division by zero.
func mape(actual, fitted []float64, start int) float64 {
	if len(actual) != len(fitted) {
		return math.Inf(1)
	}
	var sum float64
	var n int
	for i := start; i < len(actual); i++ {
		if actual[i] == 0 {
			continue
		}
		sum += math.Abs((actual[i] - fitted[i]) / actual[i])
		n++
	}
	if n == 0 {
		return math.Inf(1)
	}
	return sum / float64(n) * 100
}

// gridSearch performs a coarse grid search over alpha, beta, gamma in (0,1) to
// minimise the MAPE on the provided series.
func gridSearch(series []float64, L int) (bestAlpha, bestBeta, bestGamma float64) {
	bestAlpha, bestBeta, bestGamma = DefaultAlpha, DefaultBeta, DefaultGamma
	bestMAPE := math.Inf(1)

	fitted := make([]float64, len(series))

	for a := gridStep; a < 1.0; a += gridStep {
		for b := gridStep; b < 1.0; b += gridStep {
			for g := gridStep; g < 1.0; g += gridStep {
				// Zero fitted buffer.
				for i := range fitted {
					fitted[i] = 0
				}

				fitHW(series, L, a, b, g, fitted)
				m := mape(series, fitted, L)

				if m < bestMAPE {
					bestMAPE = m
					bestAlpha = a
					bestBeta = b
					bestGamma = g
				}
			}
		}
	}

	return bestAlpha, bestBeta, bestGamma
}

// --------------------------------------------------------------------------
// Resampling helper
// --------------------------------------------------------------------------

// resample converts irregularly spaced observations into a uniform time series
// by averaging values that fall into each bucket. Empty buckets are filled by
// linear interpolation between their neighbours.
func resample(obs []Observation, bucketWidth time.Duration, from, to time.Time) []float64 {
	nBuckets := int(to.Sub(from) / bucketWidth)
	if nBuckets <= 0 {
		return nil
	}

	sums := make([]float64, nBuckets)
	counts := make([]int, nBuckets)

	for _, o := range obs {
		idx := int(o.Timestamp.Sub(from) / bucketWidth)
		if idx < 0 || idx >= nBuckets {
			continue
		}
		sums[idx] += o.Value
		counts[idx]++
	}

	series := make([]float64, nBuckets)
	for i := range series {
		if counts[i] > 0 {
			series[i] = sums[i] / float64(counts[i])
		}
	}

	// Fill gaps via linear interpolation.
	fillGaps(series, counts)

	return series
}

// fillGaps performs linear interpolation for any bucket with count==0, using
// the nearest populated buckets on each side.
func fillGaps(series []float64, counts []int) {
	n := len(series)
	if n == 0 {
		return
	}

	// Forward-fill: find the last valid value and its index.
	lastValid := -1
	for i := 0; i < n; i++ {
		if counts[i] > 0 {
			if lastValid >= 0 && i-lastValid > 1 {
				// Interpolate between lastValid and i.
				gap := float64(i - lastValid)
				for j := lastValid + 1; j < i; j++ {
					t := float64(j-lastValid) / gap
					series[j] = series[lastValid]*(1-t) + series[i]*t
				}
			}
			lastValid = i
		}
	}

	// Fill leading gap: use the first valid value.
	first := -1
	for i := 0; i < n; i++ {
		if counts[i] > 0 {
			first = i
			break
		}
	}
	if first > 0 {
		for i := 0; i < first; i++ {
			series[i] = series[first]
		}
	}

	// Fill trailing gap: use the last valid value.
	if lastValid >= 0 && lastValid < n-1 {
		for i := lastValid + 1; i < n; i++ {
			series[i] = series[lastValid]
		}
	}
}
