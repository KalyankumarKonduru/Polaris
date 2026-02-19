/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"fmt"
	"math"
	"time"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	autoscalingv1alpha1 "github.com/kalyankumarkonduru/polaris/api/v1alpha1"
	"github.com/kalyankumarkonduru/polaris/internal/cost"
	"github.com/kalyankumarkonduru/polaris/internal/metrics"
	"github.com/kalyankumarkonduru/polaris/internal/policy"
	"github.com/kalyankumarkonduru/polaris/internal/prediction"
	"github.com/kalyankumarkonduru/polaris/internal/scaler"
	"github.com/kalyankumarkonduru/polaris/internal/signals"
	"github.com/kalyankumarkonduru/polaris/internal/store"
)

const (
	defaultRequeueInterval = 30 * time.Second
)

// ScalingPolicyReconciler reconciles a ScalingPolicy object.
type ScalingPolicyReconciler struct {
	client.Client
	Scheme         *runtime.Scheme
	Aggregator     signals.Aggregator
	Predictor      prediction.Predictor
	CostOptimizer  cost.CostOptimizer
	PolicyEngine   policy.Engine
	Scaler         scaler.Scaler
	EventStore     store.EventStore
	Metrics        *metrics.Metrics
	RequeueAfter   time.Duration
}

// +kubebuilder:rbac:groups=autoscaling.polaris.io,resources=scalingpolicies,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=autoscaling.polaris.io,resources=scalingpolicies/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=autoscaling.polaris.io,resources=scalingpolicies/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;update;patch
// +kubebuilder:rbac:groups=apps,resources=deployments/scale,verbs=get;update;patch
// +kubebuilder:rbac:groups=apps,resources=statefulsets,verbs=get;list;watch;update;patch
// +kubebuilder:rbac:groups=apps,resources=statefulsets/scale,verbs=get;update;patch

