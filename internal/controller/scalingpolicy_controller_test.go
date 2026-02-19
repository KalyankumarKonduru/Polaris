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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	autoscalingv1alpha1 "github.com/kalyankumarkonduru/polaris/api/v1alpha1"
	"github.com/kalyankumarkonduru/polaris/internal/signals"
)

func ptrFloat64(v float64) *float64 { return &v }

// stubAggregator returns a fixed scaling ratio for testing.
type stubAggregator struct {
	ratio float64
}

func (s *stubAggregator) Aggregate(_ context.Context, sigs []autoscalingv1alpha1.SignalConfig) (float64, []signals.SignalResult, error) {
	results := make([]signals.SignalResult, len(sigs))
	for i, sig := range sigs {
		results[i] = signals.SignalResult{
			Type:  sig.Type,
			Name:  sig.Query,
			Value: 80,
		}
	}
	return s.ratio, results, nil
}

// stubScaler records calls and returns fixed values.
type stubScaler struct {
	currentReplicas int32
	scaledTo        *int32
}

func (s *stubScaler) GetCurrentReplicas(_ context.Context, _ autoscalingv1alpha1.CrossVersionObjectReference, _ string) (int32, error) {
	return s.currentReplicas, nil
}

func (s *stubScaler) Scale(_ context.Context, _ autoscalingv1alpha1.CrossVersionObjectReference, _ string, replicas int32) error {
	s.scaledTo = &replicas
	return nil
}

var _ = Describe("ScalingPolicy Controller", func() {
	Context("When reconciling a resource", func() {
		const resourceName = "test-resource"

		ctx := context.Background()

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: "default",
		}
		scalingpolicy := &autoscalingv1alpha1.ScalingPolicy{}

		BeforeEach(func() {
			By("creating the custom resource for the Kind ScalingPolicy")
			err := k8sClient.Get(ctx, typeNamespacedName, scalingpolicy)
			if err != nil && errors.IsNotFound(err) {
				resource := &autoscalingv1alpha1.ScalingPolicy{
					ObjectMeta: metav1.ObjectMeta{
						Name:      resourceName,
						Namespace: "default",
					},
					Spec: autoscalingv1alpha1.ScalingPolicySpec{
						TargetRef: autoscalingv1alpha1.CrossVersionObjectReference{
							APIVersion: "apps/v1",
							Kind:       "Deployment",
							Name:       "test-deployment",
						},
						MaxReplicas: 10,
						Signals: []autoscalingv1alpha1.SignalConfig{
							{
								Type:        autoscalingv1alpha1.SignalTypePrometheus,
								Query:       "rate(http_requests_total[5m])",
								TargetValue: ptrFloat64(100),
								Weight:      1.0,
							},
						},
					},
				}
				Expect(k8sClient.Create(ctx, resource)).To(Succeed())
			}
		})

		AfterEach(func() {
			resource := &autoscalingv1alpha1.ScalingPolicy{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			Expect(err).NotTo(HaveOccurred())

			By("Cleanup the specific resource instance ScalingPolicy")
			Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
		})

		It("should successfully reconcile the resource", func() {
			By("Reconciling the created resource")
			sc := &stubScaler{currentReplicas: 3}
			controllerReconciler := &ScalingPolicyReconciler{
				Client:     k8sClient,
				Scheme:     k8sClient.Scheme(),
				Aggregator: &stubAggregator{ratio: 1.0},
				Scaler:     sc,
			}

			result, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(result.RequeueAfter).To(BeNumerically(">", 0))

			// Verify the status was updated.
			var updated autoscalingv1alpha1.ScalingPolicy
			Expect(k8sClient.Get(ctx, typeNamespacedName, &updated)).To(Succeed())
			Expect(updated.Status.CurrentReplicas).To(Equal(int32(3)))
			Expect(updated.Status.DesiredReplicas).To(Equal(int32(3)))
		})

		It("should scale up when ratio > 1", func() {
			By("Reconciling with a scale-up signal")
			sc := &stubScaler{currentReplicas: 2}
			controllerReconciler := &ScalingPolicyReconciler{
				Client:     k8sClient,
				Scheme:     k8sClient.Scheme(),
				Aggregator: &stubAggregator{ratio: 2.0},
				Scaler:     sc,
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(sc.scaledTo).NotTo(BeNil())
			Expect(*sc.scaledTo).To(Equal(int32(4)))

			var updated autoscalingv1alpha1.ScalingPolicy
			Expect(k8sClient.Get(ctx, typeNamespacedName, &updated)).To(Succeed())
			Expect(updated.Status.DesiredReplicas).To(Equal(int32(4)))
			Expect(updated.Status.LastScaleTime).NotTo(BeNil())
			fmt.Fprintf(GinkgoWriter, "Scaled from 2 to %d\n", updated.Status.DesiredReplicas)
		})

		It("should clamp to maxReplicas", func() {
			By("Reconciling with a very high scaling ratio")
			sc := &stubScaler{currentReplicas: 5}
			controllerReconciler := &ScalingPolicyReconciler{
				Client:     k8sClient,
				Scheme:     k8sClient.Scheme(),
				Aggregator: &stubAggregator{ratio: 10.0},
				Scaler:     sc,
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(sc.scaledTo).NotTo(BeNil())
			// maxReplicas is 10
			Expect(*sc.scaledTo).To(Equal(int32(10)))
		})
	})
})
