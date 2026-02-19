import { cn } from '@/lib/utils';
import { SignalStatus } from '@/lib/api';

interface SignalGaugeProps {
  signal: SignalStatus;
}

export function SignalGauge({ signal }: SignalGaugeProps) {
  const maxValue = signal.type === 'queue' ? 500 : 100;
  const percentage = Math.min(100, (signal.current_value / maxValue) * 100);
  const color = percentage > 80 ? 'text-red-400' : percentage > 60 ? 'text-amber-400' : 'text-emerald-400';
  const barColor = percentage > 80 ? 'bg-red-500' : percentage > 60 ? 'bg-amber-500' : 'bg-emerald-500';

  return (
    <div className="glass p-4">
      <div className="flex items-center justify-between mb-2">
        <div>
          <p className="text-sm font-medium text-white">{signal.name}</p>
          <p className="text-xs text-zinc-500">{signal.type}</p>
        </div>
        <div className="flex items-center gap-2">
          <span className={cn('text-lg font-mono font-bold', color)}>
            {signal.current_value.toFixed(1)}
          </span>
          {signal.healthy ? (
            <span className="h-2 w-2 rounded-full bg-emerald-400" />
          ) : (
            <span className="h-2 w-2 rounded-full bg-red-400" />
          )}
        </div>
      </div>
      <div className="h-2 overflow-hidden rounded-full bg-white/10">
        <div
          className={cn('h-full rounded-full transition-all duration-500', barColor)}
          style={{ width: `${percentage}%` }}
        />
      </div>
    </div>
  );
}
