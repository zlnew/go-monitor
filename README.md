## go-monitor

Lightweight host metrics server written in Go. Exposes a JSON snapshot of CPU, GPU, memory, disk, network, system, and process info over HTTP for dashboards or quick diagnostics.

### Features
- `/metrics` returns structured JSON with aggregated and per-core CPU usage, memory, disks, network, GPU, and process counts.
- `/health` returns a simple `ok` for readiness checks.
- Collectors read directly from `/proc`, hwmon, and vendor-specific interfaces (e.g., RAPL, SMU) to avoid external agents.

### Getting Started
Requirements: Go 1.25+ and access to host telemetry files (`/proc`, hwmon).

Run locally:
```sh
go run ./cmd/server
```
The server listens on `:3000`.

Build a binary:
```sh
go build ./cmd/server
```

Sample requests:
```sh
curl http://localhost:3000/health
curl http://localhost:3000/metrics | jq
```

### Project Structure
- `cmd/server`: Application entrypoint that wires the HTTP mux.
- `internal/api`: HTTP handlers and routing.
- `internal/collector`: Metric collection orchestration and gatherers.
- `internal/core`: Shared response models.
- `internal/sys`: Low-level OS/hardware readers.
- `bin/`: Built artifacts (do not commit new binaries).

### Development
- Format and vet: `go fmt ./...` and `go vet ./...`
- Tests: `go test ./...` (use `_test.go` files alongside implementation)
- Prefer small, composable functions; keep handlers thin and IO confined to `internal/sys`.

### Security Notes
- The server binds to all interfaces on `:3000`; place behind a trusted network or add authentication before exposing broadly.
- Collectors read host paths; avoid elevated privileges unless required by the environment.
