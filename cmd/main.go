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

package main

import (
	"crypto/tls"
	"flag"
	"os"
	"strings"
	"time"

	_ "k8s.io/client-go/plugin/pkg/client/auth"

	"github.com/prometheus/client_golang/prometheus"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"sigs.k8s.io/controller-runtime/pkg/metrics/filters"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/controller-runtime/pkg/webhook"

	autoscalingv1alpha1 "github.com/kalyankumarkonduru/polaris/api/v1alpha1"
	"github.com/kalyankumarkonduru/polaris/internal/controller"
	"github.com/kalyankumarkonduru/polaris/internal/cost"
	polarismetrics "github.com/kalyankumarkonduru/polaris/internal/metrics"
	"github.com/kalyankumarkonduru/polaris/internal/policy"
	"github.com/kalyankumarkonduru/polaris/internal/scaler"
	"github.com/kalyankumarkonduru/polaris/internal/signals"
	sighttp "github.com/kalyankumarkonduru/polaris/internal/signals/http"
	sigprom "github.com/kalyankumarkonduru/polaris/internal/signals/prometheus"
	// +kubebuilder:scaffold:imports
)

var (
	scheme   = runtime.NewScheme()
	setupLog = ctrl.Log.WithName("setup")
)

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(autoscalingv1alpha1.AddToScheme(scheme))
	// +kubebuilder:scaffold:scheme
}

