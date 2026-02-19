package prometheus

import (
	"context"
	"fmt"
	"time"

	"github.com/prometheus/client_golang/api"
	promv1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"

	v1alpha1 "github.com/kalyankumarkonduru/polaris/api/v1alpha1"
	"github.com/kalyankumarkonduru/polaris/internal/signals"
)

// Collector queries Prometheus for metrics via PromQL.
type Collector struct {
	api promv1.API
}

// New creates a Prometheus signal collector.
func New(endpoint string) (*Collector, error) {
	client, err := api.NewClient(api.Config{
		Address: endpoint,
	})
	if err != nil {
		return nil, fmt.Errorf("creating prometheus client: %w", err)
	}
	return &Collector{
		api: promv1.NewAPI(client),
	}, nil
}

var _ signals.SignalCollector = (*Collector)(nil)

func (c *Collector) Type() v1alpha1.SignalType {
	return v1alpha1.SignalTypePrometheus
}

func (c *Collector) Collect(ctx context.Context, config v1alpha1.SignalConfig) (float64, error) {
	if config.Query == "" {
		return 0, fmt.Errorf("prometheus signal requires a query")
	}

	result, warnings, err := c.api.Query(ctx, config.Query, time.Now())
	if err != nil {
		return 0, fmt.Errorf("querying prometheus: %w", err)
	}
	if len(warnings) > 0 {
		// Log warnings but don't fail — they're informational.
	}

	switch v := result.(type) {
	case model.Vector:
		if len(v) == 0 {
			return 0, fmt.Errorf("prometheus query returned empty vector")
		}
		return float64(v[0].Value), nil
	case *model.Scalar:
		return float64(v.Value), nil
	default:
		return 0, fmt.Errorf("unsupported prometheus result type: %T", result)
	}
}
