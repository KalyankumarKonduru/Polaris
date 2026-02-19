package scaler

import (
	"context"

	v1alpha1 "github.com/kalyankumarkonduru/polaris/api/v1alpha1"
)

// Scaler applies scaling decisions to Kubernetes resources.
type Scaler interface {
	// Scale sets the replica count on the target resource.
	Scale(ctx context.Context, target v1alpha1.CrossVersionObjectReference, namespace string, replicas int32) error
	// GetCurrentReplicas reads the current replica count from the target resource.
	GetCurrentReplicas(ctx context.Context, target v1alpha1.CrossVersionObjectReference, namespace string) (int32, error)
}
