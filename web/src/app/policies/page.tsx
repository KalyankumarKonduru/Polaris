'use client';

import { PolicyTable } from '@/components/policy-table';
import { demoPolicies } from '@/lib/demo-data';

export default function PoliciesPage() {
  return (
    <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 py-8 space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-white">Scaling Policies</h1>
          <p className="text-sm text-zinc-400 mt-1">Manage and monitor all ScalingPolicy custom resources</p>
        </div>
        <div className="flex items-center gap-2">
          <span className="text-sm text-zinc-400">{demoPolicies.length} policies</span>
        </div>
      </div>
      <PolicyTable policies={demoPolicies} />
    </div>
  );
}
