# Polaris

Enterprise-grade multi-signal Kubernetes autoscaler with predictive scaling and cost optimization.

## Overview

Polaris is a Kubernetes operator that automatically scales workloads based on multiple signal sources, predictive forecasting, and cost-aware decision making. It extends beyond basic HPA by combining:

- **Multi-signal aggregation** from Prometheus, Kafka consumer groups, and HTTP endpoints
- **Predictive scaling** using Holt-Winters triple exponential smoothing
- **Cost-aware optimization** for GCP/GKE with spot instance preference
- **Policy engine** with cooldowns, step limits, burst protection, and cron schedules
- **gRPC management API** for programmatic control, overrides, and history

## Architecture

```
                    +-----------------+
                    |  ScalingPolicy  |
                    |      CRD        |
                    +-------+---------+
                            |
                    +-------v---------+
                    |   Controller    |
                    |   Reconciler    |
                    +---+---+---+----+
                        |   |   |
          +-------------+   |   +-------------+
          |                 |                 |
  +-------v------+  +------v------+  +-------v------+
  | Signal       |  | Prediction  |  | Policy       |
  | Aggregator   |  | Engine      |  | Engine       |
  +---+---+---+--+  | (Holt-      |  | (cooldown,   |
      |   |   |     |  Winters)   |  |  step limit, |
      v   v   v     +-------------+  |  schedules)  |
   Prom Kafka HTTP                   +--------------+
                        |
                +-------v--------+
                | Kubernetes     |
                | Scaler         |
                | (Deployment/   |
                |  StatefulSet)  |
                +----------------+
```

## Custom Resource

```yaml
apiVersion: autoscaling.polaris.io/v1alpha1
kind: ScalingPolicy
metadata:
  name: my-app-scaling
spec:
  targetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: my-app
  minReplicas: 2
  maxReplicas: 50
  signals:
    - type: prometheus
      query: "rate(http_requests_total{app='my-app'}[5m])"
      targetValue: 1000
      weight: 0.7
    - type: queue
      source: kafka
      topic: my-app-events
      targetDepth: 100
      weight: 0.3
  prediction:
    enabled: true
    lookbackDays: 7
    horizonMinutes: 15
  costOptimization:
    preferSpot: true
    maxSpotPercentage: 70
  policies:
    cooldownSeconds: 60
    maxScaleUpPercent: 100
    maxScaleDownPercent: 30
    schedules:
      - name: business-hours
        cron: "0 8 * * 1-5"
        minReplicas: 5
```

## Features

### Signal Collectors
| Type | Source | Metric |
|------|--------|--------|
| `prometheus` | PromQL query | Any numeric gauge/counter |
| `queue` | Kafka consumer group | Consumer lag (depth) |
| `http` | JSON HTTP endpoint | JSONPath-extracted value |

Signals are collected concurrently, weighted, and fused into a single scaling ratio.

### Prediction Engine
Holt-Winters triple exponential smoothing with additive seasonality:
- Configurable season length (default 24h)
- Grid search parameter optimization (alpha, beta, gamma)
- Blends predicted load with live signals (takes the max)

### Policy Engine
Applied in order:
1. **Cooldown**: Prevents thrashing by enforcing minimum time between scale events
2. **Step limits**: Caps single-cycle scale up/down percentage
3. **Schedule overrides**: Cron-based minimum replica floors
4. **Burst protection**: Limits single-cycle scaling to 2x current replicas

### Cost Optimizer (GCP)
- Ranks node pools by cost-per-vCPU
- Supports spot/preemptible instance preference
- Reports estimated hourly cost in CRD status

### gRPC API
Full CRUD management plus:
- `GetScalingState` - current scaling status
- `GetScalingHistory` - audit trail of scaling events
- `TriggerOverride` - manual replica override
- `AlertmanagerWebhook` - receive Alertmanager alerts

## Prerequisites

- Go 1.25+
- Kubernetes cluster 1.35+
- kubectl configured
- Docker (for image builds)
- Helm 3 (for chart deployment)

## Quick Start

```bash
# Install CRDs
make install

# Run the controller locally
make run

# Apply a sample policy
kubectl apply -f config/samples/autoscaling_v1alpha1_scalingpolicy.yaml
```

## Build

```bash
# Build binaries
make build

# Build Docker images
make docker-build IMG=your-registry/polaris:latest

# Push Docker images
make docker-push IMG=your-registry/polaris:latest
```

## Deploy

### Using Helm

```bash
helm install polaris deploy/helm/polaris/ \
  --set controller.image.repository=your-registry/polaris \
  --set controller.image.tag=latest \
  --set config.prometheusEndpoint=http://prometheus:9090
```

### Using Kustomize

```bash
make deploy IMG=your-registry/polaris:latest
```

### Uninstall

```bash
# Remove CRs
kubectl delete -k config/samples/

# Remove CRDs
make uninstall

# Remove controller
make undeploy
```

## Testing

```bash
# Unit + integration tests
make test

# E2E tests (requires Kind)
make test-e2e

# Lint
make lint
```

## Observability

### Prometheus Metrics
| Metric | Type | Description |
|--------|------|-------------|
| `polaris_scaling_decisions_total` | Counter | Scaling events by policy and direction |
| `polaris_reconciliation_duration_seconds` | Histogram | Reconcile loop latency |
| `polaris_signal_collection_duration_seconds` | Histogram | Signal collection latency |
| `polaris_current_replicas` | Gauge | Current replica count |
| `polaris_desired_replicas` | Gauge | Desired replica count |
| `polaris_prediction_accuracy_mape` | Gauge | Prediction MAPE |
| `polaris_cost_per_hour_dollars` | Gauge | Estimated hourly cost |
| `polaris_signal_value` | Gauge | Raw signal values |

### Grafana Dashboard
Import `grafana/polaris-dashboard.json` for a pre-built dashboard with panels for replicas, scaling decisions, signal values, reconciliation latency, cost trends, and prediction accuracy.

## Project Structure

```
.
├── api/v1alpha1/          # CRD type definitions
├── cmd/
│   ├── main.go            # Controller manager binary
│   └── apiserver/main.go  # gRPC API server binary
├── config/                # Kubernetes manifests (kustomize)
├── deploy/helm/polaris/   # Helm chart
├── gen/polaris/v1/        # Generated protobuf Go code
├── grafana/               # Grafana dashboard JSON
├── internal/
│   ├── apiserver/         # gRPC service implementation
│   ├── controller/        # Reconciler logic
│   ├── cost/              # GCP cost optimizer
│   ├── metrics/           # Prometheus metrics
│   ├── policy/            # Policy engine (cooldown, limits, schedules)
│   ├── prediction/        # Holt-Winters forecasting
│   ├── scaler/            # Kubernetes scaling (Deployment, StatefulSet)
│   ├── signals/           # Signal collectors and aggregator
│   ├── store/             # PostgreSQL event store
│   └── tracing/           # OpenTelemetry tracing
├── proto/polaris/v1/      # Protobuf definitions
└── test/                  # E2E test utilities
```

## License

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
