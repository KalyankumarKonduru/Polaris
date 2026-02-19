'use client';

import { StatCard } from '@/components/stat-card';
import { PolicyTable } from '@/components/policy-table';
import { ReconciliationFlow } from '@/components/reconciliation-flow';
import { demoPolicies } from '@/lib/demo-data';

export default function HomePage() {
  const policies = demoPolicies;
  const totalReplicas = policies.reduce((sum, p) => sum + (p.status?.current_replicas ?? 0), 0);
  const totalCost = policies.reduce((sum, p) => sum + parseFloat(p.status?.cost_per_hour ?? '0'), 0);
  const scalingCount = policies.filter((p) => p.status && p.status.current_replicas !== p.status.desired_replicas).length;

  return (
    <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 py-8 space-y-8">
      {/* Hero */}
      <div className="text-center py-12">
        <div className="inline-flex items-center gap-2 rounded-full border border-polaris-500/30 bg-polaris-500/10 px-4 py-1.5 text-sm text-polaris-400 mb-6">
          Enterprise Kubernetes Autoscaler
        </div>
        <h1 className="text-4xl sm:text-5xl font-bold text-white mb-4">
          Polaris
        </h1>
        <p className="text-lg text-zinc-400 max-w-2xl mx-auto">
          Intelligent autoscaling with predictive analytics, multi-signal aggregation,
          and cost optimization. Built for production workloads at scale.
        </p>
      </div>

      {/* Stats */}
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard
          title="Active Policies"
          value={policies.length}
          subtitle="All healthy"
          trend="neutral"
          icon={
            <svg className="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
            </svg>
          }
        />
        <StatCard
          title="Total Replicas"
          value={totalReplicas}
          subtitle={`${scalingCount} scaling`}
          trend={scalingCount > 0 ? 'up' : 'neutral'}
          icon={
            <svg className="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M4 6h16M4 12h16M4 18h16" />
            </svg>
          }
        />
        <StatCard
          title="Cost / Hour"
          value={`$${totalCost.toFixed(2)}`}
          subtitle="32% savings vs HPA"
          trend="down"
          icon={
            <svg className="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M12 8c-1.657 0-3 .895-3 2s1.343 2 3 2 3 .895 3 2-1.343 2-3 2m0-8c1.11 0 2.08.402 2.599 1M12 8V7m0 1v8m0 0v1m0-1c-1.11 0-2.08-.402-2.599-1M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
          }
        />
        <StatCard
          title="Prediction MAPE"
          value="4.2%"
          subtitle="High accuracy"
          trend="down"
          icon={
            <svg className="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M13 7h8m0 0v8m0-8l-8 8-4-4-6 6" />
            </svg>
          }
        />
      </div>

      {/* Reconciliation Flow */}
      <ReconciliationFlow />

      {/* Policy Table */}
      <div>
        <h2 className="text-lg font-semibold text-white mb-4">Scaling Policies</h2>
        <PolicyTable policies={policies} />
      </div>

      {/* System Health */}
      <div className="glass p-6">
        <h3 className="text-sm font-medium text-zinc-400 mb-4">System Health</h3>
        <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
          {[
            { label: 'Controller', status: 'Running', ok: true },
            { label: 'API Server', status: 'Running', ok: true },
            { label: 'Event Store', status: 'In-Memory', ok: true },
            { label: 'Simulator', status: 'Active', ok: true },
          ].map((item) => (
            <div key={item.label} className="flex items-center gap-3 rounded-lg bg-white/5 p-3">
              <span className={`h-2 w-2 rounded-full ${item.ok ? 'bg-emerald-400' : 'bg-red-400'}`} />
              <div>
                <p className="text-sm text-white">{item.label}</p>
                <p className="text-xs text-zinc-500">{item.status}</p>
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
