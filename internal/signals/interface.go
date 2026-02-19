package signals

import (
	"context"

	v1alpha1 "github.com/kalyankumarkonduru/polaris/api/v1alpha1"
)

// SignalResult holds the result of a signal collection.
type SignalResult struct {
	Type  v1alpha1.SignalType
	Name  string
	Value float64
	Err   error
}

// SignalCollector defines the interface for collecting a scaling signal.
type SignalCollector interface {
	// Type returns the signal type this collector handles.
	Type() v1alpha1.SignalType
	// Collect queries the signal source and returns a raw metric value.
	Collect(ctx context.Context, config v1alpha1.SignalConfig) (float64, error)
}

// Aggregator computes a unified scaling ratio from multiple signals.
type Aggregator interface {
	// Aggregate collects all configured signals and returns a scaling ratio.
	// A ratio > 1.0 means scale up, < 1.0 means scale down.
	Aggregate(ctx context.Context, signals []v1alpha1.SignalConfig) (float64, []SignalResult, error)
}
