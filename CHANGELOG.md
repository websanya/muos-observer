# Changelog

**English** | [Русский](CHANGELOG.ru.md)

This file documents all notable changes to `muos-observer`.

## [1.2.0], 2026-12-06

### Added
- **Server-side game artwork resolver and thumbnail cache.** `internal/artwork` loads box art from an optional local muOS catalogue directory via `artwork.local_dir` using `os.OpenRoot`, or caches downloaded RetroAchievements box art and icons in `artwork.cache_dir` with 4 MiB byte caps, 4096x4096 and 16 MP decompression-bomb guards, and pure-Go downscaling to 240 px thumbnails. `GET /api/v1/artwork/{id}` serves cached thumbnails strictly by 16-character lowercase hex ID, and `GET /wrapped/card.svg` embeds the top game's cover art inline as a `data:` URI.
- **Optional RetroAchievements Web API v1 integration.** Setting `integrations.retroachievements.enabled: true` polls `API_GetUserCompletionProgress.php` and `API_GetUserRecentlyPlayedGames.php` on a schedule, merges completion awards and box art non-destructively into SQLite `ra_games`, and matches handheld titles via `internal/gamematch` across No-Intro region tags and article ordering. Matched games expose per-game and Wrapped achievement summaries on `/api/v1/status`, `/api/v1/games`, `/api/v1/wrapped`, and `/wrapped/card.svg`.
- **NeoRetro Daylight and Midnight Web UI and Wrapped card themes.** The embedded dashboard on `/` and Wrapped generator on `/wrapped` now include a `System`, `Daylight`, and `Midnight` theme switcher, cartridge thumbnails, and achievement pills. `GET /wrapped/card.svg` accepts `?theme=midnight`, `?theme=daylight`, or `?theme=default`.
- **Rich demo artwork and achievements.** `muos-observer demo` now generates procedural cartridge cover art and seeds sample RetroAchievements data in memory with no API keys required.

## [1.1.1], 2026-12-06

### Fixed
- **Archive Manager path resolution.** `scripts/muos-push.sh`, which `muos-observer pack-muxzip` embeds in `.muxzip` installers, now resolves `muos-observer.env` relative to its own script directory via `dirname "$0"`, and then falls back to `/run/muos/storage/init/` and `/mnt/mmc/MUOS/init/`. We verified this fix on a dual-SD muOS Andromeda `2606.0_ANDROMEDA` handheld, where Archive Manager extracts `init/` to `/run/muos/storage/init/` on SD2.

## [1.1.0], 2026-12-06

### Added
- **Built-in Web UI and Gaming Wrapped cards.** `GET /` shows live handheld status and top games. `GET /wrapped` filters stats by device and period across `all`, `year`, `month`, and `30d` with browser PNG export, while `GET /wrapped/card.svg` renders a 1080x1350 vector card from Go.
- **Period filters and S3 sleep drain history.** SQLite now persists validated `sleep_drain_events`, and `GET /api/v1/wrapped` accepts `period`, `year`, and `month` query parameters. Time-bounded queries read dated session rows and set `session_history_only: true`.
- **Prometheus metrics and standalone Grafana preset.** Setting `sinks.http.metrics.enabled: true` exposes low-cardinality hardware, battery, storage, and playtime gauges at `GET /metrics`. `muos-observer` omits volatile gauges while a handheld sleeps. This release adds `dashboards/grafana-prometheus-only.json` and `presets/grafana-prometheus-docker/`.
- **In-memory live demo.** `muos-observer demo` boots in seconds with shifted fixtures from `testdata/andromeda/` so you can preview `/`, `/wrapped`, and `/metrics` without hardware.
- **One-file handheld installer.** `muos-observer pack-muxzip` builds a personalized `.muxzip` archive containing `init/muos-observer-push.sh` and `init/muos-observer.env` with mode `0600` for Archive Manager setup without SSH.
- **Redacted fixture dumper.** `muos-observer probe -dump-sanitized <dir>` saves sanitized `/state/*.json` files and keeps unknown fields and legacy key prefixes intact so you can troubleshoot newer muOS builds.
- **Container images and automated releases.** CI pushes multi-arch `ghcr.io/websanya/muos-observer` images for `linux/amd64` and `linux/arm64`, and creates GitHub Releases with static binaries and `SHA256SUMS.txt` on `v*` tags.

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