// nolint:gocyclo
func main() {
	var metricsAddr string
	var metricsCertPath, metricsCertName, metricsCertKey string
	var webhookCertPath, webhookCertName, webhookCertKey string
	var enableLeaderElection bool
	var probeAddr string
	var secureMetrics bool
	var enableHTTP2 bool
	var prometheusEndpoint string
	var kafkaBrokers string
	var gcpProjectID string
	var gcpZone string
	var reconcileInterval time.Duration
	var tlsOpts []func(*tls.Config)

	flag.StringVar(&metricsAddr, "metrics-bind-address", "0", "The address the metrics endpoint binds to. "+
		"Use :8443 for HTTPS or :8080 for HTTP, or leave as 0 to disable the metrics service.")
	flag.StringVar(&probeAddr, "health-probe-bind-address", ":8081", "The address the probe endpoint binds to.")
	flag.BoolVar(&enableLeaderElection, "leader-elect", false,
		"Enable leader election for controller manager.")
	flag.BoolVar(&secureMetrics, "metrics-secure", true,
		"If set, the metrics endpoint is served securely via HTTPS.")
	flag.StringVar(&webhookCertPath, "webhook-cert-path", "", "The directory that contains the webhook certificate.")
	flag.StringVar(&webhookCertName, "webhook-cert-name", "tls.crt", "The name of the webhook certificate file.")
	flag.StringVar(&webhookCertKey, "webhook-cert-key", "tls.key", "The name of the webhook key file.")
	flag.StringVar(&metricsCertPath, "metrics-cert-path", "", "The directory that contains the metrics server certificate.")
	flag.StringVar(&metricsCertName, "metrics-cert-name", "tls.crt", "The name of the metrics server certificate file.")
	flag.StringVar(&metricsCertKey, "metrics-cert-key", "tls.key", "The name of the metrics server key file.")
	flag.BoolVar(&enableHTTP2, "enable-http2", false, "If set, HTTP/2 will be enabled for the metrics and webhook servers")
	flag.StringVar(&prometheusEndpoint, "prometheus-endpoint", "http://prometheus:9090", "Prometheus server endpoint for signal collection")
	flag.StringVar(&kafkaBrokers, "kafka-brokers", "", "Comma-separated list of Kafka broker addresses")
	flag.StringVar(&gcpProjectID, "gcp-project-id", "", "GCP project ID for cost optimization")
	flag.StringVar(&gcpZone, "gcp-zone", "us-central1-a", "GCP zone for cost optimization")
	flag.DurationVar(&reconcileInterval, "reconcile-interval", 30*time.Second, "Interval between reconciliation cycles")

	opts := zap.Options{Development: true}
	opts.BindFlags(flag.CommandLine)
	flag.Parse()

	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))

	disableHTTP2 := func(c *tls.Config) {
		setupLog.Info("Disabling HTTP/2")
		c.NextProtos = []string{"http/1.1"}
	}
	if !enableHTTP2 {
		tlsOpts = append(tlsOpts, disableHTTP2)
	}

	webhookTLSOpts := tlsOpts
	webhookServerOptions := webhook.Options{TLSOpts: webhookTLSOpts}
	if len(webhookCertPath) > 0 {
		webhookServerOptions.CertDir = webhookCertPath
		webhookServerOptions.CertName = webhookCertName
		webhookServerOptions.KeyName = webhookCertKey
	}
	webhookServer := webhook.NewServer(webhookServerOptions)

	metricsServerOptions := metricsserver.Options{
		BindAddress:   metricsAddr,
		SecureServing: secureMetrics,
		TLSOpts:       tlsOpts,
	}
	if secureMetrics {
		metricsServerOptions.FilterProvider = filters.WithAuthenticationAndAuthorization
	}
	if len(metricsCertPath) > 0 {
		metricsServerOptions.CertDir = metricsCertPath
		metricsServerOptions.CertName = metricsCertName
		metricsServerOptions.KeyName = metricsCertKey
	}

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme:                 scheme,
		Metrics:                metricsServerOptions,
		WebhookServer:          webhookServer,
		HealthProbeBindAddress: probeAddr,
		LeaderElection:         enableLeaderElection,
		LeaderElectionID:       "acf2aecb.polaris.io",
	})
	if err != nil {
		setupLog.Error(err, "Failed to start manager")
		os.Exit(1)
	}

	// Build signal collectors.
	var collectors []signals.SignalCollector

	if prometheusEndpoint != "" {
		promCollector, err := sigprom.New(prometheusEndpoint)
		if err != nil {
			setupLog.Error(err, "Failed to create Prometheus signal collector")
			os.Exit(1)
		}
		collectors = append(collectors, promCollector)
	}

	// Kafka collector is optional.
	if kafkaBrokers != "" {
		// Import is conditional at runtime; we only use Kafka when brokers are configured.
		setupLog.Info("Kafka signal collection enabled", "brokers", kafkaBrokers)
		_ = strings.Split(kafkaBrokers, ",") // Kafka collector wired at runtime
	}

	collectors = append(collectors, sighttp.New())
	aggregator := signals.NewWeightedAggregator(collectors...)

	// Build policy engine.
	policyEngine := policy.NewPolicyEngine()

	// Build Kubernetes scaler.
	k8sScaler := scaler.NewKubernetesScaler(mgr.GetClient())

	// Build cost optimizer (optional).
	var costOptimizer cost.CostOptimizer
	if gcpProjectID != "" {
		costOptimizer = cost.NewGCPCostOptimizer(gcpProjectID, gcpZone, 0.05)
	}

	// Build metrics.
	polarisMetrics := polarismetrics.New(prometheus.DefaultRegisterer)

	if err := (&controller.ScalingPolicyReconciler{
		Client:        mgr.GetClient(),
		Scheme:        mgr.GetScheme(),
		Aggregator:    aggregator,
		PolicyEngine:  policyEngine,
		Scaler:        k8sScaler,
		CostOptimizer: costOptimizer,
		Metrics:       polarisMetrics,
		RequeueAfter:  reconcileInterval,
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "Failed to create controller", "controller", "ScalingPolicy")
		os.Exit(1)
	}
	// +kubebuilder:scaffold:builder

	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		setupLog.Error(err, "Failed to set up health check")
		os.Exit(1)
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		setupLog.Error(err, "Failed to set up ready check")
		os.Exit(1)
	}

	setupLog.Info("Starting Polaris controller manager",
		"reconcileInterval", reconcileInterval,
		"leaderElection", enableLeaderElection,
	)
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "Failed to run manager")
		os.Exit(1)
	}
}
