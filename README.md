# muos-observer

**English** | [Русский](README.ru.md) · [Live Preview & Docs](https://websanya.github.io/muos-observer/) · [NeoRetro Theme for muOS](https://websanya.github.io/muos-neoretro/)

[![CI](https://github.com/websanya/muos-observer/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/websanya/muos-observer/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/websanya/muos-observer)](https://github.com/websanya/muos-observer/releases/latest)
[![GHCR: muos-observer](https://img.shields.io/badge/GHCR-muos--observer-2496ED)](https://github.com/websanya/muos-observer/pkgs/container/muos-observer)
[![muOS: 2606 | 2612](https://img.shields.io/badge/muOS-2606_%7C_2612-6753AD)](#tested-hardware)
[![License: MIT](https://img.shields.io/badge/License-MIT-green)](LICENSE)

`muos-observer` is a self-hosted Go service that runs on your PC, Raspberry Pi, or NAS and tracks playtime and battery drain from muOS Andromeda 2606 and Supernova 2612 handhelds over Wi-Fi with zero microSD writes on the handheld, and builds 1080x1350 Wrapped-style summary cards. The `.tar.gz` download is about 7 MB and the static binary with embedded SQLite is about 12 MB, and there is no cloud account.

Browse the interactive preview and documentation at [websanya.github.io/muos-observer](https://websanya.github.io/muos-observer/).

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wrapped-card-midnight.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/wrapped-card-daylight.svg">
    <img src="docs/assets/wrapped-card-midnight.svg" alt="muOS Gaming Wrapped sample card with cover art and RetroAchievements" width="420">
  </picture>
</p>

## Try the demo (without a handheld)

The `demo` subcommand starts a temporary in-memory server with sample handheld data, procedural cover art, and RetroAchievements. It writes nothing to disk and stops with `Ctrl+C`.

```bash
docker run --rm -p 127.0.0.1:9477:9477 ghcr.io/websanya/muos-observer:1.5.1 demo
```

Or run the native binary.

```bash
./muos-observer demo
```

Open these URLs in your browser:

- `http://localhost:9477/` shows the live handheld dashboard and top games.
- `http://localhost:9477/wrapped` displays the shareable 1080x1350 summary card with period filters and PNG and SVG downloads.
- `http://localhost:9477/metrics` exports the Prometheus metrics output.

The first Docker run downloads the image once, and demo data stays in memory until you stop the process.

## Quick setup (Home Wi-Fi / LAN pull)

In LAN pull mode nothing is installed on the handheld. Turn on the built-in Web Dashboard in muOS, then pick a deployment mode below.

### Before you start on the handheld

1. Turn on Web Dashboard in Configuration -> Connectivity -> Web Services -> Web Dashboard. On Supernova 2612 the read-only state works even with Authentication enabled.
2. Note the handheld Wi-Fi IP. Examples use `192.0.2.50`, so replace it with your handheld IP and reserve that address in your router DHCP if possible.
3. Keep the handheld awake on the home screen while you run `init` and `doctor`, because Wi-Fi turns off in sleep.

### Option A. Docker on Linux, Raspberry Pi, and NAS

1. Create the directories and generate a minimal config by probing the handheld (or copy [configs/quickstart.yaml](configs/quickstart.yaml) to `./config/config.yaml`).
   ```bash
   mkdir -p ./config ./state
   docker run --rm --user "$(id -u):$(id -g)" -v "$PWD/config:/out" \
     ghcr.io/websanya/muos-observer:1.5.1 init \
     -url http://192.0.2.50 -sqlite /var/lib/muos-observer/state.db -out /out/config.yaml
   ```
2. Run live diagnostics with `doctor`, which checks the config, the SQLite path, the listener, handheld reachability, identity match, clock skew, and temperature units.
   ```bash
   docker run --rm --user "$(id -u):$(id -g)" \
     -v "$PWD/config:/etc/muos-observer:ro" \
     -v "$PWD/state:/var/lib/muos-observer" \
     ghcr.io/websanya/muos-observer:1.5.1 doctor -config /etc/muos-observer/config.yaml
   ```
3. Start the container under your own UID and GID. `--user "$(id -u):$(id -g)"` avoids `chown 65532` friction and also works on rootless Docker and Podman.
   ```bash
   docker run -d --name muos-observer \
     --restart unless-stopped \
     --user "$(id -u):$(id -g)" \
     -p 127.0.0.1:9477:9477 \
     -v "$PWD/config:/etc/muos-observer:ro" \
     -v "$PWD/state:/var/lib/muos-observer" \
     ghcr.io/websanya/muos-observer:1.5.1
   ```

#### Opening the Web UI and security note

- On the same machine, open `http://127.0.0.1:9477/`.
- From another device on your LAN, replace `-p 127.0.0.1:9477:9477` with `-p SERVER_LAN_IP:9477:9477`, or forward the port with `ssh -L 9477:127.0.0.1:9477 user@server`.

> The Web UI has no login screen. Never expose port 9477 to the internet.

#### Docker production notes

- Mount the whole `./config` directory read-only (`./config:/etc/muos-observer:ro`) so `token_file` and `api_key_file` stay visible inside the container.
- Keep `state.db` on local storage, not on NFS or SMB.
- `MUOS_OBSERVER_LISTEN=0.0.0.0:9477` is set inside the container, so you do not edit `listen` in YAML.
- For reproducible deployments, pin the image digest `@sha256:...` from `IMAGE_DIGEST.txt` attached to each release.
- Check health with `curl -fsS http://127.0.0.1:9477/healthz` or `docker inspect --format '{{.State.Health.Status}}' muos-observer`.
- To upgrade, update the image tag (for example beyond `1.5.1`), then pull the new image, remove the container, and re-run it with the same mounts.

### Option B. Docker Desktop on macOS and Windows

Bash (macOS or WSL2; on Windows without WSL2 use PowerShell below)

```bash
mkdir -p ./config ./state

docker run --rm --user "$(id -u):$(id -g)" -v "$PWD/config:/out" \
  ghcr.io/websanya/muos-observer:1.5.1 init \
  -url http://192.0.2.50 -sqlite /var/lib/muos-observer/state.db -out /out/config.yaml

docker run --rm --user "$(id -u):$(id -g)" \
  -v "$PWD/config:/etc/muos-observer:ro" \
  -v "$PWD/state:/var/lib/muos-observer" \
  ghcr.io/websanya/muos-observer:1.5.1 doctor -config /etc/muos-observer/config.yaml

docker run -d --name muos-observer \
  --restart unless-stopped \
  --user "$(id -u):$(id -g)" \
  -p 127.0.0.1:9477:9477 \
  -v "$PWD/config:/etc/muos-observer:ro" \
  -v "$PWD/state:/var/lib/muos-observer" \
  ghcr.io/websanya/muos-observer:1.5.1
```

PowerShell

```powershell
New-Item -ItemType Directory -Force config, state

docker run --rm -v "${PWD}/config:/out" ghcr.io/websanya/muos-observer:1.5.1 init -url http://192.0.2.50 -sqlite /var/lib/muos-observer/state.db -out /out/config.yaml

docker run --rm -v "${PWD}/config:/etc/muos-observer:ro" -v "${PWD}/state:/var/lib/muos-observer" ghcr.io/websanya/muos-observer:1.5.1 doctor -config /etc/muos-observer/config.yaml

docker run -d --name muos-observer --restart unless-stopped -p 127.0.0.1:9477:9477 -v "${PWD}/config:/etc/muos-observer:ro" -v "${PWD}/state:/var/lib/muos-observer" ghcr.io/websanya/muos-observer:1.5.1
```

Open `http://localhost:9477/` once the container is up.

### Option C. Static binary (Linux amd64/arm64, macOS arm64 Apple Silicon)

Download the `.tar.gz` archive for your architecture from [GitHub Releases](https://github.com/websanya/muos-observer/releases/latest) and extract `muos-observer`. macOS builds ship for Apple Silicon (`arm64`) only, and if Gatekeeper blocks the binary clear the quarantine attribute with `xattr -d com.apple.quarantine ./muos-observer`.

```bash
mkdir -p ./config ./state
./muos-observer init -url http://192.0.2.50 -sqlite ./state/state.db -out ./config/config.yaml
./muos-observer doctor -config ./config/config.yaml
./muos-observer run -config ./config/config.yaml
```

Open `http://127.0.0.1:9477/`.

On Linux the systemd unit at [presets/zabbix-alloy-systemd/muos-observer.service](presets/zabbix-alloy-systemd/muos-observer.service) works standalone when the Zabbix and Alloy sinks stay disabled.

Full reference options for multi-site roaming, RetroAchievements, Home Assistant MQTT, Prometheus, Zabbix, and Loki live in [configs/muos-observer.example.yaml](configs/muos-observer.example.yaml).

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

## Choose your stack

Enable only the outputs you want. One static Go binary compiled with `CGO_ENABLED=0` handles every mode, the `.tar.gz` download is about 7 MB, and the static binary is about 12 MB.

| Goal | What you run | Preset |
| :--- | :--- | :--- |
| Playtime stats, Battery Lab, and Wrapped cards only | One `muos-observer` container on port 9477 | Built-in Web UI at `/` and `/wrapped` |
| Homelab charts with Prometheus and Grafana | `muos-observer`, Prometheus, and Grafana | [presets/grafana-prometheus-docker/](presets/grafana-prometheus-docker/docker-compose.yml) |
| Home Assistant smart-home sensors | `muos-observer` with `sinks.mqtt` auto-discovery | `sinks.mqtt` in [configs/muos-observer.example.yaml](configs/muos-observer.example.yaml) |
| Monitoring with Zabbix and Loki | `muos-observer`, Zabbix Agent 2, Alloy, and Loki | [presets/zabbix-alloy-systemd/](presets/zabbix-alloy-systemd/muos-observer.service) |
| Direct push to Loki in Docker | `muos-observer` with the `loki_http` sink | [presets/zabbix-loki-docker/](presets/zabbix-loki-docker/docker-compose.yml) |

## How data leaves the handheld

Pick one transport mode or run both at once:

1. In LAN pull mode `muos-observer` polls the built-in Web Dashboard in muOS 2606 and 2612 at `/state/status.json`, `/state/detail.json`, and `/state/tracker.json`. You install nothing on the handheld, and a multi-site endpoint list lets `muos-observer` reach the device across home, office, or VPN subnets.
2. In HTTPS push mode the BusyBox script [scripts/muos-push.sh](scripts/muos-push.sh) runs from `MUOS/init/` on 2606 or `MUOS/hook/startup/` on 2612, keeps temporary files in `/tmp` RAM, and posts gzip payloads of about 1 KB over HTTPS port 443 from any Wi-Fi or mobile hotspot.

## Optional travel mode (HTTPS push without SSH)

Requirements before you build a `.muxzip` package:

1. A public hostname with a TLS certificate on port 443. Nginx or Caddy accepts HTTPS on port 443 and forwards `POST /api/v1/ingest/*` to `muos-observer`.
2. A generated 64-hex token, for example `(umask 077; openssl rand -hex 32 > ./config/rg40xxh.token)`.
3. `push.enabled: true` and `sinks.http.ingest.enabled: true` in `config.yaml`, with `-device` matching `devices[].id`, and point `push.token_file` at `./config/rg40xxh.token` on a native host or `/etc/muos-observer/rg40xxh.token` in Docker.

Then split the ingest listener between a native host and Docker:

- On a native host, set `sinks.http.ingest.listen` to `127.0.0.1:9478` and proxy to `127.0.0.1:9478`.
- In Docker, set `sinks.http.ingest.listen` to `0.0.0.0:9478`, publish `-p 127.0.0.1:9478:9478`, and proxy to `127.0.0.1:9478`.

> **Supernova 2612.** Never install a 2606 `init/` archive on Supernova 2612, because the legacy init handler moves the directory and can overwrite other startup files. Always pass `-target supernova`, and enable Web Dashboard plus Configuration -> General Settings -> Advanced -> User Hook Scripts on 2612 (User Init Scripts on 2606).

### Supernova 2612, native binary

```bash
./muos-observer pack-muxzip \
  -target supernova \
  -config ./config/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out muos-observer-supernova-rg40xxh.muxzip
```

### Andromeda 2606, native binary

```bash
./muos-observer pack-muxzip \
  -target andromeda \
  -config ./config/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out muos-observer-andromeda-rg40xxh.muxzip
```

### Docker

On 2606 replace `-target supernova` with `-target andromeda`.

```bash
docker run --rm --user "$(id -u):$(id -g)" \
  -v "$PWD/config:/etc/muos-observer:ro" \
  -v "$PWD:/out" \
  ghcr.io/websanya/muos-observer:1.5.1 pack-muxzip \
  -target supernova \
  -config /etc/muos-observer/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out /out/muos-observer-supernova-rg40xxh.muxzip
```

Copy the `.muxzip` file to `SD1/ARCHIVE/` or `SD2/ARCHIVE/` on the SD card, open **Applications** on the handheld, select **Archive Manager**, install the archive, delete the `.muxzip` copy from `ARCHIVE/`, and reboot.

> The `.muxzip` archive contains a per-device Bearer token. `pack-muxzip` writes it with mode `0600` on Linux and macOS, but FAT32 and exFAT SD cards ignore Unix file permissions. **Delete the `.muxzip` copy from `ARCHIVE/` right after installation**, keep it out of cloud SD backups, and **never attach it to bug reports**.
>
> To rotate a leaked token without reinstalling the server, write a new 64-hex token (`openssl rand -hex 32`) into `token_file`, restart `muos-observer`, run `pack-muxzip` again with the matching `-target`, install the new `.muxzip` through Archive Manager, and delete the archive from `ARCHIVE/`.

See [docs/HTTPS-PUSH.md](docs/HTTPS-PUSH.md) for Nginx and Caddy reverse-proxy configurations and manual SSH setup.

## What it measures

- Embedded pure-Go SQLite ingests `tracker.json` sessions idempotently, folds legacy folder prefixes such as `FC` into `Nintendo NES - Famicom`, and applies custom `system_aliases`.
- Wrapped cards render at 1080x1350 in SVG and PNG for all time, a year, a month, or the last 30 days, with cover art and RetroAchievements progress fetched server side.
- Battery Lab measures drain from shutdown to boot, during active play, and overnight in sleep, classifies every offline interval, and reports 7-night medians with confidence levels.
- Typed temperature validation checks `runtime.temperature` against the millidegrees C contract and physical SoC bounds and returns a diagnostic warning instead of bogus values.
- Optional Home Assistant MQTT auto-discovery publishes battery, charging, temperature, connectivity, last seen, and retained overnight sleep drain.
- Clock skew is caught in both directions and sleep gaps stay clean, so `/metrics` omits volatile gauges and charts show gaps instead of fake drops to 0% or 0 °C.

Game titles, hostnames, IPs, and Wi-Fi SSIDs never enter Prometheus labels, Loki stream labels, or Zabbix discovery keys. See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for the full data flow.

## What it doesn't do

- It is not a cloud service. Everything stays in a local SQLite database on your own machine.
- It does not sync saves or ROMs. The handheld keeps playing on its own.
- It has no built-in Web UI authentication, so keep port 9477 off the internet.

## Tested hardware

| Device | Firmware | LAN pull | HTTPS push | SD layout | Status |
| :--- | :--- | :--- | :--- | :--- | :--- |
| Anbernic RG40XX H | Andromeda 2606 | Tested | Tested | 1 or 2 cards | Tested |
| Anbernic RG40XX H | Supernova 2612 build `d6fe7afd8` | Expected | Tested from `MUOS/hook/startup/` | 2 cards | HTTPS push tested |
| Other muOS 2606 and 2612 handhelds with Web Dashboard | 2606 or 2612 | Expected | Expected | 1 or 2 cards | Untested |

## Reporting new muOS versions or devices

If a future muOS release changes `/state/*.json`, run the probe command from the [GitHub Releases](https://github.com/websanya/muos-observer/releases/latest) binary and attach the output to an issue.

```bash
./muos-observer probe -url http://192.0.2.50 -dump-sanitized ./muos-fixtures
```

Run the same probe through Docker, which writes `./muos-fixtures` owned by your user.

```bash
mkdir -p ./muos-fixtures
docker run --rm -u "$(id -u):$(id -g)" -v "$PWD/muos-fixtures:/out" \
  ghcr.io/websanya/muos-observer:1.5.1 probe -url http://192.0.2.50 -dump-sanitized /out
```

The command uses a strict allowlist. Known safe telemetry fields keep their values, known PII fields (serial, MAC, hostname, SSID, BSSID, LAN IPs, ROM names and paths) are replaced with placeholders, and unknown future string fields become `<redacted-unknown-string>` while the JSON structure and types stay intact. Review the output files before posting them publicly.

## Build and test

Run checks and builds with Docker.

```bash
make docker-test
make docker-build
```

Run checks and builds with local Go 1.26 or newer.

```bash
make vet
make test
make build
```

## Documentation

- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) explains data flow, state machine rules, and muOS schema notes.
- [docs/HTTPS-PUSH.md](docs/HTTPS-PUSH.md) covers Nginx and Caddy HTTPS push setup and the isolated Grafana `wrapped_path` export.
- [dashboards/README.md](dashboards/README.md) documents the Prometheus Grafana dashboard, the Zabbix 7 and 8 template, and the Zabbix and Loki Grafana dashboard.
- [CHANGELOG.md](CHANGELOG.md) lists release notes.
- [CONTRIBUTING.md](CONTRIBUTING.md), [SECURITY.md](SECURITY.md), and [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) cover contribution, security, and community guidelines.

## Related muOS projects

| Project | What it does |
| :--- | :--- |
| [muos-neoretro](https://github.com/websanya/muos-neoretro) | Dark and light themes for all 5 muOS resolutions |
| [muos-observer](https://github.com/websanya/muos-observer) | Self-hosted playtime, Wrapped cards, and Battery Lab sleep telemetry |
| [muos-theme-lint](https://github.com/websanya/muos-theme-lint) | Static linter for unpacked muOS themes (no handheld needed) |
| [muos-device-lab](https://github.com/websanya/muos-device-lab) | Live UI automation, input injection, and screenshot harness over SSH |
| [muos-sd-doctor](https://github.com/websanya/muos-sd-doctor) | Offline SD card layout and archive diagnostics (design phase) |

## Support

If the project saves you time, [Boosty](https://boosty.to/websanya) helps cover test hardware and electricity.

## License

[MIT](LICENSE)
