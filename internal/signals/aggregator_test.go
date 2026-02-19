package signals

import (
	"context"
	"fmt"
	"math"
	"testing"

	v1alpha1 "github.com/kalyankumarkonduru/polaris/api/v1alpha1"
)

// ---------------------------------------------------------------------------
// Mock signal collector
// ---------------------------------------------------------------------------

// mockCollector implements SignalCollector for testing.
type mockCollector struct {
	signalType v1alpha1.SignalType
	value      float64
	err        error
}

func (m *mockCollector) Type() v1alpha1.SignalType {
	return m.signalType
}

func (m *mockCollector) Collect(_ context.Context, _ v1alpha1.SignalConfig) (float64, error) {
	if m.err != nil {
		return 0, m.err
	}
	return m.value, nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func float64Ptr(v float64) *float64 { return &v }
func int64Ptr(v int64) *int64       { return &v }

func almostEqual(a, b, eps float64) bool {
	return math.Abs(a-b) < eps
}

// ---------------------------------------------------------------------------
// Table-driven tests
// ---------------------------------------------------------------------------

func TestWeightedAggregator_Aggregate(t *testing.T) {
	tests := []struct {
		name          string
		collectors    []SignalCollector
		signals       []v1alpha1.SignalConfig
		wantRatio     float64
		wantErr       bool
		wantErrSubstr string
		// tolerance for floating point comparison
		eps float64
	}{
		{
			name: "single prometheus signal at target",
			collectors: []SignalCollector{
				&mockCollector{signalType: v1alpha1.SignalTypePrometheus, value: 80.0},
			},
			signals: []v1alpha1.SignalConfig{
				{
					Type:        v1alpha1.SignalTypePrometheus,
					Query:       "cpu_utilization",
					TargetValue: float64Ptr(80.0),
					Weight:      1.0,
				},
			},
			wantRatio: 1.0,
			eps:       0.001,
		},
		{
			name: "single signal above target - scale up",
			collectors: []SignalCollector{
				&mockCollector{signalType: v1alpha1.SignalTypePrometheus, value: 160.0},
			},
			signals: []v1alpha1.SignalConfig{
				{
					Type:        v1alpha1.SignalTypePrometheus,
					Query:       "cpu_utilization",
					TargetValue: float64Ptr(80.0),
					Weight:      1.0,
				},
			},
			wantRatio: 2.0, // 160/80 = 2.0
			eps:       0.001,
		},
		{
			name: "single signal below target - scale down",
			collectors: []SignalCollector{
				&mockCollector{signalType: v1alpha1.SignalTypePrometheus, value: 40.0},
			},
			signals: []v1alpha1.SignalConfig{
				{
					Type:        v1alpha1.SignalTypePrometheus,
					Query:       "cpu_utilization",
					TargetValue: float64Ptr(80.0),
					Weight:      1.0,
				},
			},
			wantRatio: 0.5, // 40/80 = 0.5
			eps:       0.001,
		},
		{
			name: "weighted aggregation of two signals",
			collectors: []SignalCollector{
				&mockCollector{signalType: v1alpha1.SignalTypePrometheus, value: 160.0},
				&mockCollector{signalType: v1alpha1.SignalTypeHTTP, value: 50.0},
			},
			signals: []v1alpha1.SignalConfig{
				{
					Type:        v1alpha1.SignalTypePrometheus,
					Query:       "cpu_utilization",
					TargetValue: float64Ptr(80.0),
					Weight:      0.7,
				},
				{
					Type:        v1alpha1.SignalTypeHTTP,
					URL:         "http://metrics/rps",
					TargetValue: float64Ptr(100.0),
					Weight:      0.3,
				},
			},
			// ratio = (160/80 * 0.7 + 50/100 * 0.3) / (0.7 + 0.3)
			//       = (2.0*0.7 + 0.5*0.3) / 1.0
			//       = (1.4 + 0.15) / 1.0
			//       = 1.55
			wantRatio: 1.55,
			eps:       0.001,
		},
		{
			name: "weighted aggregation with unequal weights",
			collectors: []SignalCollector{
				&mockCollector{signalType: v1alpha1.SignalTypePrometheus, value: 100.0},
				&mockCollector{signalType: v1alpha1.SignalTypeHTTP, value: 200.0},
			},
			signals: []v1alpha1.SignalConfig{
				{
					Type:        v1alpha1.SignalTypePrometheus,
					Query:       "mem_usage",
					TargetValue: float64Ptr(100.0),
					Weight:      0.2,
				},
				{
					Type:        v1alpha1.SignalTypeHTTP,
					URL:         "http://metrics/latency",
					TargetValue: float64Ptr(100.0),
					Weight:      0.8,
				},
			},
			// ratio = (100/100 * 0.2 + 200/100 * 0.8) / (0.2 + 0.8)
			//       = (1.0*0.2 + 2.0*0.8) / 1.0
			//       = (0.2 + 1.6) / 1.0
			//       = 1.8
			wantRatio: 1.8,
			eps:       0.001,
		},
		{
			name: "queue signal uses TargetDepth",
			collectors: []SignalCollector{
				&mockCollector{signalType: v1alpha1.SignalTypeQueue, value: 500.0},
			},
			signals: []v1alpha1.SignalConfig{
				{
					Type:        v1alpha1.SignalTypeQueue,
					Topic:       "orders",
					TargetDepth: int64Ptr(1000),
					Weight:      1.0,
				},
			},
			wantRatio: 0.5, // 500/1000 = 0.5
			eps:       0.001,
		},
		{
			name: "partial failure - one collector fails, other succeeds",
			collectors: []SignalCollector{
				&mockCollector{signalType: v1alpha1.SignalTypePrometheus, err: fmt.Errorf("prometheus timeout")},
				&mockCollector{signalType: v1alpha1.SignalTypeHTTP, value: 150.0},
			},
			signals: []v1alpha1.SignalConfig{
				{
					Type:        v1alpha1.SignalTypePrometheus,
					Query:       "cpu_util",
					TargetValue: float64Ptr(80.0),
					Weight:      0.5,
				},
				{
					Type:        v1alpha1.SignalTypeHTTP,
					URL:         "http://metrics/rps",
					TargetValue: float64Ptr(100.0),
					Weight:      0.5,
				},
			},
			// Only HTTP succeeds: ratio = (150/100 * 0.5) / 0.5 = 1.5
			wantRatio: 1.5,
			eps:       0.001,
		},
		{
			name: "all collectors fail returns error",
			collectors: []SignalCollector{
				&mockCollector{signalType: v1alpha1.SignalTypePrometheus, err: fmt.Errorf("prometheus timeout")},
				&mockCollector{signalType: v1alpha1.SignalTypeHTTP, err: fmt.Errorf("http 503")},
			},
			signals: []v1alpha1.SignalConfig{
				{
					Type:        v1alpha1.SignalTypePrometheus,
					Query:       "cpu_util",
					TargetValue: float64Ptr(80.0),
					Weight:      0.5,
				},
				{
					Type:        v1alpha1.SignalTypeHTTP,
					URL:         "http://metrics/rps",
					TargetValue: float64Ptr(100.0),
					Weight:      0.5,
				},
			},
			wantErr:       true,
			wantErrSubstr: "all signal collectors failed",
		},
		{
			name:       "no collector registered for signal type",
			collectors: []SignalCollector{
				// Only prometheus registered
				&mockCollector{signalType: v1alpha1.SignalTypePrometheus, value: 100.0},
			},
			signals: []v1alpha1.SignalConfig{
				{
					Type:        v1alpha1.SignalTypeHTTP,
					URL:         "http://metrics/rps",
					TargetValue: float64Ptr(100.0),
					Weight:      1.0,
				},
			},
			wantErr:       true,
			wantErrSubstr: "all signal collectors failed",
		},
		{
			name: "default weight used when weight is zero",
			collectors: []SignalCollector{
				&mockCollector{signalType: v1alpha1.SignalTypePrometheus, value: 200.0},
			},
			signals: []v1alpha1.SignalConfig{
				{
					Type:        v1alpha1.SignalTypePrometheus,
					Query:       "cpu",
					TargetValue: float64Ptr(100.0),
					Weight:      0, // Should default to 1.0
				},
			},
			// ratio = (200/100 * 1.0) / 1.0 = 2.0
			wantRatio: 2.0,
			eps:       0.001,
		},
		{
			name: "zero target value skipped gracefully",
			collectors: []SignalCollector{
				&mockCollector{signalType: v1alpha1.SignalTypePrometheus, value: 100.0},
			},
			signals: []v1alpha1.SignalConfig{
				{
					Type:   v1alpha1.SignalTypePrometheus,
					Query:  "cpu",
					// No TargetValue set, so targetValue() returns 0
					Weight: 1.0,
				},
			},
			// target=0 means this signal is skipped; totalWeight stays 0.
			// successCount=1, so no error, but totalWeight==0 returns 1.0.
			wantRatio: 1.0,
			eps:       0.001,
		},
		{
			name: "three signals with mixed weights",
			collectors: []SignalCollector{
				&mockCollector{signalType: v1alpha1.SignalTypePrometheus, value: 90.0},
				&mockCollector{signalType: v1alpha1.SignalTypeQueue, value: 300.0},
				&mockCollector{signalType: v1alpha1.SignalTypeHTTP, value: 50.0},
			},
			signals: []v1alpha1.SignalConfig{
				{
					Type:        v1alpha1.SignalTypePrometheus,
					Query:       "cpu",
					TargetValue: float64Ptr(100.0),
					Weight:      0.5,
				},
				{
					Type:        v1alpha1.SignalTypeQueue,
					Topic:       "events",
					TargetDepth: int64Ptr(200),
					Weight:      0.3,
				},
				{
					Type:        v1alpha1.SignalTypeHTTP,
					URL:         "http://metrics/latency",
					TargetValue: float64Ptr(100.0),
					Weight:      0.2,
				},
			},
			// ratio = (90/100*0.5 + 300/200*0.3 + 50/100*0.2) / (0.5+0.3+0.2)
			//       = (0.9*0.5 + 1.5*0.3 + 0.5*0.2) / 1.0
			//       = (0.45 + 0.45 + 0.10) / 1.0
			//       = 1.0
			wantRatio: 1.0,
			eps:       0.001,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			agg := NewWeightedAggregator(tt.collectors...)
			ratio, results, err := agg.Aggregate(context.Background(), tt.signals)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil", tt.wantErrSubstr)
				}
				if tt.wantErrSubstr != "" {
					if got := err.Error(); !containsSubstr(got, tt.wantErrSubstr) {
						t.Fatalf("expected error containing %q, got %q", tt.wantErrSubstr, got)
					}
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !almostEqual(ratio, tt.wantRatio, tt.eps) {
				t.Errorf("ratio = %f, want %f (eps=%f)", ratio, tt.wantRatio, tt.eps)
			}

			// Results slice should always match signals length.
			if len(results) != len(tt.signals) {
				t.Errorf("results length = %d, want %d", len(results), len(tt.signals))
			}
		})
	}
}

