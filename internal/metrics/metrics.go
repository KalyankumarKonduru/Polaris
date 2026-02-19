package metrics

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// Metrics holds all custom Prometheus metrics for the Polaris autoscaler.
type Metrics struct {
	ScalingDecisionsTotal          *prometheus.CounterVec
	ReconciliationDuration         prometheus.Histogram
	SignalCollectionDuration       *prometheus.HistogramVec
	CurrentReplicas                *prometheus.GaugeVec
	DesiredReplicas                *prometheus.GaugeVec
	PredictionAccuracyMAPE         *prometheus.GaugeVec
	CostPerHourDollars             *prometheus.GaugeVec
	SignalValue                    *prometheus.GaugeVec
}

// New creates a new Metrics instance and registers all collectors with the
// supplied prometheus.Registerer. Pass prometheus.DefaultRegisterer for the
// global registry.
func New(reg prometheus.Registerer) *Metrics {
	m := &Metrics{
		ScalingDecisionsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "polaris_scaling_decisions_total",
				Help: "Total number of scaling decisions made by Polaris.",
			},
			[]string{"policy", "direction"},
		),
		ReconciliationDuration: prometheus.NewHistogram(
			prometheus.HistogramOpts{
				Name:    "polaris_reconciliation_duration_seconds",
				Help:    "Time spent in the reconciliation loop.",
				Buckets: prometheus.DefBuckets,
			},
		),
		SignalCollectionDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "polaris_signal_collection_duration_seconds",
				Help:    "Time spent collecting signals, by signal type.",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"signal_type"},
		),
		CurrentReplicas: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "polaris_current_replicas",
				Help: "Current replica count observed for a scaling policy.",
			},
			[]string{"policy"},
		),
		DesiredReplicas: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "polaris_desired_replicas",
				Help: "Desired replica count computed for a scaling policy.",
			},
			[]string{"policy"},
		),
		PredictionAccuracyMAPE: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "polaris_prediction_accuracy_mape",
				Help: "Mean Absolute Percentage Error of the prediction model.",
			},
			[]string{"policy"},
		),
		CostPerHourDollars: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "polaris_cost_per_hour_dollars",
				Help: "Estimated cost per hour in dollars for the current replica count.",
			},
			[]string{"policy"},
		),
		SignalValue: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "polaris_signal_value",
				Help: "Latest observed value for a signal.",
			},
			[]string{"policy", "signal_type"},
		),
	}

	reg.MustRegister(
		m.ScalingDecisionsTotal,
		m.ReconciliationDuration,
		m.SignalCollectionDuration,
		m.CurrentReplicas,
		m.DesiredReplicas,
		m.PredictionAccuracyMAPE,
		m.CostPerHourDollars,
		m.SignalValue,
	)

	return m
}

// RecordScalingDecision increments the scaling decisions counter.
// direction should be "up", "down", or "none".
func (m *Metrics) RecordScalingDecision(policy, direction string) {
	m.ScalingDecisionsTotal.WithLabelValues(policy, direction).Inc()
}

// ObserveReconciliation records the duration of a single reconciliation loop.
func (m *Metrics) ObserveReconciliation(d time.Duration) {
	m.ReconciliationDuration.Observe(d.Seconds())
}

// ObserveSignalCollection records the duration of collecting a specific signal
// type (e.g. "prometheus", "kafka", "http").
func (m *Metrics) ObserveSignalCollection(signalType string, d time.Duration) {
	m.SignalCollectionDuration.WithLabelValues(signalType).Observe(d.Seconds())
}

// SetCurrentReplicas updates the current replica gauge for a policy.
func (m *Metrics) SetCurrentReplicas(policy string, replicas float64) {
	m.CurrentReplicas.WithLabelValues(policy).Set(replicas)
}

// SetDesiredReplicas updates the desired replica gauge for a policy.
func (m *Metrics) SetDesiredReplicas(policy string, replicas float64) {
	m.DesiredReplicas.WithLabelValues(policy).Set(replicas)
}

// SetPredictionAccuracy updates the MAPE gauge for a policy.
func (m *Metrics) SetPredictionAccuracy(policy string, mape float64) {
	m.PredictionAccuracyMAPE.WithLabelValues(policy).Set(mape)
}

// SetCostPerHour updates the cost gauge for a policy.
func (m *Metrics) SetCostPerHour(policy string, dollars float64) {
	m.CostPerHourDollars.WithLabelValues(policy).Set(dollars)
}

// SetSignalValue updates the signal value gauge for a given policy and signal
// type.
func (m *Metrics) SetSignalValue(policy, signalType string, value float64) {
	m.SignalValue.WithLabelValues(policy, signalType).Set(value)
}
