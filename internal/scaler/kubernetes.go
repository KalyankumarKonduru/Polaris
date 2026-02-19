package scaler

import (
	"context"
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	v1alpha1 "github.com/kalyankumarkonduru/polaris/api/v1alpha1"
)

// KubernetesScaler applies scaling decisions to Kubernetes Deployments and
// StatefulSets using the controller-runtime client.
type KubernetesScaler struct {
	client client.Client
}

var _ Scaler = (*KubernetesScaler)(nil)

// NewKubernetesScaler creates a scaler backed by the given controller-runtime client.
func NewKubernetesScaler(c client.Client) *KubernetesScaler {
	return &KubernetesScaler{client: c}
}

// Scale sets the replica count on the target Deployment or StatefulSet.
func (s *KubernetesScaler) Scale(ctx context.Context, target v1alpha1.CrossVersionObjectReference, namespace string, replicas int32) error {
	key := types.NamespacedName{Name: target.Name, Namespace: namespace}

	switch target.Kind {
	case "Deployment":
		dep := &appsv1.Deployment{}
		if err := s.client.Get(ctx, key, dep); err != nil {
			return fmt.Errorf("getting deployment %s/%s: %w", namespace, target.Name, err)
		}
		dep.Spec.Replicas = &replicas
		if err := s.client.Update(ctx, dep); err != nil {
			return fmt.Errorf("updating deployment %s/%s replicas to %d: %w", namespace, target.Name, replicas, err)
		}
		return nil

	case "StatefulSet":
		sts := &appsv1.StatefulSet{}
		if err := s.client.Get(ctx, key, sts); err != nil {
			return fmt.Errorf("getting statefulset %s/%s: %w", namespace, target.Name, err)
		}
		sts.Spec.Replicas = &replicas
		if err := s.client.Update(ctx, sts); err != nil {
			return fmt.Errorf("updating statefulset %s/%s replicas to %d: %w", namespace, target.Name, replicas, err)
		}
		return nil

	default:
		return fmt.Errorf("unsupported target kind %q: only Deployment and StatefulSet are supported", target.Kind)
	}
}

// GetCurrentReplicas reads the current spec.replicas from the target Deployment
// or StatefulSet. If spec.replicas is nil (Kubernetes default of 1), the method
// returns 1.
func (s *KubernetesScaler) GetCurrentReplicas(ctx context.Context, target v1alpha1.CrossVersionObjectReference, namespace string) (int32, error) {
	key := types.NamespacedName{Name: target.Name, Namespace: namespace}

	switch target.Kind {
	case "Deployment":
		dep := &appsv1.Deployment{}
		if err := s.client.Get(ctx, key, dep); err != nil {
			return 0, fmt.Errorf("getting deployment %s/%s: %w", namespace, target.Name, err)
		}
		if dep.Spec.Replicas == nil {
			return 1, nil
		}
		return *dep.Spec.Replicas, nil

	case "StatefulSet":
		sts := &appsv1.StatefulSet{}
		if err := s.client.Get(ctx, key, sts); err != nil {
			return 0, fmt.Errorf("getting statefulset %s/%s: %w", namespace, target.Name, err)
		}
		if sts.Spec.Replicas == nil {
			return 1, nil
		}
		return *sts.Spec.Replicas, nil

	default:
		return 0, fmt.Errorf("unsupported target kind %q: only Deployment and StatefulSet are supported", target.Kind)
	}
}
