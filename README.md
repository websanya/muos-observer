# muos-observer

[![CI](https://github.com/websanya/muos-observer/actions/workflows/ci.yml/badge.svg)](https://github.com/websanya/muos-observer/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/websanya/muos-observer)](https://github.com/websanya/muos-observer/releases/latest)
[![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

Zero-install observability bridge for retro handhelds running **muOS Andromeda (MustardOS 2606.0+)** — built in pure Go (`CGO_ENABLED=0`).

`muos-observer` polls your handheld's built-in **Web Dashboard JSON API** (`/state/status.json`, `/state/detail.json`, `/state/tracker.json`) across multiple networks/sites, tracks presence, battery drain, hardware telemetry, firmware integrity, and durable gaming sessions without installing any agent on the handheld itself.

## Features

- **Two transport modes (pull, push, or hybrid):**
  - **Zero-install Pull (LAN / VPN):** Polls muOS Andromeda's built-in Web Dashboard JSON API across multiple sites with deterministic priority and `identity` checks.
  - **Anywhere HTTPS Push (`POST /api/v1/ingest/{device_id}`):** Works from *any* Wi-Fi, hotel, or mobile hotspot over port 443 using a tiny 5 KB POSIX BusyBox script ([scripts/muos-push.sh](scripts/muos-push.sh)) in `MUOS/init/` — gzip (~1 KB/tick), <1 MB RAM, zero SD writes, no cross-compiled handheld binary needed, per-device Bearer tokens (constant-time SHA-256 auth), gzip-bomb caps, sticky `site_by_gateway` tagging, and offline watchdog.
- **Strict freshness & clock-skew safety:** Separates server `at`, device `source_at`, and `last_seen_at`; guards symmetrically against cold-boot past/future clock skew (`max_clock_skew`) and never fakes fresh readings while sleeping.
- **Battery & sleep analytics:** Combines OS-native `power.off_delta` (shutdown → boot drain) with live S3 `sleep_drain_pct` (guarded against reboots and offline play) and active `play_drain_pct_per_h`.
- **Idempotent session & "Gaming Wrapped" store:** Embedded pure-Go SQLite ingests Andromeda's `tracker.json -> sessions[]` (`start`, `length`, `core`, `runtime`, `temperature`, `battery`, `suspends`, `ended`, `exit`) with zero double counting, automatically normalizes legacy pre-Andromeda system prefixes (`FC` → `Nintendo NES - Famicom`, plus custom `system_aliases`), and serves `/api/v1/wrapped` (plus optional static `wrapped_path` export) for Grafana Infinity (survives short Loki retention).
- **Universal core, narrow install:** Enable only the sinks you use:
  - `file_snapshot` — atomic multi-device fleet JSON for Zabbix Agent 2 + LLD, plus optional static `wrapped_path` export for air-gapped / internal-network Grafana containers
  - `jsonl_events` — `logrotate`-safe JSONL (`SIGHUP` + `os.SameFile`) for Grafana Alloy / Vector
  - `http` — unified `/healthz`, `/api/v1/{status,games,sessions,wrapped}`, and `POST /api/v1/ingest/{device_id}`
  - `loki_http` — direct gzip+JSON push to Loki (with Loki 3.x structured metadata)

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for the complete design, [docs/HTTPS-PUSH.md](docs/HTTPS-PUSH.md) for setting up anywhere HTTPS push behind Nginx/Caddy, [CHANGELOG.md](CHANGELOG.md) for release history, and planned integrations (`syncthing_dir`, `zabbix_trapper`, Prometheus `/metrics`, Home Assistant MQTT).

## Quickstart

### 1. Probe your handheld to get its `identity` snippet

```bash
muos-observer probe -url http://192.168.1.50
```

### 2. Create your config

Copy [configs/muos-observer.example.yaml](configs/muos-observer.example.yaml), paste the `identity` fields and your site `endpoints`, and enable only the sinks matching your stack.

Validate before running:

```bash
muos-observer validate -config /etc/muos-observer/config.yaml
```

### 3. Deploy with a preset

- **Linux host (Zabbix Agent 2 + Grafana Alloy + Loki):** see `presets/zabbix-alloy-systemd/`
- **Docker (direct Loki push + Grafana Infinity API):** see `presets/zabbix-loki-docker/`

## Build & Test

With Docker (identical to CI and release builds):

```bash
make docker-test
make docker-build
```

With local Go 1.26+:

```bash
make vet
make test
make build
```

## Dashboards & Templates

Ready-to-import Zabbix 7.0/8.0 YAML template and Grafana dashboard JSON live in [dashboards/](dashboards/README.md).

## License

[MIT](LICENSE)
