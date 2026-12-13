# muos-observer

**English** | [Русский](README.ru.md) · [Live Preview & Docs](https://websanya.github.io/muos-observer/) · [NeoRetro Theme for muOS](https://websanya.github.io/muos-neoretro/)

[![CI](https://github.com/websanya/muos-observer/actions/workflows/ci.yml/badge.svg)](https://github.com/websanya/muos-observer/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/websanya/muos-observer)](https://github.com/websanya/muos-observer/releases/latest)
[![GHCR](https://img.shields.io/badge/GHCR-muos--observer-2496ED?logo=docker&logoColor=white)](https://github.com/websanya/muos-observer/pkgs/container/muos-observer)
[![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

`muos-observer` tracks playtime, builds shareable 1080x1350 summary cards (Wrapped style), and collects battery telemetry from handhelds on muOS Andromeda 2606.0 or newer. Everything stays in a local SQLite database on your machine, with no cloud accounts. Telemetry collection makes zero microSD writes on the handheld.

Browse the interactive preview and documentation at [websanya.github.io/muos-observer](https://websanya.github.io/muos-observer/).

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wrapped-card-midnight.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/wrapped-card-daylight.svg">
    <img src="docs/assets/wrapped-card-midnight.svg" alt="muOS Gaming Wrapped sample card with cover art and RetroAchievements" width="420">
  </picture>
</p>

## Screenshots

The built-in Web UI on `/` switches between Daylight and Midnight palettes from the companion theme [NeoRetro for muOS](https://github.com/websanya/muos-neoretro) ([live preview](https://websanya.github.io/muos-neoretro/)), showing live handheld telemetry, cartridge covers, and RetroAchievements progress:

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/webui-midnight.png">
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/webui-daylight.png">
    <img src="docs/assets/webui-midnight.png" alt="muos-observer built-in Web UI in NeoRetro theme" width="840">
  </picture>
</p>

The standalone Prometheus and Grafana dashboard ([dashboards/grafana-prometheus-only.json](dashboards/grafana-prometheus-only.json)) plots clean gaps while the handheld sleeps instead of dropping to `0%` battery or `0 °C`, alongside validated sleep drain rates and SQLite Top Games via Infinity:

<p align="center">
  <img src="docs/assets/grafana-dashboard.png" alt="muos-observer Prometheus and Grafana dashboard with clean sleep gaps" width="840">
</p>

## Try it in 10 seconds

Want to preview the UI without a handheld or config file? The `demo` subcommand starts a temporary in-memory server with sample handheld data, procedural cover art, and RetroAchievements (zero disk writes, stop with `Ctrl+C`):

```bash
docker run --rm -p 9477:9477 ghcr.io/websanya/muos-observer:1.2.2 demo
```

Open these URLs in your browser:

- `http://localhost:9477/` shows the live handheld dashboard and top games.
- `http://localhost:9477/wrapped` displays the shareable 1080x1350 summary card with period filters and PNG download.
- `http://localhost:9477/metrics` exports the Prometheus metrics output.

## Choose your stack

You enable only the outputs you want. One static Go binary compiled with `CGO_ENABLED=0`, about 12 MB in size, handles every mode.

| Goal | What you run | Preset |
| :--- | :--- | :--- |
| Playtime stats and Wrapped cards only | One `muos-observer` container on port 9477 | Built-in Web UI at `/` and `/wrapped` |
| Homelab charts with Prometheus and Grafana | `muos-observer`, Prometheus, and Grafana | [presets/grafana-prometheus-docker/](presets/grafana-prometheus-docker/docker-compose.yml) |
| Enterprise monitoring with Zabbix and Loki | `muos-observer`, Zabbix Agent 2, Alloy, and Loki | [presets/zabbix-alloy-systemd/](presets/zabbix-alloy-systemd/muos-observer.service) |
| Direct push to Loki in Docker | `muos-observer` with the `loki_http` sink | [presets/zabbix-loki-docker/](presets/zabbix-loki-docker/docker-compose.yml) |

## How data leaves the handheld

You can pick either transport mode, or run both at once:

1. In LAN pull mode, `muos-observer` polls muOS Andromeda's built-in Web Dashboard at `/state/status.json`, `/state/detail.json`, and `/state/tracker.json`. You install nothing on the handheld. Multi-site endpoints let `muos-observer` reach the handheld across home, office, or VPN subnets.
2. In HTTPS push mode, the 5 KB BusyBox script [scripts/muos-push.sh](scripts/muos-push.sh) runs from `MUOS/init/`, keeps temporary files in `/tmp` RAM, and posts gzip payloads of about 1 KB over HTTPS port 443 from any Wi-Fi or mobile hotspot.

## Quick setup for your own handheld (Home Wi-Fi / LAN pull)

In LAN pull mode, nothing is installed on your handheld. Turn on Web Dashboard in muOS Configuration, then run the steps below using the binary from [GitHub Releases](https://github.com/websanya/muos-observer/releases/latest) or `docker run --rm`:

1. Probe the handheld on your LAN to print its `identity` block:
   ```bash
   muos-observer probe -url http://192.168.1.50
   ```
   Without a local binary, run it through Docker:
   ```bash
   docker run --rm ghcr.io/websanya/muos-observer:1.2.2 probe -url http://192.168.1.50
   ```
2. Copy [configs/muos-observer.example.yaml](configs/muos-observer.example.yaml) to `/etc/muos-observer/config.yaml`, paste the `identity` fields and handheld IP, and enable any extra sinks you need (`file_snapshot` and `jsonl_events` start disabled while `sinks.http` is enabled). Inside Docker, set `sinks.http.listen` to `0.0.0.0:9477` and publish `-p 127.0.0.1:9477:9477` on the host so the container accepts forwarded traffic while staying loopback-only on the host.
3. Validate the config:
   ```bash
   muos-observer validate -config /etc/muos-observer/config.yaml
   ```
   With Docker:
   ```bash
   docker run --rm -v /etc/muos-observer/config.yaml:/etc/muos-observer/config.yaml:ro \
     ghcr.io/websanya/muos-observer:1.2.2 validate -config /etc/muos-observer/config.yaml
   ```
4. Create a writable bind mount for UID `65532` (named Docker volumes default to `root` ownership on Linux, while the distroless container runs as `65532:65532`) and start the container, or run `muos-observer run -config /etc/muos-observer/config.yaml` directly:
   ```bash
   mkdir -p ./state && chown 65532:65532 ./state
   docker run -d --name muos-observer \
     -p 127.0.0.1:9477:9477 \
     -v /etc/muos-observer/config.yaml:/etc/muos-observer/config.yaml:ro \
     -v "$PWD/state:/var/lib/muos-observer" \
     ghcr.io/websanya/muos-observer:1.2.2
   ```

## Install on the handheld without SSH (optional travel HTTPS push)

If you want telemetry away from home without a VPN, generate a personalized `.muxzip` archive on your server with your ingest URL and Bearer token embedded (using the binary from [GitHub Releases](https://github.com/websanya/muos-observer/releases/latest) or `docker run --rm`):

```bash
muos-observer pack-muxzip \
  -config /etc/muos-observer/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out muos-observer-rg40xxh.muxzip
```

With Docker (writes into the current directory):

```bash
docker run --rm -u "$(id -u):$(id -g)" \
  -v /etc/muos-observer:/etc/muos-observer:ro \
  -v "$PWD:/out" \
  ghcr.io/websanya/muos-observer:1.2.2 pack-muxzip \
  -config /etc/muos-observer/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out /out/muos-observer-rg40xxh.muxzip
```

Copy `muos-observer-rg40xxh.muxzip` to `SD1/ARCHIVE/` or `SD2/ARCHIVE/` on your SD card. On the handheld, open Applications and select Archive Manager to install the archive. The file gets mode `0600` because it holds your device token, so keep this archive private.

See [docs/HTTPS-PUSH.md](docs/HTTPS-PUSH.md) for Nginx and Caddy reverse-proxy configurations and manual SSH setup.

## What it measures

- Embedded pure-Go SQLite ingests Andromeda's `tracker.json` sessions idempotently. `muos-observer` merges legacy pre-Andromeda folder prefixes such as `FC` into `Nintendo NES - Famicom`, applies custom `system_aliases`, and builds 1080x1350 SVG and PNG Wrapped cards in NeoRetro Midnight, NeoRetro Daylight, or Classic Dark themes for all time, a year, a month, or the last 30 days.
- Server-side artwork and RetroAchievements sync add game covers, achievement progress, and mastered counts to the Web UI and Wrapped cards without sending images from the handheld. Covers load from local muOS catalogues via `artwork.local_dir` or sync through `integrations.retroachievements` (RetroAchievements Web API v1).
- `muos-observer` tracks battery drain across OS-native shutdown-to-boot drops (`power.off_delta`), active play, and overnight sleep (`suspend-to-RAM`) in `%/h`. Sleep math excludes reboots, charging cycles, and offline play.
- Handhelds without an RTC battery boot with wrong clocks before NTP syncs. `muos-observer` detects skew in both directions against `max_clock_skew` and falls back to monotonic `uptime` so live handhelds don't trigger false stale alerts.
- When a handheld sleeps, `/metrics` omits volatile gauges and Zabbix discards `null` values. Charts show gaps instead of fake drops to 0% or 0 °C.
- Game titles, hostnames, IPs, and Wi-Fi SSIDs never enter Prometheus labels, Loki stream labels, or Zabbix discovery keys.

## Tested hardware

Live hardware verification so far covers Anbernic RG 40XX H running muOS `2606.0_ANDROMEDA` in both single-SD and dual-SD layouts, including `.muxzip` installation through Archive Manager. Other muOS Andromeda handhelds with Web Dashboard enabled use the same `/state/*.json` API, though they have not been verified on live hardware yet.

## Reporting new muOS versions or devices

If a future muOS release changes `/state/*.json`, collect redacted sample files with the binary from [GitHub Releases](https://github.com/websanya/muos-observer/releases/latest) or via Docker and attach them to an issue:

```bash
muos-observer probe -url http://192.168.1.50 -dump-sanitized ./muos-fixtures
```

With Docker (writes `./muos-fixtures` owned by your user):

```bash
mkdir -p ./muos-fixtures
docker run --rm -u "$(id -u):$(id -g)" -v "$PWD/muos-fixtures:/out" \
  ghcr.io/websanya/muos-observer:1.2.2 probe -url http://192.168.1.50 -dump-sanitized /out
```

The command redacts serial numbers, MAC addresses, hostnames, Wi-Fi SSIDs, LAN IPs, and ROM titles, and keeps unknown fields and legacy key prefixes intact. Review the output files before posting publicly.

## Build and test

Run checks and builds with Docker:

```bash
make docker-test
make docker-build
```

Run checks and builds with local Go 1.26 or newer:

```bash
make vet
make test
make build
```

## Documentation

- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) explains data flow, state machine rules, and muOS Andromeda schema notes.
- [docs/HTTPS-PUSH.md](docs/HTTPS-PUSH.md) covers Nginx and Caddy HTTPS push setup and isolated Grafana `wrapped_path` export.
- [dashboards/README.md](dashboards/README.md) documents the Prometheus Grafana dashboard, Zabbix 7 and 8 template, and Zabbix and Loki Grafana dashboard.
- [CHANGELOG.md](CHANGELOG.md) lists release notes.
- [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), and [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) cover contribution, security, and community guidelines.

## License

[MIT](LICENSE)
