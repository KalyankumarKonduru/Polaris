'use client';

import { ApiExplorerView } from '@/components/api-explorer';

export default function ApiExplorerPage() {
  return (
    <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8 py-8 space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-white">API Explorer</h1>
        <p className="text-sm text-zinc-400 mt-1">
          The REST API gateway proxies all requests to the gRPC PolarisService. Base URL: <code className="text-polaris-400">http://localhost:8091</code>
        </p>
      </div>

      <ApiExplorerView />
    </div>
  );
}
