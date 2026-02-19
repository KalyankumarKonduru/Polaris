package signals

import (
	"context"
	"fmt"
	"sync"

	v1alpha1 "github.com/kalyankumarkonduru/polaris/api/v1alpha1"
)

// WeightedAggregator collects signals concurrently and computes a weighted scaling ratio.
type WeightedAggregator struct {
	collectors map[v1alpha1.SignalType]SignalCollector
}

// NewWeightedAggregator creates an aggregator with the given collectors.
func NewWeightedAggregator(collectors ...SignalCollector) *WeightedAggregator {
	m := make(map[v1alpha1.SignalType]SignalCollector, len(collectors))
	for _, c := range collectors {
		m[c.Type()] = c
	}
	return &WeightedAggregator{collectors: m}
}

var _ Aggregator = (*WeightedAggregator)(nil)

// Aggregate collects all signals concurrently and returns a weighted scaling ratio.
// ratio = sum(signal_value / target_value * weight) / sum(weights)
func (a *WeightedAggregator) Aggregate(ctx context.Context, signalConfigs []v1alpha1.SignalConfig) (float64, []SignalResult, error) {
	results := make([]SignalResult, len(signalConfigs))

	var wg sync.WaitGroup
	for i, cfg := range signalConfigs {
		wg.Add(1)
		go func(idx int, sc v1alpha1.SignalConfig) {
			defer wg.Done()
			collector, ok := a.collectors[sc.Type]
			if !ok {
				results[idx] = SignalResult{
					Type: sc.Type,
					Name: signalName(sc),
					Err:  fmt.Errorf("no collector registered for signal type %q", sc.Type),
				}
				return
			}
			val, err := collector.Collect(ctx, sc)
			results[idx] = SignalResult{
				Type:  sc.Type,
				Name:  signalName(sc),
				Value: val,
				Err:   err,
			}
		}(i, cfg)
	}
	wg.Wait()

	var weightedSum, totalWeight float64
	var successCount int

	for i, r := range results {
		if r.Err != nil {
			continue
		}
		successCount++
		cfg := signalConfigs[i]
		target := targetValue(cfg)
		if target <= 0 {
			continue
		}
		ratio := r.Value / target
		weight := cfg.Weight
		if weight <= 0 {
			weight = 1.0
		}
		weightedSum += ratio * weight
		totalWeight += weight
	}

	if successCount == 0 {
		return 0, results, fmt.Errorf("all signal collectors failed")
	}

	if totalWeight == 0 {
		return 1.0, results, nil
	}

	return weightedSum / totalWeight, results, nil
}

func signalName(cfg v1alpha1.SignalConfig) string {
	switch cfg.Type {
	case v1alpha1.SignalTypePrometheus:
		return cfg.Query
	case v1alpha1.SignalTypeQueue:
		return cfg.Topic
	case v1alpha1.SignalTypeHTTP:
		return cfg.URL
	default:
		return string(cfg.Type)
	}
}

func targetValue(cfg v1alpha1.SignalConfig) float64 {
	switch cfg.Type {
	case v1alpha1.SignalTypeQueue:
		if cfg.TargetDepth != nil {
			return float64(*cfg.TargetDepth)
		}
	default:
		if cfg.TargetValue != nil {
			return *cfg.TargetValue
		}
	}
	return 0
}
