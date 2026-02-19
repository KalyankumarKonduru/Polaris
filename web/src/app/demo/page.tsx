'use client';

import { DemoControls } from '@/components/demo-controls';

export default function DemoPage() {
  return (
    <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 py-8 space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-white">Demo Control Panel</h1>
        <p className="text-sm text-zinc-400 mt-1">
          Run a time-compressed simulation to see Polaris in action. 5 minutes real time = 24 hours simulated.
        </p>
      </div>

      <DemoControls />

      {/* Explanation */}
      <div className="glass p-6">
        <h3 className="text-sm font-medium text-zinc-400 mb-3">How the Demo Works</h3>
        <div className="grid grid-cols-1 md:grid-cols-3 gap-6 text-sm">
          <div>
            <h4 className="font-medium text-white mb-1">Traffic Patterns</h4>
            <p className="text-zinc-400">
              <strong className="text-zinc-300">Daily:</strong> Sine wave peaking at 2 PM. {' '}
              <strong className="text-zinc-300">Spike:</strong> Daily + random bursts. {' '}
              <strong className="text-zinc-300">Ramp:</strong> Steady increase over 24h. {' '}
              <strong className="text-zinc-300">Weekend:</strong> 40% of weekday traffic.
            </p>
          </div>
          <div>
            <h4 className="font-medium text-white mb-1">Time Compression</h4>
            <p className="text-zinc-400">
              At 50x speed, each real second simulates ~1 minute. A full 24-hour cycle
              completes in about 5 real minutes. The chart shows the autoscaler responding
              to changing load patterns in real time.
            </p>
          </div>
          <div>
            <h4 className="font-medium text-white mb-1">Scaling Logic</h4>
            <p className="text-zinc-400">
              The simulator uses the same scaling algorithm as the production controller:
              target utilization of 50%, clamped between min/max replicas, with cooldown
              periods between scaling decisions.
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}
