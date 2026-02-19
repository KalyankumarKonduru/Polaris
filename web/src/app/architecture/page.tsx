'use client';

import { ArchitectureDiagram } from '@/components/architecture-diagram';

export default function ArchitecturePage() {
  return (
    <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 py-8 space-y-8">
      <div>
        <h1 className="text-2xl font-bold text-white">System Architecture</h1>
        <p className="text-sm text-zinc-400 mt-1">
          Click any component to explore its interface and implementation details
        </p>
      </div>

      <ArchitectureDiagram />

      {/* Architecture Details */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <div className="glass p-6">
          <h3 className="text-sm font-medium text-zinc-400 mb-3">Data Flow</h3>
          <div className="space-y-3">
            {[
              { step: '1', label: 'ScalingPolicy CR created/updated', desc: 'User applies a ScalingPolicy manifest to the cluster' },
              { step: '2', label: 'Controller watch triggers reconciliation', desc: 'controller-runtime detects the change and queues a reconcile' },
              { step: '3', label: 'Signals collected concurrently', desc: 'Prometheus, Kafka, HTTP collectors run in parallel goroutines' },
              { step: '4', label: 'Weighted aggregation + prediction', desc: 'Signals combined; Holt-Winters forecasts 15min ahead' },
              { step: '5', label: 'Policy evaluation + scale', desc: 'Cooldown/clamping applied; Kubernetes API patches replicas' },
            ].map((item) => (
              <div key={item.step} className="flex gap-3 rounded-lg bg-white/5 p-3">
                <span className="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-polaris-600/20 text-xs font-bold text-polaris-400">
                  {item.step}
                </span>
                <div>
                  <p className="text-sm font-medium text-white">{item.label}</p>
                  <p className="text-xs text-zinc-500">{item.desc}</p>
                </div>
              </div>
            ))}
          </div>
        </div>

        <div className="glass p-6">
          <h3 className="text-sm font-medium text-zinc-400 mb-3">Technology Stack</h3>
          <div className="space-y-3">
            {[
              { cat: 'Runtime', items: 'Go 1.25, controller-runtime v0.23' },
              { cat: 'API', items: 'gRPC + Protocol Buffers, REST gateway' },
              { cat: 'CRD', items: 'ScalingPolicy v1alpha1, kubebuilder' },
              { cat: 'Signals', items: 'Prometheus PromQL, Kafka consumer lag, HTTP/JSON' },
              { cat: 'Prediction', items: 'Holt-Winters triple exponential smoothing' },
              { cat: 'Cost', items: 'GCP Compute Engine API, spot instance ranking' },
              { cat: 'Observability', items: 'OpenTelemetry, Prometheus metrics, Grafana' },
              { cat: 'Storage', items: 'PostgreSQL (production), in-memory (demo)' },
              { cat: 'Dashboard', items: 'Next.js 14, TypeScript, Tailwind CSS, Recharts' },
              { cat: 'Deployment', items: 'Helm v3, Docker, GitHub Actions CI/CD' },
            ].map((item) => (
              <div key={item.cat} className="flex items-start gap-3 text-sm">
                <span className="shrink-0 w-24 text-zinc-500">{item.cat}</span>
                <span className="text-zinc-300">{item.items}</span>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* File structure */}
      <div className="glass p-6">
        <h3 className="text-sm font-medium text-zinc-400 mb-3">Project Structure (96 files)</h3>
        <pre className="text-xs text-zinc-400 font-mono leading-relaxed">{`polaris/
\u251C\u2500\u2500 api/v1alpha1/           \u2500 CRD type definitions (ScalingPolicy)
\u251C\u2500\u2500 cmd/
\u2502   \u251C\u2500\u2500 main.go             \u2500 Controller manager entry point
\u2502   \u251C\u2500\u2500 apiserver/          \u2500 gRPC API server
\u2502   \u251C\u2500\u2500 dashboard/          \u2500 Dashboard server (static + API proxy)
\u2502   \u251C\u2500\u2500 simulator/          \u2500 Traffic pattern simulator
\u2502   \u2514\u2500\u2500 allinone/           \u2500 All-in-one demo binary
\u251C\u2500\u2500 gen/polaris/v1/         \u2500 Generated protobuf/gRPC code
\u251C\u2500\u2500 internal/
\u2502   \u251C\u2500\u2500 apiserver/          \u2500 gRPC service implementation
\u2502   \u251C\u2500\u2500 controller/         \u2500 Reconciliation loop
\u2502   \u251C\u2500\u2500 cost/               \u2500 GCP cost optimizer
\u2502   \u251C\u2500\u2500 dashboard/          \u2500 Dashboard HTTP server
\u2502   \u251C\u2500\u2500 gateway/            \u2500 REST API gateway
\u2502   \u251C\u2500\u2500 metrics/            \u2500 Prometheus metrics
\u2502   \u251C\u2500\u2500 policy/             \u2500 Policy engine (cooldown, clamping)
\u2502   \u251C\u2500\u2500 prediction/         \u2500 Holt-Winters forecasting
\u2502   \u251C\u2500\u2500 scaler/             \u2500 Kubernetes scale API
\u2502   \u251C\u2500\u2500 signals/            \u2500 Signal collectors + aggregator
\u2502   \u251C\u2500\u2500 simulator/          \u2500 Traffic simulation engine
\u2502   \u251C\u2500\u2500 store/              \u2500 Event store (Postgres + in-memory)
\u2502   \u2514\u2500\u2500 tracing/            \u2500 OpenTelemetry setup
\u251C\u2500\u2500 deploy/helm/            \u2500 Helm charts (polaris + polaris-dashboard)
\u251C\u2500\u2500 web/                    \u2500 Next.js dashboard (static export)
\u2514\u2500\u2500 proto/polaris/v1/       \u2500 Protobuf definitions`}</pre>
      </div>
    </div>
  );
}
