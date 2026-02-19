package prediction

import (
	"context"
	"fmt"
	"math"
	"sync"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// In-memory ObservationStore mock
// ---------------------------------------------------------------------------

// memoryStore implements ObservationStore in-memory for testing.
type memoryStore struct {
	mu   sync.Mutex
	data map[string][]Observation
}

func newMemoryStore() *memoryStore {
	return &memoryStore{data: make(map[string][]Observation)}
}

func (s *memoryStore) Store(_ context.Context, deploymentKey string, obs Observation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[deploymentKey] = append(s.data[deploymentKey], obs)
	return nil
}

func (s *memoryStore) Load(_ context.Context, deploymentKey string, from, to time.Time) ([]Observation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var result []Observation
	for _, obs := range s.data[deploymentKey] {
		if !obs.Timestamp.Before(from) && obs.Timestamp.Before(to) {
			result = append(result, obs)
		}
	}
	return result, nil
}

// failingStore always returns errors for testing error paths.
type failingStore struct{}

func (s *failingStore) Store(_ context.Context, _ string, _ Observation) error {
	return fmt.Errorf("store unavailable")
}

func (s *failingStore) Load(_ context.Context, _ string, _, _ time.Time) ([]Observation, error) {
	return nil, fmt.Errorf("store unavailable")
}

// ---------------------------------------------------------------------------
// Helper: generate synthetic seasonal data
// ---------------------------------------------------------------------------

// generateSineWave creates observations with a sine wave pattern.
// baseline is the center value, amplitude is the peak deviation,
// period is the duration of one full cycle, step is the time between observations,
// and totalDuration is how long the series spans.
func generateSineWave(baseline, amplitude float64, period, step, totalDuration time.Duration, startTime time.Time) []Observation {
	var obs []Observation
	for t := time.Duration(0); t < totalDuration; t += step {
		ts := startTime.Add(t)
		phase := 2 * math.Pi * float64(t) / float64(period)
		value := baseline + amplitude*math.Sin(phase)
		obs = append(obs, Observation{
			Timestamp: ts,
			Value:     value,
		})
	}
	return obs
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestHoltWinters_PredictWithSyntheticSeasonalData(t *testing.T) {
	// Create a sine wave with a 1-hour "season" for fast testing.
	// baseline=100, amplitude=30, so values oscillate between 70 and 130.
	// We generate 3 complete seasons (3 hours) of data at 1-minute resolution.
	seasonLength := time.Hour
	step := time.Minute
	totalDuration := 3 * seasonLength
	startTime := time.Now().UTC().Add(-totalDuration)

	observations := generateSineWave(100, 30, seasonLength, step, totalDuration, startTime)

	store := newMemoryStore()
	ctx := context.Background()

	// Populate the store.
	for _, obs := range observations {
		store.mu.Lock()
		store.data["test/deploy"] = append(store.data["test/deploy"], obs)
		store.mu.Unlock()
	}

	hw := NewHoltWinters(store, &HoltWintersConfig{
		Alpha:          0.3,
		Beta:           0.1,
		Gamma:          0.3,
		SeasonLength:   seasonLength,
		OptimizeParams: false, // Use fixed params for determinism.
	})

	// Predict 30 minutes ahead (half a season).
	predicted, err := hw.Predict(ctx, "test/deploy", 30*time.Minute)
	if err != nil {
		t.Fatalf("Predict() error: %v", err)
	}

	// At half a season ahead from the end of the series, the sine wave
	// should be near the opposite phase. We check the prediction is within
	// a reasonable band of the baseline (100) +/- amplitude (30) plus some
	// tolerance for model error.
	if predicted < 40 || predicted > 160 {
		t.Errorf("predicted value %f is outside reasonable range [40, 160]", predicted)
	}

	t.Logf("Predicted value 30min ahead: %f", predicted)
}

func TestHoltWinters_PredictionAccuracyWithKnownData(t *testing.T) {
	// Create a simple repeating pattern: [10, 20, 30, 20] repeated across
	// multiple "seasons" of length 4 buckets. Use a 4-second season with
	// 1-second step for simplicity.
	seasonLength := 4 * time.Second
	step := time.Second
	nSeasons := 5
	totalDuration := time.Duration(nSeasons) * seasonLength
	startTime := time.Now().UTC().Add(-totalDuration)

	pattern := []float64{10, 20, 30, 20}
	var observations []Observation
	for i := 0; i < nSeasons*4; i++ {
		ts := startTime.Add(time.Duration(i) * step)
		observations = append(observations, Observation{
			Timestamp: ts,
			Value:     pattern[i%4],
		})
	}

	store := newMemoryStore()
	store.data["test/deploy"] = observations

	hw := NewHoltWinters(store, &HoltWintersConfig{
		Alpha:          0.3,
		Beta:           0.05,
		Gamma:          0.3,
		SeasonLength:   seasonLength,
		OptimizeParams: false,
	})

	ctx := context.Background()

	// Predict 1 step ahead. The next value in the pattern after the last
	// observation (index 19, value 20) should be index 0 in the pattern = 10.
	predicted, err := hw.Predict(ctx, "test/deploy", step)
	if err != nil {
		t.Fatalf("Predict() error: %v", err)
	}

	// With a clean repeating pattern, the prediction should be reasonably
	// close to 10 (the next value). Allow generous tolerance since Holt-Winters
	// with fixed params may not perfectly reproduce the pattern.
	expectedNext := 10.0
	mapeErr := math.Abs(predicted-expectedNext) / expectedNext * 100
	t.Logf("Predicted: %f, Expected: %f, MAPE: %.1f%%", predicted, expectedNext, mapeErr)

	// Accept within 50% MAPE for this simple test.
	if mapeErr > 50 {
		t.Errorf("prediction MAPE %.1f%% exceeds 50%% threshold", mapeErr)
	}
}

func TestHoltWinters_InsufficientData(t *testing.T) {
	tests := []struct {
		name     string
		numObs   int
		wantErr  bool
	}{
		{
			name:    "zero observations",
			numObs:  0,
			wantErr: true,
		},
		{
			name:    "one observation",
			numObs:  1,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := newMemoryStore()
			now := time.Now().UTC()

			// Add the specified number of observations.
			for i := 0; i < tt.numObs; i++ {
				store.data["test/deploy"] = append(store.data["test/deploy"], Observation{
					Timestamp: now.Add(-time.Duration(tt.numObs-i) * time.Minute),
					Value:     float64(i + 1),
				})
			}

			hw := NewHoltWinters(store, &HoltWintersConfig{
				SeasonLength:   time.Hour,
				OptimizeParams: false,
			})

			_, err := hw.Predict(context.Background(), "test/deploy", 10*time.Minute)
			if tt.wantErr && err == nil {
				t.Error("expected error for insufficient data, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestHoltWinters_RecordObservation(t *testing.T) {
	store := newMemoryStore()
	hw := NewHoltWinters(store, nil)

	ctx := context.Background()
	key := "default/my-app"

	// Record several observations.
	values := []float64{10.0, 20.0, 30.0, 40.0, 50.0}
	for _, v := range values {
		if err := hw.RecordObservation(ctx, key, v); err != nil {
			t.Fatalf("RecordObservation(%f) error: %v", v, err)
		}
	}

	// Verify the store has all observations.
	store.mu.Lock()
	stored := store.data[key]
	store.mu.Unlock()

	if len(stored) != len(values) {
		t.Fatalf("stored %d observations, want %d", len(stored), len(values))
	}

	for i, obs := range stored {
		if obs.Value != values[i] {
			t.Errorf("stored[%d].Value = %f, want %f", i, obs.Value, values[i])
		}
		if obs.Timestamp.IsZero() {
			t.Errorf("stored[%d].Timestamp is zero", i)
		}
	}
}

func TestHoltWinters_RecordObservation_StoreError(t *testing.T) {
	store := &failingStore{}
	hw := NewHoltWinters(store, nil)

	err := hw.RecordObservation(context.Background(), "test/deploy", 42.0)
	if err == nil {
		t.Fatal("expected error from failing store, got nil")
	}
}

func TestHoltWinters_Predict_StoreLoadError(t *testing.T) {
	store := &failingStore{}
	hw := NewHoltWinters(store, &HoltWintersConfig{
		SeasonLength:   time.Hour,
		OptimizeParams: false,
	})

	_, err := hw.Predict(context.Background(), "test/deploy", 10*time.Minute)
	if err == nil {
		t.Fatal("expected error from failing store, got nil")
	}
}

// ---------------------------------------------------------------------------
// Core algorithm unit tests
// ---------------------------------------------------------------------------

func TestInitHW(t *testing.T) {
	// Simple 4-element season: [10, 20, 30, 40]
	series := []float64{10, 20, 30, 40}
	st := initHW(series, 4)

	// Level should be the mean: (10+20+30+40)/4 = 25
	if math.Abs(st.level-25.0) > 0.001 {
		t.Errorf("level = %f, want 25.0", st.level)
	}

	// With only 1 season, trend should be 0.
	if math.Abs(st.trend) > 0.001 {
		t.Errorf("trend = %f, want 0.0", st.trend)
	}

	// Seasonal components: deviation from mean.
	expectedSeasonal := []float64{-15, -5, 5, 15}
	for i, s := range st.seasonal {
		if math.Abs(s-expectedSeasonal[i]) > 0.001 {
			t.Errorf("seasonal[%d] = %f, want %f", i, s, expectedSeasonal[i])
		}
	}
}

func TestInitHW_TwoSeasons(t *testing.T) {
	// Two seasons of 4 elements each, with an upward trend.
	series := []float64{10, 20, 30, 40, 15, 25, 35, 45}
	st := initHW(series, 4)

	// Level = mean of first season = 25
	if math.Abs(st.level-25.0) > 0.001 {
		t.Errorf("level = %f, want 25.0", st.level)
	}

	// Trend: average of (series[L+i] - series[i]) / L for i in 0..L-1
	// = ((15-10)/4 + (25-20)/4 + (35-30)/4 + (45-40)/4) / 4
	// = (1.25 + 1.25 + 1.25 + 1.25) / 4 = 1.25
	if math.Abs(st.trend-1.25) > 0.001 {
		t.Errorf("trend = %f, want 1.25", st.trend)
	}
}

func TestHoltWintersForecast_ConstantSeries(t *testing.T) {
	// A constant series should forecast the same constant value.
	n := 24
	series := make([]float64, n)
	for i := range series {
		series[i] = 50.0
	}

	forecast, err := holtWintersForecast(series, 12, 0.3, 0.1, 0.1, 1)
	if err != nil {
		t.Fatalf("holtWintersForecast() error: %v", err)
	}

	if math.Abs(forecast-50.0) > 1.0 {
		t.Errorf("forecast = %f, want ~50.0 for constant series", forecast)
	}
}

func TestHoltWintersForecast_SeriesTooShort(t *testing.T) {
	series := []float64{1, 2, 3}
	_, err := holtWintersForecast(series, 4, 0.3, 0.1, 0.1, 1)
	if err == nil {
		t.Error("expected error when series is shorter than season period")
	}
}

func TestMAPE(t *testing.T) {
	actual := []float64{100, 200, 300}
	fitted := []float64{110, 190, 270}

	// MAPE = mean(|100-110|/100, |200-190|/200, |300-270|/300) * 100
	//      = mean(0.1, 0.05, 0.1) * 100
	//      = 0.0833... * 100
	//      = 8.33...
	m := mape(actual, fitted, 0)
	expected := (0.1 + 0.05 + 0.1) / 3.0 * 100
	if math.Abs(m-expected) > 0.01 {
		t.Errorf("mape() = %f, want %f", m, expected)
	}
}

func TestMAPE_SkipsZeroActuals(t *testing.T) {
	actual := []float64{0, 100, 200}
	fitted := []float64{10, 110, 190}

	// Only indices 1 and 2 count:
	// |100-110|/100 = 0.1, |200-190|/200 = 0.05
	// mean = 0.075 * 100 = 7.5
	m := mape(actual, fitted, 0)
	expected := (0.1 + 0.05) / 2.0 * 100
	if math.Abs(m-expected) > 0.01 {
		t.Errorf("mape() = %f, want %f", m, expected)
	}
}

func TestMAPE_AllZeroActuals(t *testing.T) {
	actual := []float64{0, 0, 0}
	fitted := []float64{1, 2, 3}

	m := mape(actual, fitted, 0)
	if !math.IsInf(m, 1) {
		t.Errorf("mape() = %f, want +Inf when all actuals are zero", m)
	}
}

func TestResample_UniformData(t *testing.T) {
	now := time.Now().UTC()
	from := now.Add(-4 * time.Hour)

	obs := []Observation{
		{Timestamp: from.Add(0 * time.Hour), Value: 10},
		{Timestamp: from.Add(1 * time.Hour), Value: 20},
		{Timestamp: from.Add(2 * time.Hour), Value: 30},
		{Timestamp: from.Add(3 * time.Hour), Value: 40},
	}

	series := resample(obs, time.Hour, from, now)
	if len(series) != 4 {
		t.Fatalf("resample() returned %d buckets, want 4", len(series))
	}

	expected := []float64{10, 20, 30, 40}
	for i, v := range series {
		if math.Abs(v-expected[i]) > 0.001 {
			t.Errorf("series[%d] = %f, want %f", i, v, expected[i])
		}
	}
}

func TestNewHoltWinters_Defaults(t *testing.T) {
	store := newMemoryStore()
	hw := NewHoltWinters(store, nil)

	if hw.config.Alpha != DefaultAlpha {
		t.Errorf("Alpha = %f, want %f", hw.config.Alpha, DefaultAlpha)
	}
	if hw.config.Beta != DefaultBeta {
		t.Errorf("Beta = %f, want %f", hw.config.Beta, DefaultBeta)
	}
	if hw.config.Gamma != DefaultGamma {
		t.Errorf("Gamma = %f, want %f", hw.config.Gamma, DefaultGamma)
	}
	if hw.config.SeasonLength != DefaultSeasonLength {
		t.Errorf("SeasonLength = %v, want %v", hw.config.SeasonLength, DefaultSeasonLength)
	}
	if !hw.config.OptimizeParams {
		t.Error("OptimizeParams should default to true")
	}
}

func TestNewHoltWinters_CustomConfig(t *testing.T) {
	store := newMemoryStore()
	hw := NewHoltWinters(store, &HoltWintersConfig{
		Alpha:          0.5,
		Beta:           0.2,
		Gamma:          0.4,
		SeasonLength:   12 * time.Hour,
		OptimizeParams: false,
	})

	if hw.config.Alpha != 0.5 {
		t.Errorf("Alpha = %f, want 0.5", hw.config.Alpha)
	}
	if hw.config.Beta != 0.2 {
		t.Errorf("Beta = %f, want 0.2", hw.config.Beta)
	}
	if hw.config.Gamma != 0.4 {
		t.Errorf("Gamma = %f, want 0.4", hw.config.Gamma)
	}
	if hw.config.SeasonLength != 12*time.Hour {
		t.Errorf("SeasonLength = %v, want 12h", hw.config.SeasonLength)
	}
	if hw.config.OptimizeParams {
		t.Error("OptimizeParams should be false")
	}
}

func TestNewHoltWinters_InvalidParamsUseDefaults(t *testing.T) {
	store := newMemoryStore()
	// Values outside (0,1) should be ignored, keeping defaults.
	hw := NewHoltWinters(store, &HoltWintersConfig{
		Alpha: 0,    // invalid: not > 0
		Beta:  -0.5, // invalid: negative
		Gamma: 1.0,  // invalid: not < 1
	})

	if hw.config.Alpha != DefaultAlpha {
		t.Errorf("Alpha = %f, want default %f", hw.config.Alpha, DefaultAlpha)
	}
	if hw.config.Beta != DefaultBeta {
		t.Errorf("Beta = %f, want default %f", hw.config.Beta, DefaultBeta)
	}
	if hw.config.Gamma != DefaultGamma {
		t.Errorf("Gamma = %f, want default %f", hw.config.Gamma, DefaultGamma)
	}
}
