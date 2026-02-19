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

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// SignalType defines the type of signal source.
// +kubebuilder:validation:Enum=prometheus;queue;http
type SignalType string

const (
	SignalTypePrometheus SignalType = "prometheus"
	SignalTypeQueue      SignalType = "queue"
	SignalTypeHTTP       SignalType = "http"
)

// CrossVersionObjectReference contains enough information to identify the target resource.
type CrossVersionObjectReference struct {
	// apiVersion is the API version of the target resource.
	// +kubebuilder:validation:MinLength=1
	APIVersion string `json:"apiVersion"`
	// kind is the kind of the target resource.
	// +kubebuilder:validation:MinLength=1
	Kind string `json:"kind"`
	// name is the name of the target resource.
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
}

// SignalConfig defines a single signal source for scaling decisions.
type SignalConfig struct {
	// type is the signal source type (prometheus, queue, http).
	// +kubebuilder:validation:Required
	Type SignalType `json:"type"`
	// query is the PromQL query for prometheus signal type.
	// +optional
	Query string `json:"query,omitempty"`
	// source is the queue system identifier (e.g., kafka, sqs).
	// +optional
	Source string `json:"source,omitempty"`
	// topic is the queue topic name.
	// +optional
	Topic string `json:"topic,omitempty"`
	// consumerGroup is the Kafka consumer group to monitor lag for.
	// +optional
	ConsumerGroup string `json:"consumerGroup,omitempty"`
	// url is the HTTP endpoint for http signal type.
	// +optional
	URL string `json:"url,omitempty"`
	// jsonPath is a JSONPath expression to extract the metric value from an HTTP response.
	// +optional
	JSONPath string `json:"jsonPath,omitempty"`
	// targetValue is the target metric value for scaling (used with prometheus/http).
	// +optional
	TargetValue *float64 `json:"targetValue,omitempty"`
	// targetDepth is the target queue depth (used with queue signal type).
	// +optional
	TargetDepth *int64 `json:"targetDepth,omitempty"`
	// weight is the relative importance of this signal in aggregation (0-1).
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=1
	// +kubebuilder:default=1.0
	Weight float64 `json:"weight"`
}

// PredictionConfig configures the predictive scaling engine.
type PredictionConfig struct {
	// enabled turns on Holt-Winters predictive scaling.
	Enabled bool `json:"enabled"`
	// lookbackDays is the number of historical days to use for training.
	// +kubebuilder:default=14
	// +kubebuilder:validation:Minimum=1
	// +optional
	LookbackDays int `json:"lookbackDays,omitempty"`
	// horizonMinutes is how far ahead to forecast.
	// +kubebuilder:default=15
	// +kubebuilder:validation:Minimum=1
	// +optional
	HorizonMinutes int `json:"horizonMinutes,omitempty"`
	// seasonLength is the seasonal period in hours for Holt-Winters.
	// +kubebuilder:default=24
	// +optional
	SeasonLength int `json:"seasonLength,omitempty"`
}

// CostOptimizationConfig configures GCP cost-aware node pool selection.
type CostOptimizationConfig struct {
	// preferSpot indicates whether to prefer spot/preemptible instances.
	// +optional
	PreferSpot bool `json:"preferSpot,omitempty"`
	// maxSpotPercentage is the maximum percentage of replicas that can run on spot instances.
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=100
	// +kubebuilder:default=50
	// +optional
	MaxSpotPercentage int `json:"maxSpotPercentage,omitempty"`
}

// SchedulePolicy defines a time-based scaling override.
type SchedulePolicy struct {
	// name is a human-readable identifier for this schedule.
	Name string `json:"name"`
	// cron is a standard cron expression defining when this schedule is active.
	Cron string `json:"cron"`
	// duration is how long this schedule stays active after triggering (e.g., "2h").
	// +optional
	Duration string `json:"duration,omitempty"`
	// minReplicas overrides the minimum replica count during this schedule.
	MinReplicas int32 `json:"minReplicas"`
	// maxReplicas optionally overrides the maximum replica count during this schedule.
	// +optional
	MaxReplicas *int32 `json:"maxReplicas,omitempty"`
}

