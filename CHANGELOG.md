# Changelog

**English** | [Русский](CHANGELOG.ru.md)

This file documents all notable changes to `muos-observer`.

## [1.5.1], 2026-12-29

### Wrapped

- On `/wrapped`, you can support @websanya on [Boosty](https://boosty.to/websanya) below the download buttons. The link stays out of the PNG and SVG cards.

## [1.5.0], 2026-12-29

### Supernova 2612

- Build the handheld archive with `muos-observer pack-muxzip -target supernova`. It installs the push client in `hook/startup/`. Andromeda 2606 keeps the default `init/` layout. Back up `muos-observer.env` before reinstalling and [reapply your settings](https://github.com/websanya/muos-observer/blob/v1.5.0/docs/HTTPS-PUSH.md) afterwards.
- The client requests a fresh Web Dashboard snapshot on Supernova and skips the upload if the snapshot stays stale. Keep Web Dashboard and User Hook Scripts enabled.

### Battery Lab

- Supernova counts sleep in uptime. Battery Lab now uses the duration and battery readings from a matching kernel S3 record. Time awake before sleep and after wake no longer inflates the interval.
- The server can match a wake record after a stale upload or an early dashboard poll. Charging, reboots and offline play still exclude a measurement. Upgrading leaves existing records unchanged.

## [1.4.0], 2026-12-26

### Added
- Wake trace parsing in `internal/muos/waketrace.go`: reads `/opt/muos/log/wake.trace` (`Suspend metrics:` and `Woke from sleep:` lines), classifies each wake as `kernel_s3`, `userspace`, or `unknown` from residency floats, rejects `NaN`/`Inf` and negative `elapsed` or residency values, keeps the tail under `MaxWakeTraceBytes` (64 KiB) and `MaxWakeTraceLines` (200), and handles `residency=2.1 unavailable` and `(irq ...)` lines without source text (#8).
- SQLite table `wake_trace_events` persists deduplicated wake records with a conditional backfill `WHERE` clause, exact `COUNT(*) GROUP BY sleep_mode` totals across all stored rows, and a `userspace`-only `MedianWakeCurrentMA` computed from records with `elapsed_s >= 60` and `average_current_ma > 0` (#8).
- `wake_trace_recorded` events carry `logged_at`, `logged_at_text`, and dereferenced floats, and `/metrics` exposes two low-cardinality Prometheus gauges, `muos_wake_last_kernel_residency_seconds` and `muos_wake_last_average_current_ma`, with only the `device` label (#8).
- Battery Lab in the embedded Web UI adds `Kernel S3 wakes`, `Userspace wakes`, and a `Wake trace (kernel residency)` table built with `el()`/`textContent` only, showing `logged_at_text` verbatim and prioritizing `fired_irqs` over H700 placeholders (`unknown unnamed`, `no counted source`) (#8).
- `muos-observer demo` seeds `testdata/andromeda/wake.trace` through `IngestPushWithWakeTrace` (#8).

### Changed
- `POST /api/v1/ingest/{device_id}` accepts an optional `wake_trace` field through the backwards-compatible `WakeTracePushIngester` and soft-validating `parseWakeTrace` (`[]string` or `string`), so a missing or malformed `wake_trace` field never blocks HTTP 202 telemetry (#8).
- `scripts/muos-push.sh` updated to `v1.4.0` with optional `WAKE_TRACE_PATH` (default `/opt/muos/log/wake.trace`), `tail -n 60 | LC_ALL=C awk` JSON escaping, a 32 KiB size cap and trailing `]` check, `/tmp`-only temporary storage, hash advancement on `400` and `413` responses so a bad wake fragment never blocks status pushes, and `422` reset (#8).
- Version tags in `Dockerfile`, `Makefile`, `cmd/muos-observer/main.go`, `README*.md`, and Docker Compose presets updated from `1.3.2` to `1.4.0` (#8).

## [1.3.2], 2026-12-17

### Fixed
- Pre-created `/var/lib/muos-observer` (`0750`, owned by `65532:65532`) in the distroless `Dockerfile` so Docker seeds fresh named volumes (`muos_state:/var/lib/muos-observer`) as writable by the default non-root user instead of failing with `permission denied` on `state.db`. Upgrading an existing root-owned named volume requires one `docker run --rm -v muos_state:/v busybox chown -R 65532:65532 /v`.
- Added Grafana dashboard provisioning (`presets/grafana-prometheus-docker/grafana-dashboards.yaml`) and moved the dashboard mount to `/etc/grafana/provisioning/dashboards/files/muos.json` so `muOS Observer (Prometheus + Wrapped)` loads automatically on first `docker compose up`.

### Changed
- Updated `presets/grafana-prometheus-docker/docker-compose.yml` and `presets/zabbix-loki-docker/docker-compose.yml` to `ghcr.io/websanya/muos-observer:1.3.2`, directory bind mounts (`./config:/etc/muos-observer:ro`; place `config.yaml` inside `./config/`), and `tmpfs: [/tmp]` alongside `read_only: true`.
- Added a named-volume permission regression gate (fresh volume, default `USER 65532:65532`, ownership and non-empty `state.db` assertion) to `.github/workflows/ci.yml` and aligned `README.md` / `README.ru.md` Docker tags to `1.3.2`.

## [1.3.1], 2026-12-14

### Added
- Optional push `client_version` reporting from `scripts/muos-push.sh` through `POST /api/v1/ingest/{device_id}` to `DeviceSnapshot` (`/api/v1/status`), with soft validation (`json.RawMessage`, leading `v` normalization, and unconditional refresh on accepted pushes) so missing or malformed values never drop telemetry.

## [1.3.0], 2026-12-14

### Added
- Battery Lab sleep-drain accuracy and honesty: classifies idle gaps into `confirmed_sleep`, `probable_sleep`, `offline_unknown`, `reboot`, `charging_interrupted`, and `insufficient_data` with quantization confidence bounds, adds deterministic synthetic fixture replay tests, and exposes a Battery Lab panel in `/api/v1/status`, `/api/v1/battery-lab`, and the embedded Web UI.
- Native zero-dependency MQTT 3.1.1 Home Assistant auto-discovery sink (`sinks.mqtt`) with two-tier LWT availability, `expire_after`, and a ready-to-edit `configs/quickstart.yaml`.
- New CLI subcommands `init`, `doctor`, and `healthcheck` (used by the distroless `Dockerfile` `HEALTHCHECK`), plus a dedicated `sinks.http.ingest.listen` listener so LAN dashboards and external HTTPS push ingestion can bind separately.
- Typed temperature bounds contract (`TempReading`) across `internal/muos` and strict allowlist redaction in `muos-observer probe -dump-sanitized`.

### Changed
- Hardened the release workflow (`.github/workflows/ci.yml`) into a Zero-TOCTOU multi-arch pipeline across Go 1.26 and 1.27 (`-race` and `CGO_ENABLED=0`), with Docker persistence smoke tests, per-arch Trivy digest scans before OCI index publish, `.tar.gz` archives with CycloneDX SBOM and SLSA provenance, and SemVer `:latest` downgrade protection.
- Updated Docker onboarding docs (`README.md`, `README.ru.md`, `site/`) to directory bind mounts and added `.muxzip` token handling warnings.

## [1.2.2], 2026-12-09

### Fixed
- Added explicit `parser: "backend"` and `url_options` (`GET`) to all Grafana Infinity JSON API targets in `dashboards/grafana-prometheus-only.json` and `dashboards/grafana-muos-observer.json` to fix Infinity v4 errors on Grafana 12+, set the `Sleep Drain` panel unit to `suffix:%/h`, and updated `presets/grafana-prometheus-docker/docker-compose.yml` to `grafana/grafana-oss:12.4.3`.

### Changed
- Replaced `S3` sleep jargon with plain `Sleep drain` labels in the generated SVG card template (`GET /wrapped/card.svg`), the embedded Web UI (`/`, `/wrapped`), and Prometheus `/metrics` `HELP` text (metric names remain unchanged).
- Refreshed README screenshots (`docs/assets/`), updated `site/` with a 2-step quick start, pre-rendered EN/RU pages, self-hosted fonts, `llms.txt`, and plain-language summary card descriptions.

## [1.2.1], 2026-12-07

### Changed
- Aligned EN/RU docs, the GitHub Pages landing (`site/`), CLI usage output, embedded Web UI controls, example config comments, the systemd unit description, and the Zabbix/Loki Grafana dashboard title to plain technical phrasing, sentence-case labels, consistent units (`°C`, `%/h`), and zero em dashes.
- Updated GitHub issue templates for `v1.2.1` and removed shipped RetroAchievements from feature request examples.

## [1.2.0], 2026-12-06

### Added
- `internal/artwork` loads box art from an optional local muOS catalogue directory via `artwork.local_dir` using `os.OpenRoot`, or caches downloaded RetroAchievements box art and icons in `artwork.cache_dir` with 4 MiB byte caps, 4096x4096 and 16 MP decompression-bomb guards, and pure-Go downscaling to 240 px thumbnails. `GET /api/v1/artwork/{id}` serves cached thumbnails strictly by 16-character lowercase hex ID, and `GET /wrapped/card.svg` embeds the top game's cover art inline as a `data:` URI.
- Optional RetroAchievements Web API v1 integration: when `integrations.retroachievements.enabled` is `true`, `muos-observer` polls `API_GetUserCompletionProgress.php` and `API_GetUserRecentlyPlayedGames.php` on a schedule, merges completion awards and box art non-destructively into SQLite `ra_games`, and matches handheld titles via `internal/gamematch` across No-Intro region tags and article ordering. Matched games expose per-game and Wrapped achievement summaries on `/api/v1/status`, `/api/v1/games`, `/api/v1/wrapped`, and `/wrapped/card.svg`.
- Added NeoRetro `System`, `Daylight`, and `Midnight` theme switching, cartridge thumbnails, and achievement pills to the embedded dashboard on `/` and the Wrapped generator on `/wrapped`. `GET /wrapped/card.svg` accepts `?theme=midnight`, `?theme=daylight`, or `?theme=default`.
- `muos-observer demo` now generates procedural cartridge cover art and seeds sample RetroAchievements data in memory with no API keys required.

## [1.1.1], 2026-12-06

### Fixed
- `scripts/muos-push.sh` (embedded in `.muxzip` installers by `muos-observer pack-muxzip`) now resolves `muos-observer.env` relative to the script's directory via `dirname "$0"`, then falls back to `/run/muos/storage/init/` and `/mnt/mmc/MUOS/init/`. We verified this fix on a dual-SD muOS Andromeda `2606.0_ANDROMEDA` handheld, where Archive Manager extracts `init/` to `/run/muos/storage/init/` on SD2.

## [1.1.0], 2026-12-06

### Added
- Built-in Web UI and Gaming Wrapped cards: `GET /` shows live handheld status and top games, `GET /wrapped` filters stats by device and period (`all`, `year`, `month`, `30d`) with browser PNG export, and `GET /wrapped/card.svg` renders a 1080x1350 vector card from Go.
- SQLite now persists validated `sleep_drain_events`, and `GET /api/v1/wrapped` accepts `period`, `year`, and `month` query parameters. Time-bounded queries read dated session rows and set `session_history_only: true`.
- When `sinks.http.metrics.enabled` is `true`, `GET /metrics` exposes low-cardinality hardware, battery, storage, and playtime gauges while omitting volatile gauges during sleep. Added `dashboards/grafana-prometheus-only.json` and `presets/grafana-prometheus-docker/`.
- `muos-observer demo` boots in seconds with shifted fixtures from `testdata/andromeda/` so you can preview `/`, `/wrapped`, and `/metrics` without hardware.
- `muos-observer pack-muxzip` builds a personalized `.muxzip` archive containing `init/muos-observer-push.sh` and `init/muos-observer.env` with mode `0600` for Archive Manager setup without SSH.
- `muos-observer probe -dump-sanitized <dir>` saves sanitized `/state/*.json` files and keeps unknown fields and legacy key prefixes intact so you can troubleshoot newer muOS builds.
- CI pushes multi-arch `ghcr.io/websanya/muos-observer` images for `linux/amd64` and `linux/arm64`, and creates GitHub Releases with static binaries and `SHA256SUMS.txt` on `v*` tags.

### Fixed
- Push-only devices now use `push.session_grace` and `push.freshness_limit` instead of `web_dashboard.*` defaults.
- `config.Validate()` returns an explicit error if you enable an unimplemented planned sink such as `zabbix_trapper`, `mqtt`, or `syncthing_dir`.
- `muos-observer probe` checks nullable pointers before dereferencing, and push Bearer authentication eliminates device-ID timing differences.

## [1.0.0], 2026-12-04

This first production-verified release ran on an Anbernic RG40XX H with muOS Andromeda `2606.0_ANDROMEDA`, Zabbix 8.0, Grafana Loki 3.x with Alloy, and Grafana 13.3.

### Highlights
- Multi-site LAN pull via `web_dashboard` and anywhere HTTPS push via `POST /api/v1/ingest/{device_id}` use the 5 KB BusyBox script `scripts/muos-push.sh`, constant-time SHA-256 Bearer auth, gzip-bomb caps, sticky `site_by_gateway`, and an offline watchdog.
- Pure-Go embedded SQLite compiled with `CGO_ENABLED=0` handles idempotent `tracker.json` session ingestion, legacy system normalization from `FC` into `Nintendo NES - Famicom`, and custom `system_aliases`.
- Output sinks write atomic `file_snapshot` files for `muos.json` and optional `wrapped_path`, logrotate-safe `jsonl_events`, direct gzip `loki_http`, an active template for Zabbix 7 and 8, and a Grafana dashboard with contract tests.
