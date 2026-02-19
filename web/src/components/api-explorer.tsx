'use client';

import { useState } from 'react';

interface Endpoint {
  method: string;
  path: string;
  description: string;
  request?: string;
  response: string;
  curl: string;
  go: string;
  python: string;
}

const endpoints: Endpoint[] = [
  {
    method: 'GET',
    path: '/api/v1/policies',
    description: 'List all scaling policies across namespaces',
    response: `{
  "policies": [{
    "name": "web-frontend",
    "namespace": "production",
    "min_replicas": 3,
    "max_replicas": 25,
    "status": { "current_replicas": 8, "desired_replicas": 8 }
  }]
}`,
    curl: `curl -s http://localhost:8091/api/v1/policies | jq`,
    go: `resp, err := http.Get("http://localhost:8091/api/v1/policies")`,
    python: `resp = requests.get("http://localhost:8091/api/v1/policies")`,
  },
  {
    method: 'POST',
    path: '/api/v1/policies',
    description: 'Create a new scaling policy',
    request: `{
  "name": "web-frontend",
  "namespace": "production",
  "target_ref": { "api_version": "apps/v1", "kind": "Deployment", "name": "web-frontend" },
  "min_replicas": 2, "max_replicas": 20,
  "signals": [{ "type": "prometheus", "query": "rate(http_requests_total[5m])", "target_value": 50, "weight": 1.0 }]
}`,
    response: `{ "name": "web-frontend", "namespace": "production", ... }`,
    curl: `curl -X POST http://localhost:8091/api/v1/policies \\
  -H "Content-Type: application/json" \\
  -d '{"name":"web-frontend","namespace":"production",...}'`,
    go: `resp, err := http.Post("http://localhost:8091/api/v1/policies", "application/json", body)`,
    python: `resp = requests.post("http://localhost:8091/api/v1/policies", json=policy)`,
  },
  {
    method: 'GET',
    path: '/api/v1/policies/{name}',
    description: 'Get a specific scaling policy by name',
    response: `{ "name": "web-frontend", "namespace": "production", "min_replicas": 3, "max_replicas": 25, ... }`,
    curl: `curl -s http://localhost:8091/api/v1/policies/web-frontend?namespace=production | jq`,
    go: `resp, err := http.Get("http://localhost:8091/api/v1/policies/web-frontend?namespace=production")`,
    python: `resp = requests.get("http://localhost:8091/api/v1/policies/web-frontend", params={"namespace": "production"})`,
  },
  {
    method: 'PUT',
    path: '/api/v1/policies/{name}',
    description: 'Update an existing scaling policy',
    request: `{ "max_replicas": 30, "namespace": "production" }`,
    response: `{ "name": "web-frontend", "max_replicas": 30, ... }`,
    curl: `curl -X PUT http://localhost:8091/api/v1/policies/web-frontend \\
  -H "Content-Type: application/json" \\
  -d '{"max_replicas":30,"namespace":"production"}'`,
    go: `req, _ := http.NewRequest("PUT", ".../web-frontend", body)`,
    python: `resp = requests.put(".../web-frontend", json={"max_replicas": 30})`,
  },
  {
    method: 'DELETE',
    path: '/api/v1/policies/{name}',
    description: 'Delete a scaling policy',
    response: `204 No Content`,
    curl: `curl -X DELETE http://localhost:8091/api/v1/policies/web-frontend?namespace=production`,
    go: `req, _ := http.NewRequest("DELETE", ".../web-frontend?namespace=production", nil)`,
    python: `resp = requests.delete(".../web-frontend", params={"namespace": "production"})`,
  },
  {
    method: 'GET',
    path: '/api/v1/policies/{name}/state',
    description: 'Get current scaling state including replica counts and signal values',
    response: `{
  "current_replicas": 8, "desired_replicas": 8,
  "active_signals": [{ "type": "prometheus", "name": "cpu_utilization", "current_value": 62.5, "healthy": true }],
  "predicted_load": 68.3, "cost_per_hour": "0.28"
}`,
    curl: `curl -s http://localhost:8091/api/v1/policies/web-frontend/state | jq`,
    go: `resp, err := http.Get(".../web-frontend/state")`,
    python: `resp = requests.get(".../web-frontend/state")`,
  },
  {
    method: 'GET',
    path: '/api/v1/policies/{name}/history',
    description: 'Get scaling event history for audit and analysis',
    response: `{
  "events": [{
    "id": "evt-1", "from_replicas": 5, "to_replicas": 8,
    "reason": "load=75.2 target=50.0", "timestamp": "2026-02-19T14:30:00Z"
  }]
}`,
    curl: `curl -s "http://localhost:8091/api/v1/policies/web-frontend/history?limit=50" | jq`,
    go: `resp, err := http.Get(".../web-frontend/history?limit=50")`,
    python: `resp = requests.get(".../web-frontend/history", params={"limit": 50})`,
  },
  {
    method: 'POST',
    path: '/api/v1/policies/{name}/override',
    description: 'Trigger a manual scaling override',
    request: `{ "replicas": 15, "duration": "1h", "reason": "anticipated traffic spike" }`,
    response: `{ "accepted": true, "message": "Override applied: 15 replicas for 1h" }`,
    curl: `curl -X POST http://localhost:8091/api/v1/policies/web-frontend/override \\
  -H "Content-Type: application/json" \\
  -d '{"replicas":15,"duration":"1h","reason":"spike"}'`,
    go: `resp, err := http.Post(".../web-frontend/override", "application/json", body)`,
    python: `resp = requests.post(".../web-frontend/override", json={"replicas": 15, "duration": "1h"})`,
  },
  {
    method: 'POST',
    path: '/api/v1/webhooks/alertmanager',
    description: 'Receive Alertmanager webhook notifications',
    request: `{ "version": "4", "status": "firing", "alerts": [{ "status": "firing", "labels": { "scaling_policy": "web-frontend" } }] }`,
    response: `{ "processed": true, "message": "Processed 1 alerts" }`,
    curl: `curl -X POST http://localhost:8091/api/v1/webhooks/alertmanager \\
  -H "Content-Type: application/json" \\
  -d '{"version":"4","alerts":[...]}'`,
    go: `resp, err := http.Post(".../webhooks/alertmanager", "application/json", body)`,
    python: `resp = requests.post(".../webhooks/alertmanager", json=payload)`,
  },
];

