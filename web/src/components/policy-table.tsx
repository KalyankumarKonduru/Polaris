'use client';

import Link from 'next/link';
import { ScalingPolicy } from '@/lib/api';
import { statusBadge } from '@/lib/utils';

interface PolicyTableProps {
  policies: ScalingPolicy[];
}

export function PolicyTable({ policies }: PolicyTableProps) {
  return (
    <div className="glass overflow-hidden">
      <table className="w-full text-sm">
        <thead>
          <tr className="border-b border-white/10 text-left text-zinc-400">
            <th className="px-6 py-4 font-medium">Policy</th>
            <th className="px-6 py-4 font-medium">Target</th>
            <th className="px-6 py-4 font-medium">Replicas</th>
            <th className="px-6 py-4 font-medium">Status</th>
            <th className="px-6 py-4 font-medium">Signals</th>
            <th className="px-6 py-4 font-medium">Prediction</th>
            <th className="px-6 py-4 font-medium">Cost/hr</th>
          </tr>
        </thead>
        <tbody>
          {policies.map((p) => {
            const current = p.status?.current_replicas ?? 0;
            const desired = p.status?.desired_replicas ?? 0;
            const badge = statusBadge(current, desired);
            return (
              <tr
                key={`${p.namespace}/${p.name}`}
                className="border-b border-white/5 transition-colors hover:bg-white/5"
              >
                <td className="px-6 py-4">
                  <Link href={`/policies/${p.name}/`} className="font-medium text-white hover:text-polaris-400 transition-colors">
                    {p.name}
                  </Link>
                  <p className="text-xs text-zinc-500">{p.namespace}</p>
                </td>
                <td className="px-6 py-4 text-zinc-300">
                  {p.target_ref.kind}/{p.target_ref.name}
                </td>
                <td className="px-6 py-4">
                  <span className="font-mono text-white">{current}</span>
                  {current !== desired && (
                    <span className="text-zinc-500"> {'\u2192'} <span className="text-amber-400">{desired}</span></span>
                  )}
                  <span className="text-zinc-600"> / {p.max_replicas}</span>
                </td>
                <td className="px-6 py-4">
                  <span className={`inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-medium ${badge.color}`}>
                    {badge.label}
                  </span>
                </td>
                <td className="px-6 py-4">
                  <div className="flex gap-1">
                    {p.signals.map((s, i) => (
                      <span key={i} className="rounded bg-white/10 px-1.5 py-0.5 text-xs text-zinc-300">
                        {s.type}
                      </span>
                    ))}
                  </div>
                </td>
                <td className="px-6 py-4">
                  {p.prediction?.enabled ? (
                    <span className="text-emerald-400 text-xs">Enabled</span>
                  ) : (
                    <span className="text-zinc-600 text-xs">Off</span>
                  )}
                </td>
                <td className="px-6 py-4 font-mono text-zinc-300">
                  ${p.status?.cost_per_hour ?? '0.00'}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
