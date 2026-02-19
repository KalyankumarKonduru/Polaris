'use client';

import { useState, useEffect, useCallback, useRef } from 'react';
import { AreaChart, Area, LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, Legend } from 'recharts';

type Pattern = 'daily' | 'spike' | 'ramp' | 'weekend';

interface DataPoint {
  time: string;
  load: number;
  replicas: number;
  predicted: number;
  cost: number;
}

const presets = [
  { name: 'Burst Protection', pattern: 'spike' as Pattern, speed: 10, description: 'Handles sudden traffic spikes with rapid scale-up' },
  { name: 'Predictive Scaling', pattern: 'daily' as Pattern, speed: 50, description: 'Uses Holt-Winters to pre-scale before peak hours' },
  { name: 'Cost Optimization', pattern: 'weekend' as Pattern, speed: 50, description: 'Reduces replicas during low-traffic weekends' },
];

function generateLoad(hour: number, pattern: Pattern): number {
  const base = 20;
  const peak = 95;
  switch (pattern) {
    case 'daily': {
      const rad = (hour - 14) * Math.PI / 12;
      return base + (peak - base) * (1 + Math.cos(rad)) / 2 + (Math.random() - 0.5) * 8;
    }
    case 'spike': {
      const daily = base + (peak - base) * (1 + Math.cos((hour - 14) * Math.PI / 12)) / 2;
      return Math.random() < 0.08 ? Math.min(peak, daily + (peak - base) * 0.6) : daily + (Math.random() - 0.5) * 8;
    }
    case 'ramp':
      return base + (peak - base) * (hour / 24) + (Math.random() - 0.5) * 5;
    case 'weekend': {
      const dailyBase = base + (peak - base) * (1 + Math.cos((hour - 14) * Math.PI / 12)) / 2;
      return dailyBase * 0.5 + (Math.random() - 0.5) * 5;
    }
    default:
      return base;
  }
}

