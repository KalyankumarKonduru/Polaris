'use client';

const steps = [
  {
    step: 1,
    title: 'Signal Collection',
    description: 'Prometheus metrics, Kafka queue depth, and HTTP endpoints are queried concurrently. Each signal has a configurable weight.',
    icon: '\u{1F4E1}',
    color: 'border-blue-500/50 bg-blue-500/10',
  },
  {
    step: 2,
    title: 'Weighted Aggregation',
    description: 'Multiple signals are combined into a single composite metric using weighted averaging. Unhealthy signals are excluded.',
    icon: '\u{1F504}',
    color: 'border-purple-500/50 bg-purple-500/10',
  },
  {
    step: 3,
    title: 'Predictive Forecasting',
    description: 'Holt-Winters triple exponential smoothing predicts future load using 14 days of history with 24-hour seasonality.',
    icon: '\u{1F4C8}',
    color: 'border-amber-500/50 bg-amber-500/10',
  },
  {
    step: 4,
    title: 'Policy Evaluation',
    description: 'Cooldown periods, max scale-up/down percentages, and scheduled overrides are applied to determine final replica count.',
    icon: '\u{1F6E1}',
    color: 'border-emerald-500/50 bg-emerald-500/10',
  },
  {
    step: 5,
    title: 'Scale & Record',
    description: 'The target Deployment/StatefulSet is scaled via the Kubernetes API. The decision is recorded to the event store for audit.',
    icon: '\u{1F680}',
    color: 'border-pink-500/50 bg-pink-500/10',
  },
];

export function ReconciliationFlow() {
  return (
    <div className="glass p-8">
      <h3 className="text-lg font-semibold text-white mb-2">How It Works</h3>
      <p className="text-sm text-zinc-400 mb-8">The reconciliation loop runs every 30 seconds for each ScalingPolicy CR</p>
      <div className="grid grid-cols-1 md:grid-cols-5 gap-4">
        {steps.map((step, i) => (
          <div key={step.step} className="relative">
            <div className={`rounded-xl border ${step.color} p-4 h-full`}>
              <div className="flex items-center gap-2 mb-2">
                <span className="text-lg">{step.icon}</span>
                <span className="text-xs font-mono text-zinc-500">Step {step.step}</span>
              </div>
              <h4 className="text-sm font-medium text-white mb-1">{step.title}</h4>
              <p className="text-xs text-zinc-400">{step.description}</p>
            </div>
            {i < steps.length - 1 && (
              <div className="hidden md:flex absolute top-1/2 -right-3 w-6 items-center justify-center text-zinc-600">
                {'\u2192'}
              </div>
            )}
          </div>
        ))}
      </div>
    </div>
  );
}
