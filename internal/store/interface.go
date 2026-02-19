package store

import (
	"context"
	"time"
)

// ScalingEvent records a scaling action for audit purposes.
type ScalingEvent struct {
	ID              string
	PolicyName      string
	PolicyNamespace string
	Timestamp       time.Time
	FromReplicas    int32
	ToReplicas      int32
	Reason          string
	SignalValues    map[string]float64
	PredictedLoad   *float64
	CostPerHour     *float64
}

// EventStore persists scaling events and history.
type EventStore interface {
	// RecordEvent saves a scaling event.
	RecordEvent(ctx context.Context, event ScalingEvent) error
	// ListEvents returns scaling events for a given policy within a time range.
	ListEvents(ctx context.Context, policyName, namespace string, from, to time.Time, limit int) ([]ScalingEvent, error)
}