const methodColors: Record<string, string> = {
  GET: 'bg-emerald-500/20 text-emerald-400',
  POST: 'bg-amber-500/20 text-amber-400',
  PUT: 'bg-blue-500/20 text-blue-400',
  DELETE: 'bg-red-500/20 text-red-400',
};

export function ApiExplorerView() {
  const [selected, setSelected] = useState<number>(0);
  const [tab, setTab] = useState<'curl' | 'go' | 'python'>('curl');
  const ep = endpoints[selected];

  return (
    <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
      {/* Endpoint list */}
      <div className="glass p-4 space-y-1">
        <h3 className="text-sm font-medium text-zinc-400 mb-3 px-2">Endpoints</h3>
        {endpoints.map((ep, i) => (
          <button
            key={i}
            onClick={() => { setSelected(i); setTab('curl'); }}
            className={`w-full flex items-center gap-2 rounded-lg px-3 py-2 text-left text-sm transition-colors ${
              selected === i ? 'bg-white/10 text-white' : 'text-zinc-400 hover:bg-white/5 hover:text-white'
            }`}
          >
            <span className={`shrink-0 rounded px-1.5 py-0.5 text-xs font-mono font-bold ${methodColors[ep.method]}`}>
              {ep.method}
            </span>
            <span className="truncate font-mono text-xs">{ep.path}</span>
          </button>
        ))}
      </div>

      {/* Detail */}
      <div className="lg:col-span-2 space-y-4">
        <div className="glass p-6">
          <div className="flex items-center gap-3 mb-3">
            <span className={`rounded px-2 py-1 text-xs font-mono font-bold ${methodColors[ep.method]}`}>
              {ep.method}
            </span>
            <code className="text-sm text-white font-mono">{ep.path}</code>
          </div>
          <p className="text-sm text-zinc-400">{ep.description}</p>
        </div>

        {ep.request && (
          <div className="glass p-6">
            <h4 className="text-xs font-medium text-zinc-500 uppercase mb-2">Request Body</h4>
            <pre className="rounded-lg bg-black/50 p-4 text-xs text-zinc-300 font-mono overflow-x-auto">{ep.request}</pre>
          </div>
        )}

        <div className="glass p-6">
          <h4 className="text-xs font-medium text-zinc-500 uppercase mb-2">Response</h4>
          <pre className="rounded-lg bg-black/50 p-4 text-xs text-zinc-300 font-mono overflow-x-auto">{ep.response}</pre>
        </div>

        <div className="glass p-6">
          <div className="flex items-center gap-2 mb-3">
            <h4 className="text-xs font-medium text-zinc-500 uppercase">Code Example</h4>
            <div className="flex gap-1 ml-auto">
              {(['curl', 'go', 'python'] as const).map((t) => (
                <button
                  key={t}
                  onClick={() => setTab(t)}
                  className={`rounded px-2 py-1 text-xs font-mono transition-colors ${
                    tab === t ? 'bg-polaris-600/30 text-polaris-400' : 'bg-white/5 text-zinc-400 hover:bg-white/10'
                  }`}
                >
                  {t}
                </button>
              ))}
            </div>
          </div>
          <pre className="rounded-lg bg-black/50 p-4 text-xs text-zinc-300 font-mono overflow-x-auto whitespace-pre-wrap">
            {tab === 'curl' ? ep.curl : tab === 'go' ? ep.go : ep.python}
          </pre>
        </div>
      </div>
    </div>
  );
}
