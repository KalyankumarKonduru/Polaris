const API_BASE = process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8091';

async function fetchAPI<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...options?.headers,
    },
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }));
    throw new Error(err.error || res.statusText);
  }
  if (res.status === 204) return {} as T;
  return res.json();
}

export interface ScalingPolicy {
  name: string;
  namespace: string;
  target_ref: { api_version: string; kind: string; name: string };
  min_replicas: number;
  max_replicas: number;
  signals: SignalConfig[];
  prediction: PredictionConfig | null;
  cost_optimization: CostOptimizationConfig | null;
  policies: ScalingPoliciesConfig | null;
  status: ScalingStatus | null;
}

export interface SignalConfig {
  type: string;
  query: string;
  source: string;
  topic: string;
  consumer_group: string;
  url: string;
  json_path: string;
  target_value: number;
  target_depth: number;
  weight: number;
}

export interface PredictionConfig {
  enabled: boolean;
  lookback_days: number;
  horizon_minutes: number;
  season_length: number;
}

export interface CostOptimizationConfig {
  prefer_spot: boolean;
  max_spot_percentage: number;
}

export interface ScalingPoliciesConfig {
  cooldown_seconds: number;
  max_scale_up_percent: number;
  max_scale_down_percent: number;
  schedules: SchedulePolicy[];
}

export interface SchedulePolicy {
  name: string;
  cron: string;
  duration: string;
  min_replicas: number;
  max_replicas: number;
}

export interface ScalingStatus {
  current_replicas: number;
  desired_replicas: number;
  last_scale_time: string | null;
  active_signals: SignalStatus[];
  predicted_load: number;
  cost_per_hour: string;
}

export interface SignalStatus {
  type: string;
  name: string;
  current_value: number;
  healthy: boolean;
  error: string;
}

export interface ScalingState {
  current_replicas: number;
  desired_replicas: number;
  last_scale_time: string | null;
  active_signals: SignalStatus[];
  predicted_load: number;
  cost_per_hour: string;
}

export interface ScalingEvent {
  id: string;
  policy_name: string;
  policy_namespace: string;
  timestamp: string;
  from_replicas: number;
  to_replicas: number;
  reason: string;
  signal_values: Record<string, number>;
  predicted_load: number;
  cost_per_hour: number;
}

export interface OverrideResponse {
  accepted: boolean;
  message: string;
}

export const api = {
  listPolicies: (namespace?: string) =>
    fetchAPI<{ policies: ScalingPolicy[] }>(
      `/api/v1/policies${namespace ? `?namespace=${namespace}` : ''}`
    ),

  getPolicy: (name: string, namespace = 'default') =>
    fetchAPI<ScalingPolicy>(`/api/v1/policies/${name}?namespace=${namespace}`),

  createPolicy: (policy: Partial<ScalingPolicy>) =>
    fetchAPI<ScalingPolicy>('/api/v1/policies', {
      method: 'POST',
      body: JSON.stringify(policy),
    }),

  updatePolicy: (name: string, policy: Partial<ScalingPolicy>) =>
    fetchAPI<ScalingPolicy>(`/api/v1/policies/${name}`, {
      method: 'PUT',
      body: JSON.stringify(policy),
    }),

  deletePolicy: (name: string, namespace = 'default') =>
    fetchAPI<void>(`/api/v1/policies/${name}?namespace=${namespace}`, {
      method: 'DELETE',
    }),

  getState: (name: string, namespace = 'default') =>
    fetchAPI<ScalingState>(`/api/v1/policies/${name}/state?namespace=${namespace}`),

  getHistory: (name: string, namespace = 'default', limit = 100) =>
    fetchAPI<{ events: ScalingEvent[] }>(
      `/api/v1/policies/${name}/history?namespace=${namespace}&limit=${limit}`
    ),

  triggerOverride: (name: string, replicas: number, duration: string, reason: string) =>
    fetchAPI<OverrideResponse>(`/api/v1/policies/${name}/override`, {
      method: 'POST',
      body: JSON.stringify({ replicas, duration, reason }),
    }),

  alertmanagerWebhook: (payload: unknown) =>
    fetchAPI<{ processed: boolean; message: string }>('/api/v1/webhooks/alertmanager', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
};
