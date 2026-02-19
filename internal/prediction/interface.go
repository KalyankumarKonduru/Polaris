package prediction

import (
	"context"
	"time"
)

// Predictor forecasts future load using historical observations.
type Predictor interface {
	// Predict returns the forecasted metric value at now + horizon.
	Predict(ctx context.Context, deploymentKey string, horizon time.Duration) (float64, error)
	// RecordObservation stores an observed metric value for future predictions.
	RecordObservation(ctx context.Context, deploymentKey string, value float64) error
}

// Observation represents a single data point in the time series.
type Observation struct {
	Timestamp time.Time
	Value     float64
	Predicted float64
}

// ObservationStore persists time series observations for the prediction engine.
type ObservationStore interface {
	// Store saves an observation.
	Store(ctx context.Context, deploymentKey string, obs Observation) error
	// Load retrieves observations within the given time range.
	Load(ctx context.Context, deploymentKey string, from, to time.Time) ([]Observation, error)
}
