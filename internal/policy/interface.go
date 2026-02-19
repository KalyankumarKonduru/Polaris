package policy

import (
	"time"

	v1alpha1 "github.com/kalyankumarkonduru/polaris/api/v1alpha1"
)

// Decision describes a scaling decision made by the policy engine.
type Decision struct {
	Replicas int32
	Reason   string
	Clamped  bool
}

// Engine evaluates scaling policies and constraints.
type Engine interface {
	// Evaluate applies policy constraints to a proposed replica count.
	// Returns the final replica count and a reason string.
	Evaluate(policy v1alpha1.ScalingPolicies, current, desired int32, lastScale time.Time) Decision
}