// ScalingPolicies configures scaling behavior constraints.
type ScalingPolicies struct {
	// cooldownSeconds is the minimum time between scaling actions.
	// +kubebuilder:default=300
	// +optional
	CooldownSeconds int `json:"cooldownSeconds,omitempty"`
	// maxScaleUpPercent caps scale-up as a percentage of current replicas per cycle.
	// +kubebuilder:default=100
	// +optional
	MaxScaleUpPercent int `json:"maxScaleUpPercent,omitempty"`
	// maxScaleDownPercent caps scale-down as a percentage of current replicas per cycle.
	// +kubebuilder:default=50
	// +optional
	MaxScaleDownPercent int `json:"maxScaleDownPercent,omitempty"`
	// schedules defines time-based scaling overrides.
	// +optional
	Schedules []SchedulePolicy `json:"schedules,omitempty"`
}

// ScalingPolicySpec defines the desired state of ScalingPolicy.
type ScalingPolicySpec struct {
	// targetRef points to the target resource to scale.
	// +kubebuilder:validation:Required
	TargetRef CrossVersionObjectReference `json:"targetRef"`
	// minReplicas is the lower bound for replicas. Defaults to 1.
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:default=1
	// +optional
	MinReplicas *int32 `json:"minReplicas,omitempty"`
	// maxReplicas is the upper bound for replicas.
	// +kubebuilder:validation:Minimum=1
	MaxReplicas int32 `json:"maxReplicas"`
	// signals defines the signal sources for scaling decisions.
	// +kubebuilder:validation:MinItems=1
	Signals []SignalConfig `json:"signals"`
	// prediction configures predictive scaling via Holt-Winters forecasting.
	// +optional
	Prediction *PredictionConfig `json:"prediction,omitempty"`
	// costOptimization configures GCP cost-aware node pool selection.
	// +optional
	CostOptimization *CostOptimizationConfig `json:"costOptimization,omitempty"`
	// policies configures scaling behavior constraints.
	// +optional
	Policies *ScalingPolicies `json:"policies,omitempty"`
}

// SignalStatus reports the current value of a signal.
type SignalStatus struct {
	// type is the signal source type.
	Type SignalType `json:"type"`
	// name is a human-readable identifier (query, topic, or url).
	Name string `json:"name"`
	// currentValue is the most recently observed signal value.
	CurrentValue float64 `json:"currentValue"`
	// healthy indicates whether the signal is reporting normally.
	Healthy bool `json:"healthy"`
	// error contains the last error message if the signal is unhealthy.
	// +optional
	Error string `json:"error,omitempty"`
}

// ScalingPolicyStatus defines the observed state of ScalingPolicy.
type ScalingPolicyStatus struct {
	// currentReplicas is the current number of replicas of the target.
	CurrentReplicas int32 `json:"currentReplicas,omitempty"`
	// desiredReplicas is the desired number of replicas computed by the controller.
	DesiredReplicas int32 `json:"desiredReplicas,omitempty"`
	// lastScaleTime is the last time the controller scaled the target.
	// +optional
	LastScaleTime *metav1.Time `json:"lastScaleTime,omitempty"`
	// activeSignals reports the current state of each configured signal.
	// +optional
	ActiveSignals []SignalStatus `json:"activeSignals,omitempty"`
	// predictedLoad is the forecasted load value from the prediction engine.
	// +optional
	PredictedLoad *float64 `json:"predictedLoad,omitempty"`
	// costPerHour is the estimated cost per hour for the current configuration.
	// +optional
	CostPerHour *string `json:"costPerHour,omitempty"`
	// conditions represent the current state of the ScalingPolicy resource.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Target",type=string,JSONPath=`.spec.targetRef.name`
// +kubebuilder:printcolumn:name="Min",type=integer,JSONPath=`.spec.minReplicas`
// +kubebuilder:printcolumn:name="Max",type=integer,JSONPath=`.spec.maxReplicas`
// +kubebuilder:printcolumn:name="Current",type=integer,JSONPath=`.status.currentReplicas`
// +kubebuilder:printcolumn:name="Desired",type=integer,JSONPath=`.status.desiredReplicas`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// ScalingPolicy is the Schema for the scalingpolicies API.
type ScalingPolicy struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata.
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of ScalingPolicy.
	// +required
	Spec ScalingPolicySpec `json:"spec"`

	// status defines the observed state of ScalingPolicy.
	// +optional
	Status ScalingPolicyStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// ScalingPolicyList contains a list of ScalingPolicy.
type ScalingPolicyList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []ScalingPolicy `json:"items"`
}

func init() {
	SchemeBuilder.Register(&ScalingPolicy{}, &ScalingPolicyList{})
}
