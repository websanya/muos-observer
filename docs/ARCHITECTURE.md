# Architecture and design of `muos-observer`

**English** | [Русский](ARCHITECTURE.ru.md)

`muos-observer` is a static Go daemon compiled with `CGO_ENABLED=0` that connects handhelds running muOS Andromeda `2606.0+` to the built-in Web UI, Prometheus, Grafana, Zabbix, and Loki without running an exporter on the handheld.

## 1. Design principles

1. **Pull without installation or push with a shell script.**
   - **Pull mode over LAN or VPN.** The daemon polls the built-in Web Dashboard JSON endpoints on muOS Andromeda, `/state/status.json`, `/state/detail.json`, and `/state/tracker.json`. Nothing runs on the handheld.
   - **HTTPS push mode over any network.** A 5 KB BusyBox script, `scripts/muos-push.sh`, runs from the `init` directory, stages `/state/*.json` in `/tmp` tmpfs with zero microSD writes, and posts gzip-compressed payloads of about 1 KB per tick over port 443. On dual-SD muOS Andromeda `2606.0_ANDROMEDA`, Archive Manager extracts `init/` to `/run/muos/storage/init/` on SD2, and the script resolves `muos-observer.env` relative to its own directory before falling back to `/run/muos/storage/init/` and `/mnt/mmc/MUOS/init/`.
2. **Single binary with explicit outputs.** One static binary bundles pure-Go SQLite, pluggable sinks that stay disabled unless configured in YAML, and ready-to-run systemd and Docker presets in `presets/`.
3. **Normal offline state for battery-powered handhelds.** Handhelds spend 85% to 95% of their time asleep or offline while moving between networks. Offline is a normal operating state and never raises a host-down alert.
4. **Freshness tracking and low-cardinality metrics.**
   - Every snapshot separates server time `at`, handheld clock `source_at`, and last verified contact `last_seen_at`, paired with explicit `valid` flags and JSON `null` for unknown values.
   - Time-series sinks receive only low-cardinality labels, `device`, `model`, `site`, `mount`, `system`, `core`, and `error_class`. The `active_game` value is exported only as a scalar text field in snapshots or inside structured event payloads, never as a Prometheus label, Loki stream label, or Zabbix LLD entity. High-cardinality game lists, play sessions, and sleep drain history live in SQLite and structured JSONL or Loki events.

## 2. High-level architecture

```text
+------------------------------+     +----------------------------------------+     +------------------------------+
|           SOURCES            |     |              CORE ENGINE               |     |       PLUGGABLE SINKS        |
+------------------------------+     +----------------------------------------+     +------------------------------+
| web_dashboard (HTTP pull)    |     | * Multi-site roaming and site priority |     | * file_snapshot (muos.json   |
|   /state/status.json         |---->| * Hardware identity check (serial/MAC) |---->|   and optional wrapped.json) |
|   /state/detail.json         |     | * Clock-skew guard and freshness check |     | * jsonl_events (Alloy/Vector)|
|   /state/tracker.json        |     | * Presence state machine + grace timer |     | * http (/, /wrapped, /metrics|
|                              |     | * S3 sleep and active play drain       |     |   /wrapped/card.svg,         |
| push (HTTPS ingest)          |---->| * Idempotent tracker.json ingestion    |     |   /api/v1/*, POST ingest)    |
|   POST /api/v1/ingest/{id}   |     | * Pure-Go SQLite (Wrapped and drain)   |     | * loki_http (direct push)    |
+------------------------------+     +----------------------------------------+     +------------------------------+
```

## 3. Transport modes and device identity

### 3.1 Identity verification and spoofing protection

- Every incoming payload passes structural muOS JSON validation with `io.LimitReader` size bounds and required field checks, then matches configured `identity` constraints `serial`, `mac`, `hostname`, and `device` from `/state/detail.json`.
- Because `status.json` omits unique hardware identifiers, `detail.json` confirmation is mandatory on startup and on site changes in pull mode, and before accepting the first push after a daemon restart in push mode. Push mode returns HTTP `422` with `detail_required_for_identity`, so `muos-push.sh` includes `detail.json` on the next tick.
- When `identity_mismatch` occurs, the engine rejects the response from the mismatched host without overwriting device state and emits a rate-limited `endpoint_identity_mismatch` or `push_identity_mismatch` event at most once every 5 minutes.

