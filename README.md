# Foundry Autopilot Dashboard

A real-time operations dashboard for the Foundry Droid autopilot. It combines the current cycle, delivery history, pull requests, review decisions, service health, and live journal activity in one responsive interface.

## Features

- Live updates through Server-Sent Events
- Current task, branch, phase, duration, and run metadata
- Independent review decisions: `MERGE`, `REVISE`, and `CLOSE`
- Delivery metrics and recent-cycle visualization
- Pull request status and checks
- Streaming system activity
- Responsive dark interface inspired by precision developer tools
- Read-only API with restrictive browser security headers
- Single static Go binary with embedded frontend assets

## Architecture

The codebase follows three layers:

1. **Domain** — dashboard data structures
2. **Application** — snapshot aggregation and metrics
3. **Infrastructure / interfaces** — filesystem, systemd journal, GitHub CLI, HTTP API, and web UI

```text
cmd/dashboard/                      Application entry point
internal/domain/                    Domain models
internal/application/               Use cases and aggregation
internal/infrastructure/filesystem/ Autopilot state reader
internal/infrastructure/system/     systemd and journal reader
internal/infrastructure/github/     Pull request reader
internal/interfaces/httpapi/        HTTP, SSE, and embedded web UI
```

## Requirements

- Go 1.22+
- `gh`, authenticated for the target repository
- `systemctl` and `journalctl`
- A running Foundry autopilot state directory

## Build

```bash
make test
make vet
make build
```

The binary is created at:

```text
bin/foundry-autopilot-dashboard
```

## Run

```bash
./bin/foundry-autopilot-dashboard
```

Default address:

```text
http://127.0.0.1:8787
```

### Configuration

| Variable | Default | Description |
|---|---|---|
| `LISTEN_ADDRESS` | `127.0.0.1:8787` | HTTP listen address |
| `AUTOPILOT_ROOT` | `/srv/foundry-autopilot` | State and runs directory |
| `AUTOPILOT_UNIT` | `foundry-droid-autopilot.service` | systemd user unit |
| `GITHUB_REPOSITORY` | `TataneSan/foundry` | Repository queried through `gh` |

Example:

```bash
LISTEN_ADDRESS=127.0.0.1:9000 \
AUTOPILOT_ROOT=/srv/foundry-autopilot \
GITHUB_REPOSITORY=TataneSan/foundry \
./bin/foundry-autopilot-dashboard
```

## API

### Snapshot

```http
GET /api/v1/snapshot
```

Returns the complete dashboard state.

### Live events

```http
GET /api/v1/events
```

Server-Sent Events stream. A `snapshot` event is emitted every three seconds.

### Health

```http
GET /healthz
```

## Reverse proxy

An nginx example is available at `deploy/nginx-location.conf`. The configuration supports SSE and disables proxy buffering for the event stream.

## Service installation

Copy the binary and unit:

```bash
sudo install -m 0755 bin/foundry-autopilot-dashboard /usr/local/bin/
mkdir -p ~/.config/systemd/user
cp deploy/foundry-autopilot-dashboard.service ~/.config/systemd/user/
systemctl --user daemon-reload
systemctl --user enable --now foundry-autopilot-dashboard.service
```

## Security

The dashboard is read-only but exposes operational metadata. Bind it to localhost and place authentication at the reverse proxy when serving it over a network.

## License

MIT
