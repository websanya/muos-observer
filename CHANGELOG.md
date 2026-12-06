# Changelog

**English** | [Русский](CHANGELOG.ru.md)

All notable changes to `muos-observer` are documented in this file.

## [1.1.1] - 2026-12-06

### Fixed
- **Dual-SD muOS support in `scripts/muos-push.sh` and `pack-muxzip`:** `muos-push.sh` now resolves `muos-observer.env` relative to its own script directory (`dirname "$0"`), falling back to `/run/muos/storage/init/` and `/mnt/mmc/MUOS/init/`. Verified on live dual-SD muOS Andromeda (`2606.0_ANDROMEDA`) where Archive Manager extracts `init/` to `/run/muos/storage/init/` (SD2).

## [1.1.0] - 2026-12-06

### Added
- **Built-in Web UI and Gaming Wrapped cards:** `GET /` shows live handheld status and top games, `GET /wrapped` lets you filter by device and period (`all`, `year`, `month`, `30d`) with browser PNG export, and `GET /wrapped/card.svg` renders a 1080x1350 vector card directly from Go.
- **Period-filtered Wrapped and S3 sleep drain history:** SQLite now persists validated `sleep_drain_events`, and `GET /api/v1/wrapped` supports `period`, `year`, and `month` query parameters. Period-filtered queries use dated session rows and set `session_history_only: true`.
- **Prometheus `/metrics` endpoint and standalone Grafana preset:** Enable `sinks.http.metrics.enabled: true` to scrape low-cardinality hardware, battery, storage, and playtime gauges. Volatile gauges are omitted while handhelds sleep. Added `dashboards/grafana-prometheus-only.json` and `presets/grafana-prometheus-docker/`.
- **In-memory live demo (`muos-observer demo`):** Boots in seconds with shifted fixtures from `testdata/andromeda/` so anyone can preview `/`, `/wrapped`, and `/metrics` without hardware.
- **One-file handheld installer (`muos-observer pack-muxzip`):** Builds a personalized `.muxzip` archive (`init/muos-observer-push.sh` and `init/muos-observer.env`, mode `0600`) for muOS Archive Manager installation without SSH.
- **Redacted fixture dumper (`muos-observer probe -dump-sanitized <dir>`):** Saves sanitized raw `/state/*.json` files while keeping unknown fields and legacy key prefixes for troubleshooting newer muOS builds.
- **GHCR container publishing and automated GitHub Releases:** CI now pushes multi-arch `ghcr.io/websanya/muos-observer` images (`linux/amd64`, `linux/arm64`) and creates GitHub Releases with static binaries and `SHA256SUMS.txt` on `v*` tags.

### Fixed
- Push-only devices now use `push.session_grace` and `push.freshness_limit` instead of `web_dashboard.*` defaults.
- `config.Validate()` returns an explicit error if an unimplemented planned sink (`zabbix_trapper`, `mqtt`, `syncthing_dir`) is enabled.
- Guarded nullable pointer dereferences in `muos-observer probe` and eliminated device-ID timing differences in push Bearer auth.

## [1.0.0] - 2026-12-04

First production-verified release tested on Anbernic RG40XX H running muOS Andromeda (`2606.0_ANDROMEDA`) with Zabbix 8.0, Grafana Loki 3.x + Alloy, and Grafana 13.3.

### Highlights
- Multi-site LAN pull (`web_dashboard`) and anywhere HTTPS push (`POST /api/v1/ingest/{device_id}` with 5 KB BusyBox `scripts/muos-push.sh`, constant-time SHA-256 Bearer auth, gzip-bomb caps, sticky `site_by_gateway`, and offline watchdog).
- Pure-Go embedded SQLite (`CGO_ENABLED=0`) with idempotent `tracker.json` session ingestion, legacy system normalization (`FC` into `Nintendo NES - Famicom`), and custom `system_aliases`.
- Atomic `file_snapshot` (`muos.json` and optional `wrapped_path`), logrotate-safe `jsonl_events`, direct gzip `loki_http`, Zabbix 7/8 active template, and Grafana dashboard with contract tests.