### 3.2 Multi-site pull via `web_dashboard`

- **Single polling loop per device.** Each handheld runs in its own goroutine with adaptive intervals. By default, `online_interval` is `20s`, `offline_interval` is `60s`, `detail_interval` is `60s`, and `tracker_interval` is `5m`.
- **Prioritized fallback across sites.** The poller probes `last_site` first. On failure, it probes all remaining configured endpoints concurrently within the same cycle and selects the first valid endpoint in configured list order.
- **Fresh TCP sockets on wake.** Setting `DisableKeepAlives: true` closes each connection after polling so S3 suspend and resume transitions do not leave half-open TCP sockets hanging.

### 3.3 Anywhere HTTPS push via `push` and `sinks.http.ingest`

- Each push device requires a Bearer token of at least 32 characters loaded from `token_file`, `token_env`, or `token`. The HTTP handler verifies the token using constant-time SHA-256 comparison scoped to `{device_id}` and hashes even on unknown device IDs to prevent timing enumeration. Per-IP authentication failure limits and per-device token-bucket rate limits throttle abusive traffic.
- Two byte limits protect the ingest handler against oversized compressed payloads. `http.MaxBytesReader` enforces `max_compressed_bytes`, which defaults to `1 MiB`, and `io.LimitReader` enforces `max_uncompressed_bytes` after gzip decompression, which defaults to `4 MiB`.
- **Site resolution by gateway.** The `site_by_gateway` map translates `detail.network.gateway` into a readable site label and retains that label across subsequent status-only pushes while `status.address` matches the last `detail.network.ip`.
- **Push expiration watchdog.** Push-only devices use `push.freshness_limit` and `push.session_grace` instead of `web_dashboard` defaults. Once `freshness_limit` elapses without a push, the watchdog sets `online: 0` with error `offline_timeout` while keeping the fleet snapshot timestamp `at` current so observer health checks report `ok: 1`.

## 4. Freshness contract and data semantics

1. **Three independent UTC Unix timestamps.** Every snapshot records `at` for server poll or publish time, `source_at` for the handheld clock epoch, and `last_seen_at` for the last verified contact.
2. **Symmetric clock-skew guard.** Handhelds without a battery-backed RTC often boot with past timestamps before NTP syncs. When `source_at` differs from `at` by more than `max_clock_skew`, which defaults to `60s`, `source_clock_valid` becomes `0` and stalled-source detection falls back to `uptime_s` progression instead of raising false `stale_source` errors.
3. **Explicit unknown state.** Volatile metrics serialize as JSON `null` with `valid: 0` while a handheld is offline and are omitted from Prometheus `/metrics` output. Stale measurements are never republished as fresh.
4. **Seven bounded error classes.** Collection errors map strictly to `offline_timeout`, `connection_refused`, `http_status`, `decode_error`, `body_too_large`, `identity_mismatch`, and `stale_source`.
5. **Safe event timestamps for Loki retention.** Outer event field `ts` always uses server emission time in UTC, while historical `started_at` and `ended_at` timestamps remain inside the JSON payload and SQLite.

## 5. State machine, battery analytics, and sessions

### 5.1 Presence hysteresis and daemon restarts

- Brief Wi-Fi drops immediately flip live snapshot `valid` to `0` without faking values, while an open gaming session stays in the SQLite `active_sessions` table for `session_grace`, which defaults to `150s`, before closing.
- On `SIGINT` or `SIGTERM`, the daemon flushes the SQLite WAL and JSONL files without splitting active sessions. On startup, unexpired sessions resume when `uptime_s` remains monotonic.

### 5.2 Battery drain analytics

- **OS-native shutdown drain.** The `power.off_delta` counter tracks battery loss between shutdown and boot directly from `detail.json` and emits `power_off_drain_measured`.
- **S3 sleep drain.** On offline-to-online transitions, the engine computes `sleep_drain_pct` and `sleep_drain_pct_per_h` only when `charging == 0`, battery percentage did not increase, `uptime_s` did not reset, tracker playtime delta stayed within `delta_tolerance`, and sleep duration is between 30 minutes and 72 hours. Validated records persist in the SQLite `sleep_drain_events` table.
- **Active play drain.** The engine computes `play_drain_pct_per_h` on completed discharging live sessions that last at least 5 minutes.

