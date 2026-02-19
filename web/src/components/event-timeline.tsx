import { ScalingEvent } from '@/lib/api';
import { formatTimestamp } from '@/lib/utils';

interface EventTimelineProps {
  events: ScalingEvent[];
}

export function EventTimeline({ events }: EventTimelineProps) {
  return (
    <div className="glass p-6">
      <h3 className="mb-4 text-sm font-medium text-zinc-400">Scaling Event Timeline</h3>
      <div className="max-h-96 overflow-y-auto space-y-3">
        {events.length === 0 && (
          <p className="text-sm text-zinc-500 text-center py-8">No scaling events yet</p>
        )}
        {events.map((event) => {
          const isScaleUp = event.to_replicas > event.from_replicas;
          return (
            <div key={event.id} className="flex gap-3 rounded-lg bg-white/5 p-3">
              <div className={`mt-1 flex h-6 w-6 shrink-0 items-center justify-center rounded-full ${isScaleUp ? 'bg-amber-500/20' : 'bg-blue-500/20'}`}>
                <span className={`text-xs ${isScaleUp ? 'text-amber-400' : 'text-blue-400'}`}>
                  {isScaleUp ? '\u2191' : '\u2193'}
                </span>
              </div>
              <div className="flex-1 min-w-0">
                <div className="flex items-center justify-between">
                  <span className="text-sm font-medium text-white">
                    {event.from_replicas} {'\u2192'} {event.to_replicas} replicas
                  </span>
                  <span className="text-xs text-zinc-500">{formatTimestamp(event.timestamp)}</span>
                </div>
                <p className="text-xs text-zinc-400 mt-0.5">{event.reason}</p>
                {event.cost_per_hour > 0 && (
                  <p className="text-xs text-zinc-500 mt-0.5">
                    Cost: ${event.cost_per_hour.toFixed(3)}/hr
                  </p>
                )}
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}
