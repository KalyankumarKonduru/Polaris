# Polaris Dashboard & Demo Mode

A web dashboard and self-contained demo for the Polaris Kubernetes Autoscaler.

## Quick Start

```bash
# Build and run the all-in-one demo (builds Next.js + Go binary)
make -f Makefile.demo demo
```

Open [http://localhost:3000](http://localhost:3000) in your browser.

## What You'll See

The demo starts a time-compressed simulation where 5 real minutes = 24 simulated hours.
All six dashboard pages show live simulated data:

| Page | URL | Description |
|------|-----|-------------|
| Overview | `/` | Live stats, reconciliation flow, policy table, system health |
| Policies | `/policies/` | All ScalingPolicy CRs with status badges |
| Policy Detail | `/policies/{name}/` | Replica charts, signal gauges, event timeline, cost panel |
| Architecture | `/architecture/` | Interactive system diagram with code snippets |
| Demo | `/demo/` | Start/pause/reset simulation with pattern & speed controls |
| API Explorer | `/api-explorer/` | All 9 REST endpoints with try-it examples |

## Architecture

```
localhost:3000  (Dashboard)
    |
    +-- Static files (Next.js export, embedded in Go binary)
    +-- /api/* --> REST Gateway (:8091) --> gRPC Server (:9090)
                                               |
                                        In-Memory EventStore
                                               |
                                        Traffic Simulator
```

## Build Targets

All demo-specific targets are in `Makefile.demo` (the main `Makefile` is untouched):

```bash
make -f Makefile.demo demo           # Build everything and run (daily pattern, 50x speed)
make -f Makefile.demo demo-spike     # Run with spike traffic pattern at 10x speed
make -f Makefile.demo demo-weekend   # Run with weekend traffic pattern
make -f Makefile.demo demo-build     # Build without running
make -f Makefile.demo demo-stop      # Stop running demo processes
make -f Makefile.demo demo-clean     # Remove all demo build artifacts
```

## Running Components Individually

### Dashboard Server (serves static + proxies API)
```bash
go run ./cmd/dashboard --listen=:3000 --api-url=http://localhost:8091
```

### Traffic Simulator (standalone)
```bash
go run ./cmd/simulator --pattern=daily --speed=50 --policy=demo-app
```

## REST API Endpoints

All endpoints are available at `http://localhost:8091`:

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/policies` | List all scaling policies |
| POST | `/api/v1/policies` | Create a scaling policy |
| GET | `/api/v1/policies/{name}` | Get a specific policy |
| PUT | `/api/v1/policies/{name}` | Update a policy |
| DELETE | `/api/v1/policies/{name}` | Delete a policy |
| GET | `/api/v1/policies/{name}/state` | Get current scaling state |
| GET | `/api/v1/policies/{name}/history` | Get scaling event history |
| POST | `/api/v1/policies/{name}/override` | Trigger manual override |
| POST | `/api/v1/webhooks/alertmanager` | Alertmanager webhook |

## Kubernetes Deployment

A separate Helm sub-chart is provided at `deploy/helm/polaris-dashboard/`:

```bash
helm install polaris-dashboard deploy/helm/polaris-dashboard \
  --set gateway.grpcAddr=polaris-apiserver:9090
```

## Development

### Web Dashboard
```bash
cd web
npm install
npm run dev    # http://localhost:3000 with hot reload
```

### Go Backend
```bash
go build ./...      # Compile all packages
go test ./...       # Run all tests
```

## New Files Added

This dashboard adds ~48 new files. **Zero existing files were modified.**

```
internal/gateway/       - REST API gateway (3 files)
internal/store/memory*  - In-memory EventStore (2 files)
internal/simulator/     - Traffic simulator (2 files)
internal/dashboard/     - Dashboard server with go:embed (1 file)
cmd/dashboard/          - Dashboard entry point (1 file)
cmd/simulator/          - Simulator CLI (1 file)
cmd/allinone/           - All-in-one binary (1 file)
web/                    - Next.js dashboard (~25 files)
deploy/helm/polaris-dashboard/ - Helm sub-chart (5 files)
Makefile.demo           - Demo build targets (1 file)
README.dashboard.md     - This file (1 file)
```