### 5.3 Idempotent tracker import and system normalization

- Entries from `tracker.json` upsert cumulative game totals into the SQLite `games` table and insert individual `sessions[]` idempotently by natural primary key `device_id`, `game_key`, and `start_at`.
- Enabled by default, `analytics.normalize_legacy_systems` maps pre-Andromeda folder prefixes such as `FC`, `GBA`, `SFC`, and `MD` onto canonical Andromeda system names so playtime charts do not split after OS upgrades. User-defined case-insensitive rules in `analytics.system_aliases` take highest precedence.
- Period-filtered Gaming Wrapped queries using `period=year`, `period=month`, or `period=30d` aggregate dated rows in SQLite `sessions` and `sleep_drain_events`, set `session_history_only: true`, and exclude legacy pre-Andromeda totals that lack session timestamps.

## 6. Sinks and operational contracts

All sinks implement the `engine.Sink` interface with `Name`, `PublishSnapshot`, `PublishEvents`, and `Close`, and stay disabled unless configured in YAML. Calling `config.Validate` returns an explicit error if unimplemented planned integrations `devices[].syncthing_dir`, `sinks.zabbix_trapper`, or `sinks.mqtt` are enabled.

- **Atomic snapshots in `file_snapshot`.** Writes `muos.json` with `schema_version: 1`, `lld_devices`, and `devices` via a temporary file inside the target directory, and calls `Chmod` and `Sync` before `Rename`. Creating the temporary file in the target directory avoids cross-device errors under systemd `PrivateTmp=true`. When `wrapped_path` is set, the sink exports the all-time `WrappedSummary` JSON atomically alongside `muos.json` for network-isolated Grafana Infinity proxies.
- **Rotated event logs in `jsonl_events`.** Writes `0640` JSONL records compatible with `logrotate` `create` and `delaycompress` rules, and reopens the file on `SIGHUP` or automatically when `os.SameFile` detects rotation.
- **Unified HTTP server in `http`.** Runs a single `net/http` listener that defaults to `127.0.0.1:9477` with explicit timeouts and `X-Content-Type-Options`, `X-Frame-Options`, and `Cache-Control: no-store` headers. When enabled, it serves `/healthz`. With `api.enabled` set to `true`, it serves the embedded Web UI on `/`, `/wrapped`, and 1080x1350 SVG cards on `/wrapped/card.svg` with `theme=default`, `theme=daylight`, or `theme=midnight`, alongside read-only JSON endpoints `/api/v1/status`, `/api/v1/games`, `/api/v1/sessions`, `/api/v1/wrapped`, and cached thumbnails on `/api/v1/artwork/{id}`. With `metrics.enabled` set to `true`, it exposes Prometheus metrics on `/metrics`, and with `ingest.enabled` set to `true`, it accepts authenticated pushes on `POST /api/v1/ingest/{device_id}`.
- **Server-side artwork and RetroAchievements.** `internal/artwork` resolves local catalogue box art under `artwork.local_dir` via `os.OpenRoot`, downscales and caches thumbnails on the server with 4 MiB and 16 MP decompression limits, and serves them strictly by 16-character hex ID. `internal/integrations/retroachievements` syncs user completion progress and recent box art into SQLite `ra_games`, matching muOS titles via `internal/gamematch`.
- **Direct event push in `loki_http`.** Sends gzip-compressed JSON payloads to `/loki/api/v1/push` using the Go standard library, and supports optional `X-Scope-OrgID` headers and Loki 3.x structured metadata.

## 7. Dependencies and repository layout

- SQLite storage uses `github.com/ncruces/go-sqlite3`, compiled as pure Go via AOT `wasm2go` with `CGO_ENABLED=0`, WAL mode, and `SetMaxOpenConns(1)`.
- YAML configuration parsing uses `go.yaml.in/yaml/v3`.
- All remaining HTTP, compression, cryptography, archive, templating, and CLI code uses the Go standard library packages `net/http`, `log/slog`, `compress/gzip`, `crypto/sha256`, `crypto/subtle`, `archive/zip`, `html/template`, `embed`, and `flag`.

