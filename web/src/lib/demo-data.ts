import { ScalingPolicy, ScalingEvent, ScalingState, SignalStatus } from './api';

// Demo data used when the API is not available (static export mode).

function makeSignalStatus(hour: number): SignalStatus[] {
  const cpuBase = 30 + 40 * Math.sin((hour - 6) * Math.PI / 12);
  return [
    { type: 'prometheus', name: 'cpu_utilization', current_value: Math.round(cpuBase * 10) / 10, healthy: true, error: '' },
    { type: 'prometheus', name: 'requests_per_second', current_value: Math.round(cpuBase * 15), healthy: true, error: '' },
    { type: 'queue', name: 'kafka:orders', current_value: Math.round(cpuBase * 3), healthy: true, error: '' },
  ];
}

export const demoPolicies: ScalingPolicy[] = [
  {
    name: 'web-frontend',
    namespace: 'production',
    target_ref: { api_version: 'apps/v1', kind: 'Deployment', name: 'web-frontend' },
    min_replicas: 3,
    max_replicas: 25,
    signals: [
      { type: 'prometheus', query: 'rate(http_requests_total[5m])', source: '', topic: '', consumer_group: '', url: '', json_path: '', target_value: 50, target_depth: 0, weight: 0.7 },
      { type: 'prometheus', query: 'avg(container_cpu_usage_seconds)', source: '', topic: '', consumer_group: '', url: '', json_path: '', target_value: 70, target_depth: 0, weight: 0.3 },
    ],
    prediction: { enabled: true, lookback_days: 14, horizon_minutes: 15, season_length: 24 },
    cost_optimization: { prefer_spot: true, max_spot_percentage: 60 },
    policies: { cooldown_seconds: 300, max_scale_up_percent: 100, max_scale_down_percent: 50, schedules: [] },
    status: { current_replicas: 8, desired_replicas: 8, last_scale_time: new Date(Date.now() - 600000).toISOString(), active_signals: makeSignalStatus(14), predicted_load: 62.5, cost_per_hour: '0.28' },
  },
  {
    name: 'api-gateway',
    namespace: 'production',
    target_ref: { api_version: 'apps/v1', kind: 'Deployment', name: 'api-gateway' },
    min_replicas: 2,
    max_replicas: 15,
    signals: [
      { type: 'prometheus', query: 'rate(grpc_requests_total[5m])', source: '', topic: '', consumer_group: '', url: '', json_path: '', target_value: 100, target_depth: 0, weight: 1.0 },
    ],
    prediction: { enabled: true, lookback_days: 7, horizon_minutes: 10, season_length: 24 },
    cost_optimization: { prefer_spot: false, max_spot_percentage: 30 },
    policies: { cooldown_seconds: 180, max_scale_up_percent: 50, max_scale_down_percent: 25, schedules: [] },
    status: { current_replicas: 5, desired_replicas: 6, last_scale_time: new Date(Date.now() - 120000).toISOString(), active_signals: makeSignalStatus(14), predicted_load: 78.2, cost_per_hour: '0.18' },
  },
  {
    name: 'order-processor',
    namespace: 'production',
    target_ref: { api_version: 'apps/v1', kind: 'Deployment', name: 'order-processor' },
    min_replicas: 2,
    max_replicas: 20,
    signals: [
      { type: 'queue', query: '', source: 'kafka', topic: 'orders', consumer_group: 'order-processor-cg', url: '', json_path: '', target_value: 0, target_depth: 100, weight: 1.0 },
    ],
    prediction: { enabled: false, lookback_days: 0, horizon_minutes: 0, season_length: 0 },
    cost_optimization: { prefer_spot: true, max_spot_percentage: 80 },
    policies: { cooldown_seconds: 60, max_scale_up_percent: 200, max_scale_down_percent: 50, schedules: [] },
    status: { current_replicas: 4, desired_replicas: 4, last_scale_time: new Date(Date.now() - 1800000).toISOString(), active_signals: makeSignalStatus(14), predicted_load: 0, cost_per_hour: '0.14' },
  },
  {
    name: 'ml-inference',
    namespace: 'ml',
    target_ref: { api_version: 'apps/v1', kind: 'Deployment', name: 'ml-inference' },
    min_replicas: 1,
    max_replicas: 10,
    signals: [
      { type: 'http', query: '', source: '', topic: '', consumer_group: '', url: 'http://ml-metrics:9090/gpu_util', json_path: '$.gpu_utilization', target_value: 80, target_depth: 0, weight: 1.0 },
    ],
    prediction: { enabled: true, lookback_days: 7, horizon_minutes: 30, season_length: 24 },
    cost_optimization: { prefer_spot: false, max_spot_percentage: 0 },
    policies: { cooldown_seconds: 600, max_scale_up_percent: 100, max_scale_down_percent: 25, schedules: [{ name: 'business-hours', cron: '0 8 * * 1-5', duration: '12h', min_replicas: 3, max_replicas: 10 }] },
    status: { current_replicas: 3, desired_replicas: 3, last_scale_time: new Date(Date.now() - 3600000).toISOString(), active_signals: makeSignalStatus(14), predicted_load: 55.0, cost_per_hour: '0.42' },
  },
];

export function generateDemoHistory(policyName: string, count: number): ScalingEvent[] {
  const events: ScalingEvent[] = [];
  const now = Date.now();
  let replicas = 3;

  for (let i = count - 1; i >= 0; i--) {
    const ts = now - i * 300000; // 5 min intervals
    const hour = new Date(ts).getHours();
    const load = 30 + 40 * Math.sin((hour - 6) * Math.PI / 12) + (Math.random() - 0.5) * 20;
    const newReplicas = Math.max(2, Math.min(20, Math.round(load / 10)));

    if (newReplicas !== replicas) {
      events.push({
        id: `demo-${policyName}-${i}`,
        policy_name: policyName,
        policy_namespace: 'production',
        timestamp: new Date(ts).toISOString(),
        from_replicas: replicas,
        to_replicas: newReplicas,
        reason: `load=${load.toFixed(1)} target=50.0`,
        signal_values: { cpu_utilization: Math.round(load * 10) / 10, rps: Math.round(load * 15) },
        predicted_load: load * 1.1,
        cost_per_hour: newReplicas * 0.035,
      });
      replicas = newReplicas;
    }
  }

  return events.reverse();
}

export function generateDemoState(policy: ScalingPolicy): ScalingState {
  return {
    current_replicas: policy.status?.current_replicas ?? 3,
    desired_replicas: policy.status?.desired_replicas ?? 3,
    last_scale_time: policy.status?.last_scale_time ?? null,
    active_signals: policy.status?.active_signals ?? [],
    predicted_load: policy.status?.predicted_load ?? 0,
    cost_per_hour: policy.status?.cost_per_hour ?? '0.00',
  };
}
