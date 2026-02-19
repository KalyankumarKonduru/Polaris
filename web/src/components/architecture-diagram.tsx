'use client';

import { useState } from 'react';

interface ComponentInfo {
  id: string;
  label: string;
  description: string;
  code: string;
  x: number;
  y: number;
  w: number;
  h: number;
  color: string;
}

const components: ComponentInfo[] = [
  {
    id: 'signals',
    label: 'Signal Collectors',
    description: 'Collects metrics from Prometheus, Kafka queue depth, and HTTP endpoints. Each signal type implements the SignalCollector interface and is weighted for aggregation.',
    code: `type SignalCollector interface {
    Type() SignalType
    Collect(ctx, config) (float64, error)
}`,
    x: 40, y: 60, w: 160, h: 60, color: '#3478ff',
  },
  {
    id: 'aggregator',
    label: 'Aggregator',
    description: 'Weighted aggregation of multiple signal sources. Collects all signals concurrently and computes a single composite metric value.',
    code: `type Aggregator interface {
    Aggregate(ctx, signals) (float64, []SignalResult, error)
}`,
    x: 260, y: 60, w: 140, h: 60, color: '#8b5cf6',
  },
  {
    id: 'prediction',
    label: 'Prediction Engine',
    description: 'Holt-Winters triple exponential smoothing for time-series forecasting. Predicts load 15 minutes ahead using 14 days of historical data with 24-hour seasonality.',
    code: `type Predictor interface {
    Predict(ctx, key, horizon) (float64, error)
    RecordObservation(ctx, key, value) error
}`,
    x: 260, y: 160, w: 140, h: 60, color: '#f59e0b',
  },
  {
    id: 'policy',
    label: 'Policy Engine',
    description: 'Enforces scaling constraints: cooldown periods, max scale-up/down percentages, and cron-based schedule overrides. Prevents flapping.',
    code: `type Engine interface {
    Evaluate(policy, current, desired, lastScale) Decision
}`,
    x: 460, y: 110, w: 140, h: 60, color: '#10b981',
  },
  {
    id: 'cost',
    label: 'Cost Optimizer',
    description: 'GCP-aware cost optimization. Ranks node pools by cost efficiency, prefers spot instances when configured, and estimates hourly costs.',
    code: `type CostOptimizer interface {
    RankNodePools(ctx, config) ([]NodePoolRanking, error)
    EstimateCost(ctx, replicas, deployment) (float64, error)
}`,
    x: 460, y: 210, w: 140, h: 60, color: '#06b6d4',
  },
  {
    id: 'controller',
    label: 'Controller',
    description: 'The reconciliation loop. Watches ScalingPolicy CRDs, orchestrates signals -> aggregation -> prediction -> policy -> scaling on every cycle.',
    code: `func (r *Reconciler) Reconcile(ctx, req) (Result, error) {
    // 1. Fetch policy  2. Get current replicas
    // 3. Collect signals  4. Predict load
    // 5. Apply policy  6. Scale  7. Record event
}`,
    x: 260, y: 280, w: 140, h: 60, color: '#ef4444',
  },
  {
    id: 'scaler',
    label: 'K8s Scaler',
    description: 'Scales Deployments and StatefulSets via the Kubernetes API. Gets current replica counts and applies desired replica changes.',
    code: `type Scaler interface {
    Scale(ctx, target, namespace, replicas) error
    GetCurrentReplicas(ctx, target, namespace) (int32, error)
}`,
    x: 460, y: 310, w: 140, h: 60, color: '#ec4899',
  },
  {
    id: 'eventstore',
    label: 'Event Store',
    description: 'Persists scaling decisions for audit and history. PostgreSQL-backed in production, in-memory circular buffer for demo mode.',
    code: `type EventStore interface {
    RecordEvent(ctx, event) error
    ListEvents(ctx, name, ns, from, to, limit) ([]ScalingEvent, error)
}`,
    x: 40, y: 280, w: 160, h: 60, color: '#a855f7',
  },
];

const arrows = [
  { from: 'signals', to: 'aggregator' },
  { from: 'aggregator', to: 'policy' },
  { from: 'prediction', to: 'policy' },
  { from: 'policy', to: 'scaler' },
  { from: 'cost', to: 'policy' },
  { from: 'controller', to: 'scaler' },
  { from: 'controller', to: 'eventstore' },
];

function getCenter(c: ComponentInfo) {
  return { x: c.x + c.w / 2, y: c.y + c.h / 2 };
}

export function ArchitectureDiagram() {
  const [selected, setSelected] = useState<ComponentInfo | null>(null);

  return (
    <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <div className="lg:col-span-2 glass p-6">
        <h3 className="text-sm font-medium text-zinc-400 mb-4">System Architecture</h3>
        <svg viewBox="0 0 660 400" className="w-full h-auto">
          {/* Arrows */}
          {arrows.map((arrow) => {
            const from = components.find((c) => c.id === arrow.from)!;
            const to = components.find((c) => c.id === arrow.to)!;
            const fc = getCenter(from);
            const tc = getCenter(to);
            return (
              <line
                key={`${arrow.from}-${arrow.to}`}
                x1={fc.x} y1={fc.y} x2={tc.x} y2={tc.y}
                stroke="#333" strokeWidth="2" markerEnd="url(#arrowhead)"
                className="transition-all duration-300"
                style={{
                  stroke: selected?.id === arrow.from || selected?.id === arrow.to ? '#3478ff' : '#333',
                  strokeWidth: selected?.id === arrow.from || selected?.id === arrow.to ? 3 : 2,
                }}
              />
            );
          })}
          <defs>
            <marker id="arrowhead" markerWidth="10" markerHeight="7" refX="10" refY="3.5" orient="auto">
              <polygon points="0 0, 10 3.5, 0 7" fill="#555" />
            </marker>
          </defs>

          {/* Components */}
          {components.map((comp) => (
            <g
              key={comp.id}
              onClick={() => setSelected(selected?.id === comp.id ? null : comp)}
              className="cursor-pointer"
            >
              <rect
                x={comp.x} y={comp.y} width={comp.w} height={comp.h}
                rx="8" ry="8"
                fill={selected?.id === comp.id ? comp.color + '40' : '#111118'}
                stroke={selected?.id === comp.id ? comp.color : '#1e1e2e'}
                strokeWidth={selected?.id === comp.id ? 2 : 1}
                className="transition-all duration-200"
              />
              <text
                x={comp.x + comp.w / 2} y={comp.y + comp.h / 2}
                textAnchor="middle" dominantBaseline="middle"
                fill="#e4e4e7" fontSize="12" fontWeight="500"
              >
                {comp.label}
              </text>
            </g>
          ))}
        </svg>
      </div>

      <div className="glass p-6">
        <h3 className="text-sm font-medium text-zinc-400 mb-4">
          {selected ? selected.label : 'Click a component'}
        </h3>
        {selected ? (
          <>
            <p className="text-sm text-zinc-300 mb-4">{selected.description}</p>
            <div className="rounded-lg bg-black/50 p-4">
              <pre className="text-xs text-zinc-300 font-mono whitespace-pre-wrap">{selected.code}</pre>
            </div>
          </>
        ) : (
          <p className="text-sm text-zinc-500">Click any component in the diagram to see its description and interface definition.</p>
        )}
      </div>
    </div>
  );
}