```text
muos-observer/
├── cmd/muos-observer/          # CLI: run, demo, pack-muxzip, validate, probe, version
├── configs/
│   └── muos-observer.example.yaml
├── dashboards/                 # Zabbix 7/8 template, Grafana dashboards, contract tests
├── docs/                       # Architecture and HTTPS push docs in EN and RU
├── internal/
│   ├── artwork/                # Local catalogue reader, safe remote fetch, thumbnail cache
│   ├── config/                 # Strict YAML loader with KnownFields, defaults, validation
│   ├── engine/                 # Poll loops, push watchdog, state machine, drain analytics
│   ├── gamematch/              # Title normalization and muOS to RetroAchievements matcher
│   ├── integrations/
│   │   └── retroachievements/  # Optional RetroAchievements Web API v1 client and syncer
│   ├── model/                  # Snapshot, Event, GameRecord, SessionRecord, WrappedSummary
│   ├── muos/                   # Andromeda parsers, identity matcher, sanitizer, system map
│   ├── muxzip/                 # Personalized .muxzip builder with mode 0600
│   ├── sink/
│   │   ├── filesnapshot/       # Atomic muos.json and optional wrapped.json writer
│   │   ├── httpserver/         # Web UI, SVG Wrapped, /metrics, /api/v1/*, POST ingest
│   │   ├── jsonl/              # Logrotate-safe JSONL event writer
│   │   └── lokihttp/           # Direct Loki JSON and gzip push client
│   ├── source/webdashboard/    # Multi-site roaming HTTP client
│   └── store/                  # Pure-Go SQLite persistence, drain history, RA and Wrapped
├── presets/
│   ├── grafana-prometheus-docker/
│   ├── zabbix-alloy-systemd/
│   └── zabbix-loki-docker/
├── scripts/                    # BusyBox HTTPS push daemon and env template
├── site/                       # Static GitHub Pages site
└── testdata/andromeda/         # Sanitized /state/*.json hardware fixtures
```

## 8. Verified muOS Andromeda schema notes for `2606.0_ANDROMEDA`

These field behaviors were verified against `/state/*.json` endpoints on an Anbernic RG40XX H and saved as sanitized fixtures in `testdata/andromeda/`.

1. **Endpoints polled.** `muos-observer` reads `/state/status.json`, `/state/detail.json`, and `/state/tracker.json`. It skips `/state/activity.json` because that legacy file keys entries by display name and collides when two platforms share a game title.
2. **Unique device identity in `detail.json`.** Hardware verification reads `system.serial`, `network.mac`, `network.hostname`, and `system.device`.
3. **Confirmed units and decoding quirks in `detail.json`.**
   - `runtime.temperature` reports millidegrees Celsius, so `49958` equals `49.958 °C`.
   - `runtime.load` contains an array of numeric strings such as `["2.57", "2.53", "1.88"]` and decodes via `FlexFloat`.
   - `runtime.memory` and `runtime.swap` report kibibytes, which the parser multiplies by `1024` for bytes.
   - `processor.speed` reports kilohertz, while `processor.gpu_speed` reports hertz.
   - `battery.voltage` reports millivolts, and `battery.design` reports milliampere-hours.
   - `power` exposes OS-native counters `last_charged`, `time_on_battery`, `unplug`, `shutdown`, `boot`, `off_duration`, and `off_delta`.
   - `network` exposes Wi-Fi telemetry including `signal` in dBm, `frequency` in MHz, `ip`, `gateway`, `dns`, and `ssid`, with `ssid` redacted unless `expose_ssid` is `true`.
   - `integrity` exposes 11 boolean firmware flags for `signature`, `provenance`, `kernel`, `dtb`, `ramdisk`, `bootloader`, `boot_resources`, `scripts`, `frontend`, `device`, and `modules`.
4. **Session history in `/state/tracker.json`.**
   - Each game carries a canonical `key` such as `"fc/battletoads (usa).nes"` and a `sessions[]` array with `start`, `length`, `core`, `runtime`, `mode`, `battery`, `temperature`, `governor`, `suspends`, `ended`, and `exit`.
   - Pre-Andromeda legacy entries have empty `sessions: []` and `system: ""`, keep exact `total_time` and `launches`, and infer the system code from the `key` prefix.
5. **Active gameplay payload in `status_playing.json`.**
   - `running.content` holds `{"name", "system", "core"}` during active gameplay and `null` in menus.
   - `activity.launches` increments on launch, while `activity.total_time` and `sessions[]` in `tracker.json` finalize when the player exits a game.
