# muos-observer

**English** | [Русский](README.ru.md)

[![CI](https://github.com/websanya/muos-observer/actions/workflows/ci.yml/badge.svg)](https://github.com/websanya/muos-observer/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/websanya/muos-observer)](https://github.com/websanya/muos-observer/releases/latest)
[![GHCR](https://img.shields.io/badge/GHCR-muos--observer-2496ED?logo=docker&logoColor=white)](https://github.com/websanya/muos-observer/pkgs/container/muos-observer)
[![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

Self-hosted playtime tracker, Gaming Wrapped card generator, and battery telemetry daemon for handhelds running muOS Andromeda (2606.0+). All data stays in a local SQLite database on your own machine, with zero cloud accounts and zero microSD writes on the handheld.

Interactive preview and documentation site: [websanya.github.io/muos-observer](https://websanya.github.io/muos-observer/)

<p align="center">
  <img src="docs/assets/wrapped-card-demo.svg" alt="muOS Gaming Wrapped sample card" width="420">
</p>

## Try it in 10 seconds

Start the built-in demo with sample handheld data and no config file:

```bash
docker run --rm -p 9477:9477 ghcr.io/websanya/muos-observer:latest demo
```

Open these URLs in your browser:

- `http://localhost:9477/` for the live handheld dashboard and top games.
- `http://localhost:9477/wrapped` for the Gaming Wrapped card with period filters and PNG download.
- `http://localhost:9477/metrics` for the Prometheus metrics output.

## Choose your stack

You only enable the outputs you want. One static Go binary (`CGO_ENABLED=0`, ~12 MB) handles every mode.

| Goal | What you run | Preset |
| :--- | :--- | :--- |
| Playtime stats and Wrapped cards only | One `muos-observer` container on port 9477 | Built-in Web UI (`/` and `/wrapped`) |
| Homelab charts with Prometheus and Grafana | `muos-observer` + Prometheus + Grafana | [presets/grafana-prometheus-docker/](presets/grafana-prometheus-docker/docker-compose.yml) |
| Enterprise monitoring with Zabbix and Loki | `muos-observer` + Zabbix Agent 2 + Alloy + Loki | [presets/zabbix-alloy-systemd/](presets/zabbix-alloy-systemd/muos-observer.service) |
| Direct push to Loki in Docker | `muos-observer` with `loki_http` sink | [presets/zabbix-loki-docker/](presets/zabbix-loki-docker/docker-compose.yml) |

## How data leaves the handheld

You can pick either transport mode, or run both at once:

1. **Zero-install LAN pull.** `muos-observer` polls muOS Andromeda's built-in Web Dashboard (`/state/status.json`, `/state/detail.json`, `/state/tracker.json`). Nothing is installed on the handheld. Multi-site endpoints let the daemon follow your handheld across home, office, or VPN subnets.
2. **Anywhere HTTPS push.** A 5 KB BusyBox script ([scripts/muos-push.sh](scripts/muos-push.sh)) runs from `MUOS/init/`, keeps temporary files in `/tmp` RAM, and posts ~1 KB gzip payloads over HTTPS port 443 from any Wi-Fi or mobile hotspot.

## Install on the handheld without SSH

Generate a personalized `.muxzip` archive on your server with your ingest URL and Bearer token embedded:

```bash
muos-observer pack-muxzip \
  -config /etc/muos-observer/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out muos-observer-rg40xxh.muxzip
```

Copy `muos-observer-rg40xxh.muxzip` to `/ARCHIVE` on your SD card, then open **Applications > Archive Manager** on the handheld to install it. The file has mode `0600` because it holds your device token. Keep it private.

See [docs/HTTPS-PUSH.md](docs/HTTPS-PUSH.md) for reverse-proxy configs (Nginx and Caddy) and manual SSH setup.

## What it measures

- **Playtime and Gaming Wrapped.** Embedded pure-Go SQLite ingests Andromeda's `tracker.json` sessions idempotently, merges legacy pre-Andromeda folder prefixes (`FC` into `Nintendo NES - Famicom`, plus custom `system_aliases`), and generates 1080x1350 SVG/PNG Wrapped cards for all time, a year, a month, or the last 30 days.
- **Sleep and play battery drain.** Records OS-native shutdown-to-boot drops (`power.off_delta`), live S3 sleep drain (`%/h`, guarded against reboots, charging, and offline play), and active play drain.
- **Clock-skew safety.** Handhelds without an RTC battery boot with wrong clocks before NTP syncs. `muos-observer` detects skew in both directions (`max_clock_skew`) and falls back to monotonic `uptime` so live devices do not trigger false stale alerts.
- **Clean sleeping gaps.** When a handheld sleeps, Prometheus omits volatile gauges and Zabbix discards `null` values. Charts show gaps instead of fake drops to 0% or 0 C.
- **Low-cardinality metrics.** Game titles, hostnames, IPs, and Wi-Fi SSIDs never enter Prometheus labels, Loki stream labels, or Zabbix discovery keys.

## Quick setup for your own handheld

1. Probe the handheld on your LAN to print its `identity` block:
   ```bash
   muos-observer probe -url http://192.168.1.50
   ```
2. Copy [configs/muos-observer.example.yaml](configs/muos-observer.example.yaml), paste the `identity` fields, and enable your chosen sinks.
3. Validate the config:
   ```bash
   muos-observer validate -config /etc/muos-observer/config.yaml
   ```
4. Start the container (the distroless image runs as UID `65532`, so ensure mounted state directories are writable by UID `65532`):
   ```bash
   docker run -d --name muos-observer \
     -p 127.0.0.1:9477:9477 \
     -v /etc/muos-observer/config.yaml:/etc/muos-observer/config.yaml:ro \
     -v muos_state:/var/lib/muos-observer \
     ghcr.io/websanya/muos-observer:latest
   ```

## Tested hardware

Verified on Anbernic RG40XX H running muOS `2606.0_ANDROMEDA` (both single-SD and dual-SD layouts, including `.muxzip` Archive Manager installation). Any handheld running muOS Andromeda with Web Dashboard enabled works with the same `/state/*.json` API.

## Reporting new muOS versions or devices

If a future muOS release changes `/state/*.json`, collect redacted sample files in one command and attach them to an issue:

```bash
muos-observer probe -url http://192.168.1.50 -dump-sanitized ./muos-fixtures
```

The command redacts serial numbers, MAC addresses, hostnames, Wi-Fi SSIDs, LAN IPs, and ROM titles while keeping unknown fields and legacy key prefixes intact. Review the output files before posting publicly.

## Build and test

With Docker:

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

## Documentation

- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for data flow, state machine rules, and muOS Andromeda schema notes.
- [docs/HTTPS-PUSH.md](docs/HTTPS-PUSH.md) for Nginx/Caddy HTTPS push setup and isolated Grafana `wrapped_path` export.
- [dashboards/README.md](dashboards/README.md) for the Prometheus Grafana dashboard, Zabbix 7/8 template, and Zabbix+Loki Grafana dashboard.
- [CHANGELOG.md](CHANGELOG.md) for release notes.

## License

[MIT](LICENSE)
