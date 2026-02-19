'use client';

import { AreaChart, Area, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, Legend } from 'recharts';
import { ScalingEvent } from '@/lib/api';

interface ReplicaChartProps {
  events: ScalingEvent[];
  title?: string;
}

export function ReplicaChart({ events, title = 'Replica Count Over Time' }: ReplicaChartProps) {
  const data = events.map((e) => ({
    time: new Date(e.timestamp).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }),
    current: e.from_replicas,
    desired: e.to_replicas,
    load: Math.round(e.signal_values?.cpu_utilization ?? 0),
  }));

  return (
    <div className="glass p-6">
      <h3 className="mb-4 text-sm font-medium text-zinc-400">{title}</h3>
      <div className="h-72">
        <ResponsiveContainer width="100%" height="100%">
          <AreaChart data={data} margin={{ top: 5, right: 10, left: 0, bottom: 5 }}>
            <defs>
              <linearGradient id="colorCurrent" x1="0" y1="0" x2="0" y2="1">
                <stop offset="5%" stopColor="#3478ff" stopOpacity={0.3} />
                <stop offset="95%" stopColor="#3478ff" stopOpacity={0} />
              </linearGradient>
              <linearGradient id="colorDesired" x1="0" y1="0" x2="0" y2="1">
                <stop offset="5%" stopColor="#34d399" stopOpacity={0.3} />
                <stop offset="95%" stopColor="#34d399" stopOpacity={0} />
              </linearGradient>
            </defs>
            <CartesianGrid strokeDasharray="3 3" stroke="#1e1e2e" />
            <XAxis dataKey="time" tick={{ fill: '#71717a', fontSize: 11 }} tickLine={false} />
            <YAxis tick={{ fill: '#71717a', fontSize: 11 }} tickLine={false} />
            <Tooltip
              contentStyle={{
                backgroundColor: '#111118',
                border: '1px solid rgba(255,255,255,0.1)',
                borderRadius: '8px',
                color: '#e4e4e7',
              }}
            />
            <Legend wrapperStyle={{ color: '#71717a', fontSize: 12 }} />
            <Area type="stepAfter" dataKey="current" stroke="#3478ff" fill="url(#colorCurrent)" name="Current" />
            <Area type="stepAfter" dataKey="desired" stroke="#34d399" fill="url(#colorDesired)" name="Desired" />
          </AreaChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
}
