'use client';

import { ReplicaChart } from '@/components/replica-chart';
import { SignalGauge } from '@/components/signal-gauge';
import { EventTimeline } from '@/components/event-timeline';
import { demoPolicies, generateDemoHistory, generateDemoState } from '@/lib/demo-data';
import { statusBadge, formatTimestamp } from '@/lib/utils';
import { useState } from 'react';

export default function PolicyDetailClient({ name }: { name: string }) {
  const policy = demoPolicies.find((p) => p.name === name) || demoPolicies[0];
  const state = generateDemoState(policy);
  const events = generateDemoHistory(policy.name, 50);
  const badge = statusBadge(state.current_replicas, state.desired_replicas);

  const [overrideOpen, setOverrideOpen] = useState(false);
  const [overrideReplicas, setOverrideReplicas] = useState(10);

  return (
    <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 py-8 space-y-6">
      {/* Header */}
      <div className="flex items-start justify-between">
        <div>
          <div className="flex items-center gap-3">
            <h1 className="text-2xl font-bold text-white">{policy.name}</h1>
            <span className={`inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-medium ${badge.color}`}>
              {badge.label}
            </span>
          </div>
          <p className="text-sm text-zinc-400 mt-1">
            {policy.namespace} / {policy.target_ref.kind}/{policy.target_ref.name}
          </p>
        </div>
        <button
          onClick={() => setOverrideOpen(!overrideOpen)}
          className="rounded-lg border border-amber-500/30 bg-amber-500/10 px-4 py-2 text-sm font-medium text-amber-400 hover:bg-amber-500/20 transition-colors"
        >
          Manual Override
        </button>
      </div>

      {/* Override Panel */}
      {overrideOpen && (
        <div className="glass p-6">
          <h3 className="text-sm font-medium text-white mb-4">Manual Scaling Override</h3>
          <div className="flex items-end gap-4">
            <div>
              <label className="block text-xs text-zinc-400 mb-1">Replicas</label>
              <input
                type="number"
                value={overrideReplicas}
                onChange={(e) => setOverrideReplicas(parseInt(e.target.value) || 0)}
                className="w-24 rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm text-white focus:outline-none focus:border-polaris-500"
              />
            </div>
            <div>
              <label className="block text-xs text-zinc-400 mb-1">Duration</label>
              <select className="rounded-lg border border-white/10 bg-white/5 px-3 py-2 text-sm text-white focus:outline-none focus:border-polaris-500">
                <option value="15m">15 minutes</option>
                <option value="1h">1 hour</option>
                <option value="4h">4 hours</option>
              </select>
            </div>
            <button
              onClick={() => { setOverrideOpen(false); }}
              className="rounded-lg bg-polaris-600 px-4 py-2 text-sm font-medium text-white hover:bg-polaris-700 transition-colors"
            >
              Apply Override
            </button>
          </div>
        </div>
      )}

      {/* Stats Row */}
      <div className="grid grid-cols-2 md:grid-cols-5 gap-4">
        <div className="glass p-4">
          <p className="text-xs text-zinc-500">Current</p>
          <p className="text-2xl font-bold text-white">{state.current_replicas}</p>
        </div>
        <div className="glass p-4">
          <p className="text-xs text-zinc-500">Desired</p>
          <p className="text-2xl font-bold text-white">{state.desired_replicas}</p>
        </div>
        <div className="glass p-4">
          <p className="text-xs text-zinc-500">Range</p>
          <p className="text-2xl font-bold text-white">{policy.min_replicas}-{policy.max_replicas}</p>
        </div>
        <div className="glass p-4">
          <p className="text-xs text-zinc-500">Predicted Load</p>
          <p className="text-2xl font-bold text-white">{state.predicted_load.toFixed(1)}</p>
        </div>
        <div className="glass p-4">
          <p className="text-xs text-zinc-500">Cost/hr</p>
          <p className="text-2xl font-bold text-white">${state.cost_per_hour}</p>
        </div>
      </div>

      {/* Charts + Signals */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <div className="lg:col-span-2">
          <ReplicaChart events={events} />
        </div>
        <div className="space-y-3">
          <h3 className="text-sm font-medium text-zinc-400">Signal Sources</h3>
          {state.active_signals.map((sig, i) => (
            <SignalGauge key={i} signal={sig} />
          ))}
        </div>
      </div>

      {/* Bottom panels */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <EventTimeline events={events} />

        <div className="space-y-4">
          {/* Prediction Panel */}
          {policy.prediction?.enabled && (
            <div className="glass p-6">
              <h3 className="text-sm font-medium text-zinc-400 mb-3">Prediction Config</h3>
              <div className="grid grid-cols-2 gap-3 text-sm">
                <div>
                  <p className="text-xs text-zinc-500">Lookback</p>
                  <p className="text-white">{policy.prediction.lookback_days} days</p>
                </div>
                <div>
                  <p className="text-xs text-zinc-500">Horizon</p>
                  <p className="text-white">{policy.prediction.horizon_minutes} min</p>
                </div>
                <div>
                  <p className="text-xs text-zinc-500">Season</p>
                  <p className="text-white">{policy.prediction.season_length}h</p>
                </div>
                <div>
                  <p className="text-xs text-zinc-500">MAPE</p>
                  <p className="text-emerald-400">4.2%</p>
                </div>
              </div>
            </div>
          )}

          {/* Cost Panel */}
          {policy.cost_optimization && (
            <div className="glass p-6">
              <h3 className="text-sm font-medium text-zinc-400 mb-3">Cost Optimization</h3>
              <div className="grid grid-cols-2 gap-3 text-sm">
                <div>
                  <p className="text-xs text-zinc-500">Spot Instances</p>
                  <p className="text-white">{policy.cost_optimization.prefer_spot ? 'Preferred' : 'Disabled'}</p>
                </div>
                <div>
                  <p className="text-xs text-zinc-500">Max Spot %</p>
                  <p className="text-white">{policy.cost_optimization.max_spot_percentage}%</p>
                </div>
                <div>
                  <p className="text-xs text-zinc-500">Hourly Cost</p>
                  <p className="text-white">${state.cost_per_hour}</p>
                </div>
                <div>
                  <p className="text-xs text-zinc-500">Monthly Est.</p>
                  <p className="text-white">${(parseFloat(state.cost_per_hour) * 730).toFixed(2)}</p>
                </div>
              </div>
            </div>
          )}

          {/* Policies */}
          <div className="glass p-6">
            <h3 className="text-sm font-medium text-zinc-400 mb-3">Scaling Policies</h3>
            <div className="grid grid-cols-2 gap-3 text-sm">
              <div>
                <p className="text-xs text-zinc-500">Cooldown</p>
                <p className="text-white">{policy.policies?.cooldown_seconds ?? 300}s</p>
              </div>
              <div>
                <p className="text-xs text-zinc-500">Max Scale Up</p>
                <p className="text-white">{policy.policies?.max_scale_up_percent ?? 100}%</p>
              </div>
              <div>
                <p className="text-xs text-zinc-500">Max Scale Down</p>
                <p className="text-white">{policy.policies?.max_scale_down_percent ?? 50}%</p>
              </div>
              <div>
                <p className="text-xs text-zinc-500">Last Scale</p>
                <p className="text-white text-xs">{formatTimestamp(state.last_scale_time)}</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