func TestWeightedAggregator_PartialFailure_ResultsContainErrors(t *testing.T) {
	promCollector := &mockCollector{signalType: v1alpha1.SignalTypePrometheus, err: fmt.Errorf("connection refused")}
	httpCollector := &mockCollector{signalType: v1alpha1.SignalTypeHTTP, value: 75.0}

	agg := NewWeightedAggregator(promCollector, httpCollector)

	signals := []v1alpha1.SignalConfig{
		{
			Type:        v1alpha1.SignalTypePrometheus,
			Query:       "cpu_util",
			TargetValue: float64Ptr(100.0),
			Weight:      0.5,
		},
		{
			Type:        v1alpha1.SignalTypeHTTP,
			URL:         "http://metrics/rps",
			TargetValue: float64Ptr(100.0),
			Weight:      0.5,
		},
	}

	_, results, err := agg.Aggregate(context.Background(), signals)
	if err != nil {
		t.Fatalf("unexpected top-level error: %v", err)
	}

	// First result (prometheus) should have an error.
	if results[0].Err == nil {
		t.Error("expected error in prometheus result, got nil")
	}
	if results[0].Type != v1alpha1.SignalTypePrometheus {
		t.Errorf("results[0].Type = %q, want %q", results[0].Type, v1alpha1.SignalTypePrometheus)
	}

	// Second result (http) should succeed.
	if results[1].Err != nil {
		t.Errorf("unexpected error in http result: %v", results[1].Err)
	}
	if !almostEqual(results[1].Value, 75.0, 0.001) {
		t.Errorf("results[1].Value = %f, want 75.0", results[1].Value)
	}
}

func containsSubstr(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && contains(s, substr))
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
