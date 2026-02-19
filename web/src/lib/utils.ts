import { clsx, type ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

export function formatTimestamp(ts: string | null): string {
  if (!ts) return 'N/A';
  return new Date(ts).toLocaleString();
}

export function statusColor(current: number, desired: number): string {
  if (current === desired) return 'text-emerald-400';
  if (Math.abs(current - desired) > 3) return 'text-red-400';
  return 'text-amber-400';
}

export function statusBadge(current: number, desired: number): { label: string; color: string } {
  if (current === desired) return { label: 'Healthy', color: 'bg-emerald-500/20 text-emerald-400 border-emerald-500/30' };
  if (current < desired) return { label: 'Scaling Up', color: 'bg-amber-500/20 text-amber-400 border-amber-500/30' };
  return { label: 'Scaling Down', color: 'bg-blue-500/20 text-blue-400 border-blue-500/30' };
}