export function DemoControls() {
  const [running, setRunning] = useState(false);
  const [pattern, setPattern] = useState<Pattern>('daily');
  const [speed, setSpeed] = useState(10);
  const [data, setData] = useState<DataPoint[]>([]);
  const simHourRef = useRef(0);

  const reset = useCallback(() => {
    setData([]);
    simHourRef.current = 0;
    setRunning(false);
  }, []);

  useEffect(() => {
    if (!running) return;

    const intervalMs = Math.max(100, 1000 / speed);
    const interval = setInterval(() => {
      simHourRef.current = (simHourRef.current + 0.1) % 24;
      const hour = simHourRef.current;
      const load = generateLoad(hour, pattern);
      const replicas = Math.max(2, Math.min(20, Math.round(load / 10)));
      const predicted = load * 1.1 + (Math.random() - 0.5) * 5;
      const cost = replicas * 0.035;

      setData((prev) => {
        const next = [...prev, {
          time: `${Math.floor(hour).toString().padStart(2, '0')}:${Math.floor((hour % 1) * 60).toString().padStart(2, '0')}`,
          load: Math.round(load * 10) / 10,
          replicas,
          predicted: Math.round(predicted * 10) / 10,
          cost: Math.round(cost * 1000) / 1000,
        }];
        return next.length > 200 ? next.slice(-200) : next;
      });
    }, intervalMs);

    return () => clearInterval(interval);
  }, [running, pattern, speed]);

  return (
    <div className="space-y-6">
      {/* Controls */}
      <div className="glass p-6">
        <div className="flex flex-wrap items-center gap-4">
          <button
            onClick={() => setRunning(!running)}
            className={`rounded-lg px-4 py-2 text-sm font-medium transition-colors ${
              running
                ? 'bg-red-500/20 text-red-400 border border-red-500/30 hover:bg-red-500/30'
                : 'bg-emerald-500/20 text-emerald-400 border border-emerald-500/30 hover:bg-emerald-500/30'
            }`}
          >
            {running ? 'Pause' : 'Start'}
          </button>
          <button
            onClick={reset}
            className="rounded-lg border border-white/10 bg-white/5 px-4 py-2 text-sm font-medium text-zinc-300 hover:bg-white/10 transition-colors"
          >
            Reset
          </button>

          <div className="h-6 w-px bg-white/10" />

          <div className="flex items-center gap-2">
            <span className="text-xs text-zinc-500">Speed:</span>
            {[1, 5, 10, 50].map((s) => (
              <button
                key={s}
                onClick={() => setSpeed(s)}
                className={`rounded px-2 py-1 text-xs font-mono transition-colors ${
                  speed === s
                    ? 'bg-polaris-600/30 text-polaris-400 border border-polaris-500/30'
                    : 'bg-white/5 text-zinc-400 hover:bg-white/10'
                }`}
              >
                {s}x
              </button>
            ))}
          </div>

          <div className="h-6 w-px bg-white/10" />

          <div className="flex items-center gap-2">
            <span className="text-xs text-zinc-500">Pattern:</span>
            {(['daily', 'spike', 'ramp', 'weekend'] as Pattern[]).map((p) => (
              <button
                key={p}
                onClick={() => setPattern(p)}
                className={`rounded px-2 py-1 text-xs capitalize transition-colors ${
                  pattern === p
                    ? 'bg-polaris-600/30 text-polaris-400 border border-polaris-500/30'
                    : 'bg-white/5 text-zinc-400 hover:bg-white/10'
                }`}
              >
                {p}
              </button>
            ))}
          </div>
        </div>
      </div>

      {/* Presets */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        {presets.map((preset) => (
          <button
            key={preset.name}
            onClick={() => {
              setPattern(preset.pattern);
              setSpeed(preset.speed);
              reset();
              setTimeout(() => setRunning(true), 100);
            }}
            className="glass p-4 text-left hover:border-polaris-500/30 transition-colors"
          >
            <p className="text-sm font-medium text-white">{preset.name}</p>
            <p className="text-xs text-zinc-500 mt-1">{preset.description}</p>
          </button>
        ))}
      </div>

      {/* Charts */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="glass p-6">
          <h3 className="text-sm font-medium text-zinc-400 mb-4">Traffic Load & Prediction</h3>
          <div className="h-64">
            <ResponsiveContainer width="100%" height="100%">
              <LineChart data={data}>
                <CartesianGrid strokeDasharray="3 3" stroke="#1e1e2e" />
                <XAxis dataKey="time" tick={{ fill: '#71717a', fontSize: 10 }} tickLine={false} />
                <YAxis tick={{ fill: '#71717a', fontSize: 10 }} tickLine={false} />
                <Tooltip contentStyle={{ backgroundColor: '#111118', border: '1px solid rgba(255,255,255,0.1)', borderRadius: '8px', color: '#e4e4e7' }} />
                <Legend wrapperStyle={{ fontSize: 12 }} />
                <Line type="monotone" dataKey="load" stroke="#3478ff" strokeWidth={2} dot={false} name="Actual Load" />
                <Line type="monotone" dataKey="predicted" stroke="#f59e0b" strokeWidth={1} strokeDasharray="5 5" dot={false} name="Predicted" />
              </LineChart>
            </ResponsiveContainer>
          </div>
        </div>

        <div className="glass p-6">
          <h3 className="text-sm font-medium text-zinc-400 mb-4">Scaling Response</h3>
          <div className="h-64">
            <ResponsiveContainer width="100%" height="100%">
              <AreaChart data={data}>
                <defs>
                  <linearGradient id="colorReplicas" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="5%" stopColor="#10b981" stopOpacity={0.3} />
                    <stop offset="95%" stopColor="#10b981" stopOpacity={0} />
                  </linearGradient>
                </defs>
                <CartesianGrid strokeDasharray="3 3" stroke="#1e1e2e" />
                <XAxis dataKey="time" tick={{ fill: '#71717a', fontSize: 10 }} tickLine={false} />
                <YAxis tick={{ fill: '#71717a', fontSize: 10 }} tickLine={false} />
                <Tooltip contentStyle={{ backgroundColor: '#111118', border: '1px solid rgba(255,255,255,0.1)', borderRadius: '8px', color: '#e4e4e7' }} />
                <Legend wrapperStyle={{ fontSize: 12 }} />
                <Area type="stepAfter" dataKey="replicas" stroke="#10b981" fill="url(#colorReplicas)" name="Replicas" />
              </AreaChart>
            </ResponsiveContainer>
          </div>
        </div>
      </div>
    </div>
  );
}