func (r *ScalingPolicyReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)
	reconcileStart := time.Now()
	requeueAfter := r.RequeueAfter
	if requeueAfter == 0 {
		requeueAfter = defaultRequeueInterval
	}

	// 1. Fetch ScalingPolicy CR
	var sp autoscalingv1alpha1.ScalingPolicy
	if err := r.Get(ctx, req.NamespacedName, &sp); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	policyKey := fmt.Sprintf("%s/%s", sp.Namespace, sp.Name)
	log.Info("Reconciling ScalingPolicy", "policy", policyKey)

	// 2. Get current replicas
	currentReplicas, err := r.Scaler.GetCurrentReplicas(ctx, sp.Spec.TargetRef, sp.Namespace)
	if err != nil {
		log.Error(err, "Failed to get current replicas")
		r.setCondition(&sp, "Ready", metav1.ConditionFalse, "TargetNotFound", err.Error())
		if updateErr := r.Status().Update(ctx, &sp); updateErr != nil {
			log.Error(updateErr, "Failed to update status")
		}
		return ctrl.Result{RequeueAfter: requeueAfter}, nil
	}
	sp.Status.CurrentReplicas = currentReplicas

	// 3. Collect signals via aggregator
	signalStart := time.Now()
	scalingRatio, signalResults, err := r.Aggregator.Aggregate(ctx, sp.Spec.Signals)
	if r.Metrics != nil {
		r.Metrics.ObserveSignalCollection("all", time.Since(signalStart))
	}

	activeSignals := make([]autoscalingv1alpha1.SignalStatus, 0, len(signalResults))
	for _, sr := range signalResults {
		ss := autoscalingv1alpha1.SignalStatus{
			Type:         sr.Type,
			Name:         sr.Name,
			CurrentValue: sr.Value,
			Healthy:      sr.Err == nil,
		}
		if sr.Err != nil {
			ss.Error = sr.Err.Error()
		}
		activeSignals = append(activeSignals, ss)
		if r.Metrics != nil {
			r.Metrics.SetSignalValue(policyKey, string(sr.Type), sr.Value)
		}
	}
	sp.Status.ActiveSignals = activeSignals

	if err != nil {
		log.Error(err, "All signal collectors failed")
		r.setCondition(&sp, "Ready", metav1.ConditionFalse, "SignalCollectionFailed", err.Error())
		if updateErr := r.Status().Update(ctx, &sp); updateErr != nil {
			log.Error(updateErr, "Failed to update status")
		}
		return ctrl.Result{RequeueAfter: requeueAfter}, nil
	}

	// 4. Prediction
	var predictedRatio float64
	if sp.Spec.Prediction != nil && sp.Spec.Prediction.Enabled && r.Predictor != nil {
		deployKey := fmt.Sprintf("%s/%s/%s", sp.Namespace, sp.Spec.TargetRef.Kind, sp.Spec.TargetRef.Name)
		horizon := time.Duration(sp.Spec.Prediction.HorizonMinutes) * time.Minute
		if horizon == 0 {
			horizon = 15 * time.Minute
		}

		// Record the current observation for future predictions.
		if recordErr := r.Predictor.RecordObservation(ctx, deployKey, scalingRatio); recordErr != nil {
			log.Error(recordErr, "Failed to record observation")
		}

		predicted, predErr := r.Predictor.Predict(ctx, deployKey, horizon)
		if predErr != nil {
			log.Error(predErr, "Prediction failed, using live signals only")
		} else {
			predictedRatio = predicted
			sp.Status.PredictedLoad = &predicted
		}
	}

	// 5. Compute desired replicas = max(signal_based, predicted)
	effectiveRatio := math.Max(scalingRatio, predictedRatio)
	rawDesired := int32(math.Ceil(float64(currentReplicas) * effectiveRatio))

	// Clamp to bounds
	minReplicas := int32(1)
	if sp.Spec.MinReplicas != nil {
		minReplicas = *sp.Spec.MinReplicas
	}
	if rawDesired < minReplicas {
		rawDesired = minReplicas
	}
	if rawDesired > sp.Spec.MaxReplicas {
		rawDesired = sp.Spec.MaxReplicas
	}

	// 6. Run through policy engine
	var finalReplicas int32
	var reason string
	if sp.Spec.Policies != nil && r.PolicyEngine != nil {
		lastScale := time.Time{}
		if sp.Status.LastScaleTime != nil {
			lastScale = sp.Status.LastScaleTime.Time
		}
		decision := r.PolicyEngine.Evaluate(*sp.Spec.Policies, currentReplicas, rawDesired, lastScale)
		finalReplicas = decision.Replicas
		reason = decision.Reason
	} else {
		finalReplicas = rawDesired
		reason = "no policy constraints"
	}

	sp.Status.DesiredReplicas = finalReplicas
	if r.Metrics != nil {
		r.Metrics.SetCurrentReplicas(policyKey, float64(currentReplicas))
		r.Metrics.SetDesiredReplicas(policyKey, float64(finalReplicas))
	}

	// 7. Scale if needed
	if finalReplicas != currentReplicas {
		log.Info("Scaling target",
			"policy", policyKey,
			"from", currentReplicas,
			"to", finalReplicas,
			"reason", reason,
			"scalingRatio", scalingRatio,
			"predictedRatio", predictedRatio,
		)

		if err := r.Scaler.Scale(ctx, sp.Spec.TargetRef, sp.Namespace, finalReplicas); err != nil {
			log.Error(err, "Failed to scale target")
			r.setCondition(&sp, "Ready", metav1.ConditionFalse, "ScaleFailed", err.Error())
			if updateErr := r.Status().Update(ctx, &sp); updateErr != nil {
				log.Error(updateErr, "Failed to update status")
			}
			return ctrl.Result{RequeueAfter: requeueAfter}, nil
		}

		now := metav1.Now()
		sp.Status.LastScaleTime = &now

		direction := "up"
		if finalReplicas < currentReplicas {
			direction = "down"
		}
		if r.Metrics != nil {
			r.Metrics.RecordScalingDecision(policyKey, direction)
		}

		// Record event
		if r.EventStore != nil {
			signalValues := make(map[string]float64)
			for _, sr := range signalResults {
				if sr.Err == nil {
					signalValues[sr.Name] = sr.Value
				}
			}
			event := store.ScalingEvent{
				ID:              fmt.Sprintf("%s-%d", policyKey, now.UnixNano()),
				PolicyName:      sp.Name,
				PolicyNamespace: sp.Namespace,
				Timestamp:       now.Time,
				FromReplicas:    currentReplicas,
				ToReplicas:      finalReplicas,
				Reason:          reason,
				SignalValues:    signalValues,
			}
			if sp.Status.PredictedLoad != nil {
				event.PredictedLoad = sp.Status.PredictedLoad
			}
			if recordErr := r.EventStore.RecordEvent(ctx, event); recordErr != nil {
				log.Error(recordErr, "Failed to record scaling event")
			}
		}
	}

	// 8. Cost estimation
	if sp.Spec.CostOptimization != nil && r.CostOptimizer != nil {
		costEstimate, costErr := r.CostOptimizer.EstimateCost(ctx, finalReplicas, sp.Spec.TargetRef.Name)
		if costErr != nil {
			log.Error(costErr, "Failed to estimate cost")
		} else {
			costStr := fmt.Sprintf("$%.2f", costEstimate)
			sp.Status.CostPerHour = &costStr
			if r.Metrics != nil {
				r.Metrics.SetCostPerHour(policyKey, costEstimate)
			}
		}
	}

	// 9. Update status
	r.setCondition(&sp, "Ready", metav1.ConditionTrue, "Reconciled", "Successfully reconciled")
	if err := r.Status().Update(ctx, &sp); err != nil {
		log.Error(err, "Failed to update status")
		return ctrl.Result{RequeueAfter: requeueAfter}, err
	}

	if r.Metrics != nil {
		r.Metrics.ObserveReconciliation(time.Since(reconcileStart))
	}

	log.Info("Reconciliation complete",
		"policy", policyKey,
		"current", currentReplicas,
		"desired", finalReplicas,
		"duration", time.Since(reconcileStart),
	)

	return ctrl.Result{RequeueAfter: requeueAfter}, nil
}

func (r *ScalingPolicyReconciler) setCondition(sp *autoscalingv1alpha1.ScalingPolicy, condType string, status metav1.ConditionStatus, reason, message string) {
	meta.SetStatusCondition(&sp.Status.Conditions, metav1.Condition{
		Type:               condType,
		Status:             status,
		ObservedGeneration: sp.Generation,
		Reason:             reason,
		Message:            message,
		LastTransitionTime: metav1.Now(),
	})
}

// SetupWithManager sets up the controller with the Manager.
func (r *ScalingPolicyReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&autoscalingv1alpha1.ScalingPolicy{}).
		Named("scalingpolicy").
		Complete(r)
}
