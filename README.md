# muos-observer

**English** | [Русский](README.ru.md) · [Live Preview & Docs](https://websanya.github.io/muos-observer/) · [NeoRetro Theme for muOS](https://websanya.github.io/muos-neoretro/)

[![CI](https://github.com/websanya/muos-observer/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/websanya/muos-observer/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/websanya/muos-observer)](https://github.com/websanya/muos-observer/releases/latest)
[![GHCR: muos-observer](https://img.shields.io/badge/GHCR-muos--observer-2496ED)](https://github.com/websanya/muos-observer/pkgs/container/muos-observer)
[![muOS: 2606.0+](https://img.shields.io/badge/muOS-2606.0%2B-6753AD)](#tested-hardware)
[![License: MIT](https://img.shields.io/badge/License-MIT-green)](LICENSE)

`muos-observer` tracks playtime, builds shareable 1080x1350 summary cards (Wrapped style), and collects battery telemetry from handhelds on muOS Andromeda 2606 and Supernova 2612. Everything stays in a local SQLite database on your machine, with no cloud accounts. Telemetry collection makes zero microSD writes on the handheld.

Browse the interactive preview and documentation at [websanya.github.io/muos-observer](https://websanya.github.io/muos-observer/).

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wrapped-card-midnight.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/wrapped-card-daylight.svg">
    <img src="docs/assets/wrapped-card-midnight.svg" alt="muOS Gaming Wrapped sample card with cover art and RetroAchievements" width="420">
  </picture>
</p>

Support on [Boosty](https://boosty.to/websanya) helps me compare battery drain across handhelds.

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
docker run --rm -p 127.0.0.1:9477:9477 ghcr.io/websanya/muos-observer:1.5.1 demo
```

Open these URLs in your browser:

- `http://localhost:9477/` shows the live handheld dashboard and top games.
- `http://localhost:9477/wrapped` displays the shareable 1080x1350 summary card with period filters and PNG and SVG downloads. The Boosty link stays on the page, outside the card.
- `http://localhost:9477/metrics` exports the Prometheus metrics output.

## Choose your stack

You enable only the outputs you want. One static Go binary compiled with `CGO_ENABLED=0`, about 12 MB in size, handles every mode.

| Goal | What you run | Preset |
| :--- | :--- | :--- |
| Playtime stats, Battery Lab, and Wrapped cards only | One `muos-observer` container on port 9477 | Built-in Web UI at `/` and `/wrapped` |
| Homelab charts with Prometheus and Grafana | `muos-observer`, Prometheus, and Grafana | [presets/grafana-prometheus-docker/](presets/grafana-prometheus-docker/docker-compose.yml) |
| Home Assistant smart-home sensors | `muos-observer` with `sinks.mqtt` auto-discovery | `sinks.mqtt` in [configs/muos-observer.example.yaml](configs/muos-observer.example.yaml) |
| Enterprise monitoring with Zabbix and Loki | `muos-observer`, Zabbix Agent 2, Alloy, and Loki | [presets/zabbix-alloy-systemd/](presets/zabbix-alloy-systemd/muos-observer.service) |
| Direct push to Loki in Docker | `muos-observer` with the `loki_http` sink | [presets/zabbix-loki-docker/](presets/zabbix-loki-docker/docker-compose.yml) |

## How data leaves the handheld

You can pick either transport mode, or run both at once:

1. In LAN pull mode, `muos-observer` polls muOS Andromeda's built-in Web Dashboard at `/state/status.json`, `/state/detail.json`, and `/state/tracker.json`. You install nothing on the handheld. Multi-site endpoints let `muos-observer` reach the handheld across home, office, or VPN subnets.
2. In HTTPS push mode, the BusyBox script [scripts/muos-push.sh](scripts/muos-push.sh) runs from `MUOS/init/` on 2606 or `MUOS/hook/startup/` on 2612, keeps temporary files in `/tmp` RAM, and posts gzip payloads of about 1 KB over HTTPS port 443 from any Wi-Fi or mobile hotspot.

## Quick setup for your own handheld (Home Wi-Fi / LAN pull)

In LAN pull mode, nothing is installed on your handheld. Turn on **Web Dashboard** in muOS Configuration, then choose your deployment mode below.

Keep `state.db` on **local storage** (never place SQLite on NFS or SMB). For reproducible Docker deployments, pin the immutable image digest from `IMAGE_DIGEST.txt` attached to each release (`ghcr.io/websanya/muos-observer@sha256:...`).

### Option A. Docker on Linux (recommended for servers and Raspberry Pi)

Mount the entire config **directory** (`./config:/etc/muos-observer:ro`) instead of a single `config.yaml` file so `token_file`/`api_key_file` secrets stay visible inside the container and atomic editor saves never break the bind mount. The image sets `MUOS_OBSERVER_LISTEN=0.0.0.0:9477` automatically, so you do not need to edit `listen` in YAML.

1. Generate a minimal config by probing your handheld (or copy [configs/quickstart.yaml](configs/quickstart.yaml) to `./config/config.yaml`):
   ```bash
   mkdir -p ./config ./state
   docker run --rm --user "$(id -u):$(id -g)" -v "$PWD/config:/out" \
     ghcr.io/websanya/muos-observer:1.5.1 init \
     -url http://192.0.2.50 -sqlite /var/lib/muos-observer/state.db -out /out/config.yaml
   ```
2. Validate and run live diagnostics (`doctor` verifies config, SQLite, listener, handheld reachability, identity match, clock skew, and temperature units):
   ```bash
   docker run --rm --user "$(id -u):$(id -g)" \
     -v "$PWD/config:/etc/muos-observer:ro" \
     -v "$PWD/state:/var/lib/muos-observer" \
     ghcr.io/websanya/muos-observer:1.5.1 doctor -config /etc/muos-observer/config.yaml
   ```
3. Start the container using your own host UID/GID (`--user "$(id -u):$(id -g)"` avoids `chown 65532` friction and works on rootless Docker/Podman too):
   ```bash
   docker run -d --name muos-observer \
     --user "$(id -u):$(id -g)" \
     -p 127.0.0.1:9477:9477 \
     -v "$PWD/config:/etc/muos-observer:ro" \
     -v "$PWD/state:/var/lib/muos-observer" \
     ghcr.io/websanya/muos-observer:1.5.1
   ```
   Verify `/healthz` (`curl -fsS http://127.0.0.1:9477/healthz`) or check Docker `HEALTHCHECK` status (`docker inspect --format '{{.State.Health.Status}}' muos-observer`).

### Option B. Docker Desktop (macOS / Windows)

```bash
mkdir -p ./config ./state
docker run --rm -v "$PWD/config:/out" \
  ghcr.io/websanya/muos-observer:1.5.1 init \
  -url http://192.0.2.50 -sqlite /var/lib/muos-observer/state.db -out /out/config.yaml

docker run -d --name muos-observer \
  -p 127.0.0.1:9477:9477 \
  -v "$PWD/config:/etc/muos-observer:ro" \
  -v "$PWD/state:/var/lib/muos-observer" \
  ghcr.io/websanya/muos-observer:1.5.1
```

### Option C. Native binary (Linux / macOS, no Docker)

Download the `.tar.gz` archive for your architecture from [GitHub Releases](https://github.com/websanya/muos-observer/releases/latest), extract `muos-observer`, and store SQLite locally in `./state.db` (no root-owned `/var/lib` path needed):

```bash
muos-observer init -url http://192.0.2.50 -sqlite ./state.db -out ./config.yaml
muos-observer doctor -config ./config.yaml
muos-observer run -config ./config.yaml
```

For full reference options (multi-site roaming, RetroAchievements, Home Assistant MQTT discovery, Prometheus, Zabbix, Loki), see [configs/muos-observer.example.yaml](configs/muos-observer.example.yaml).

## Install on the handheld without SSH (optional travel HTTPS push)

> **Supernova 2612.** Add `-target supernova` after `pack-muxzip` in the examples below. Enable Web Dashboard and User Hook Scripts. The default Andromeda 2606 archive uses `init/` and can overwrite other startup files on Supernova. [Installation guide](docs/HTTPS-PUSH.md)

Prerequisites before building `.muxzip`:

1. Enable `push.enabled: true` and `token_file` (or `token_env`) for your device in `config.yaml`, with the token file inside your mounted config directory.
2. Enable `sinks.http.ingest.enabled: true` (set `sinks.http.ingest.listen: 127.0.0.1:9478` to isolate `/api/v1/ingest/*` on its own listener so your reverse proxy never touches `/` or `/api/v1/*`).
3. Configure an HTTPS reverse proxy (Nginx or Caddy) forwarding `POST /api/v1/ingest/*` over port 443.

Generate a personalized `.muxzip` archive on your server with your ingest URL and Bearer token embedded:

```bash
muos-observer pack-muxzip \
  -config ./config/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out muos-observer-rg40xxh.muxzip
```

With Docker (writes into the current directory):

```bash
docker run --rm --user "$(id -u):$(id -g)" \
  -v "$PWD/config:/etc/muos-observer:ro" \
  -v "$PWD:/out" \
  ghcr.io/websanya/muos-observer:1.5.1 pack-muxzip \
  -config /etc/muos-observer/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out /out/muos-observer-rg40xxh.muxzip
```

Copy `muos-observer-rg40xxh.muxzip` to `SD1/ARCHIVE/` or `SD2/ARCHIVE/` on your SD card, then open **Applications** and select **Archive Manager** on the handheld to install it.

> **Security warning:** This `.muxzip` archive contains a per-device Bearer token. While `pack-muxzip` writes the file with mode `0600` on Linux/macOS, FAT32 and exFAT SD cards do not enforce Unix file permissions. **Delete the `.muxzip` copy from `ARCHIVE/` immediately after installation**, keep it out of cloud SD backups, and **never attach it to bug reports**.
>
> **Rotating a leaked token without reinstalling the server:** Write a new 64-hex token (`openssl rand -hex 32`) into your `token_file`, restart `muos-observer`, re-run `pack-muxzip`, install the new `.muxzip` via Archive Manager on the handheld, and delete the archive from `ARCHIVE/`.

See [docs/HTTPS-PUSH.md](docs/HTTPS-PUSH.md) for Nginx and Caddy reverse-proxy configurations and manual SSH setup.

## What it measures

- Embedded pure-Go SQLite ingests Andromeda's `tracker.json` sessions idempotently. `muos-observer` merges legacy pre-Andromeda folder prefixes such as `FC` into `Nintendo NES - Famicom`, applies custom `system_aliases`, and builds 1080x1350 SVG and PNG Wrapped cards in NeoRetro Midnight, NeoRetro Daylight, or Classic Dark themes for all time, a year, a month, or the last 30 days.
- Server-side artwork and RetroAchievements sync add game covers, achievement progress, and mastered counts to the Web UI and Wrapped cards without sending images from the handheld. Covers load from local muOS catalogues via `artwork.local_dir` or sync through `integrations.retroachievements` (RetroAchievements Web API v1).
- `muos-observer` tracks battery drain across OS-native shutdown-to-boot drops (`power.off_delta`), active play, and overnight sleep (`suspend-to-RAM`) in `%/h`. **Battery Lab** (`/api/v1/battery-lab` and the Web UI) classifies every offline interval (`confirmed_sleep`, `probable_sleep`, `offline_unknown`, `reboot`, `charging_interrupted`, `insufficient_data`), assigns quantization-aware confidence (`low` / `medium` / `high`), computes 7-night medians, and lists excluded intervals with reasons. Since v1.4.0, Battery Lab also parses `/opt/muos/log/wake.trace` when sent by the optional [HTTPS push script](docs/HTTPS-PUSH.md), separating `kernel_s3` from `userspace` wakes by residency time, reporting average current mA and fired IRQs per wake, and exporting the `muos_wake_last_*` Prometheus gauges.
- Battery Lab uses a matching kernel S3 record to measure sleep on Supernova, even when uptime includes sleep. Existing measurements stay unchanged after an upgrade.
- Typed temperature validation checks `runtime.temperature` against the millidegrees C contract and physical SoC bounds (`-20 C` to `130 C`), returning `null` plus a diagnostic warning instead of bogus values like `0.045 C` or `45000 C` on unfamiliar boards.
- Optional **Home Assistant MQTT auto-discovery** (`sinks.mqtt`) publishes battery, charging, temperature, connectivity, last seen, active session duration, and retained overnight sleep drain with two-tier availability (observer LWT plus `expire_after` on live sensors) and `publish_game_title: false` by default.
- Handhelds without an RTC battery boot with wrong clocks before NTP syncs. `muos-observer` detects skew in both directions against `max_clock_skew` and falls back to monotonic `uptime` so live handhelds don't trigger false stale alerts.
- When a handheld sleeps, `/metrics` omits volatile gauges and Zabbix discards `null` values. Charts show gaps instead of fake drops to 0% or 0 °C.
- Game titles, hostnames, IPs, and Wi-Fi SSIDs never enter Prometheus labels, Loki stream labels, or Zabbix discovery keys.

## Tested hardware

On Anbernic RG40XX H with Andromeda 2606, the client works with one or two SD cards. On Supernova 2612 build `d6fe7afd8` with two cards, the client starts from `MUOS/hook/startup/` and sends Web Dashboard data to Observer over HTTPS. See the [installation instructions](docs/HTTPS-PUSH.md) for the package layout on each firmware.

## Reporting new muOS versions or devices

If a future muOS release changes `/state/*.json`, collect redacted sample files with the binary from [GitHub Releases](https://github.com/websanya/muos-observer/releases/latest) or via Docker and attach them to an issue:

```bash
muos-observer probe -url http://192.0.2.50 -dump-sanitized ./muos-fixtures
```

With Docker (writes `./muos-fixtures` owned by your user):

```bash
mkdir -p ./muos-fixtures
docker run --rm -u "$(id -u):$(id -g)" -v "$PWD/muos-fixtures:/out" \
  ghcr.io/websanya/muos-observer:1.5.1 probe -url http://192.0.2.50 -dump-sanitized /out
```

The command uses a strict allowlist: known safe telemetry fields keep their values, known PII fields (serial, MAC, hostname, SSID, BSSID, LAN IPs, ROM names/paths) are replaced with placeholders, and any unknown future string fields are replaced with `<redacted-unknown-string>` while preserving JSON structure and types. Review the output files before posting publicly.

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
