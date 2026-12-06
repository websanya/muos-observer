# `muos-observer` — Architecture & Design

**English** | [Русский](ARCHITECTURE.ru.md)

`muos-observer` is a static Go daemon (`CGO_ENABLED=0`) that connects retro gaming handhelds running **muOS Andromeda (`2606.0+`)** to **Zabbix, Loki, and Grafana** without requiring a heavy exporter on the handheld.

## 1. Design Principles

1. **Zero-install pull or lightweight POSIX push:**
   - **Pull mode (LAN / VPN):** Polls muOS Andromeda's built-in Web Dashboard JSON API (`/state/status.json`, `/state/detail.json`, `/state/tracker.json`). Nothing runs on the handheld.
   - **HTTPS Push mode (any internet):** Uses a 5 KB BusyBox script (`scripts/muos-push.sh`) in `MUOS/init/` that reads `/state/*.json` into `/tmp` tmpfs (zero microSD writes) and sends gzipped `POST` payloads (~1 KB/tick) over port 443.
2. **Universal core, narrow at install time:** One static binary with pure-Go SQLite, pluggable sinks (disabled unless configured), and ready-to-use systemd/Docker presets (`presets/`).
3. **Built for roaming, battery-powered devices:** Handhelds spend 85–95% of their time asleep or offline across changing networks. Offline is normal state—never a false "host down" alert.
4. **Strict freshness & low-cardinality discipline:**
   - Every snapshot separates server `at`, device `source_at`, and `last_seen_at`, with explicit `valid` flags and JSON `null` for unknown values.
   - Time-series sinks receive only low-cardinality dimensions (`device`, `site`, `system`, `core`). `active_game` is exported only as a scalar text field or event payload—never as a Loki stream label or Zabbix LLD entity. High-cardinality titles and sessions live in SQLite and structured JSONL/Loki events.

---

## 2. High-Level Architecture

```text
┌──────────────────────────────┐     ┌────────────────────────────────────────┐     ┌──────────────────────────────┐
│           SOURCES            │     │              CORE ENGINE               │     │       PLUGGABLE SINKS        │
├──────────────────────────────┤     ├────────────────────────────────────────┤     ├──────────────────────────────┤
│ web_dashboard (HTTP pull)    │     │ • Multi-Site Roaming & Site Priority   │     │ • file_snapshot (Fleet JSON  │
│   /state/status.json         ├────►│ • Identity Verification (serial/MAC)   ├────►│   + optional wrapped.json)   │
│   /state/detail.json         │     │ • Symmetric Clock-Skew & Freshness     │     │ • jsonl_events (Alloy/Vector)│
│   /state/tracker.json        │     │ • Presence State Machine + grace       │     │ • http (/healthz, /api/v1/*, │
│                              │     │ • Sleep & Play Battery Drain Analyzer  │     │   POST /api/v1/ingest/{id})  │
│ push (HTTPS ingest)          ├────►│ • Idempotent Tracker Ingestion         │     │ • loki_http (direct push)    │
│   POST /api/v1/ingest/{id}   │     │ • Pure-Go SQLite (Gaming Wrapped)      │     │                              │
└──────────────────────────────┘     └────────────────────────────────────────┘     └──────────────────────────────┘
```

---

## 3. Transport Modes & Device Identity

### 3.1 Identity Verification (Anti-Poisoning)
- Every candidate payload must pass structural muOS JSON validation (`io.LimitReader(body, max+1)` + required fields) and match configured `identity` constraints (`serial`, `mac`, `hostname`, `device`) from `/state/detail.json`.
- Because `status.json` does not contain unique hardware identifiers, `detail.json` confirmation is mandatory on startup and on site changes (pull mode), and before the first push is accepted after daemon restart (push mode returns `422 detail_required_for_identity`, prompting `muos-push.sh` to include `detail.json` on the next tick).
- An `identity_mismatch` rejects the foreign response without poisoning state and emits a rate-limited mismatch event.

### 3.2 Multi-Site Pull (`web_dashboard`)
- **Single-flight per device:** Each device runs its own poll loop with adaptive cadence (`online_interval` default `20s`, `offline_interval` default `60s`, `detail_interval` `60s`, `tracker_interval` `5m`).
- **Fast path + concurrent fallback:** Probes `last_site` first; on miss, probes all remaining configured endpoints concurrently within the same cycle and selects deterministically by configured list order.
- **No stale keep-alive sockets:** `DisableKeepAlives: true` avoids hanging half-open TCP sockets across S3 suspend/resume.

### 3.3 Anywhere HTTPS Push (`push` + `sinks.http.ingest`)
- Per-device Bearer token (`token_file` / `token_env` / `token`, minimum 32 chars) verified with constant-time SHA-256 comparison scoped to `{device_id}` plus per-IP auth-failure and per-device token-bucket rate limiting.
- Dual payload caps: `http.MaxBytesReader` on compressed HTTP body (`max_compressed_bytes`, default `1 MiB`) and `io.LimitReader` after gzip decompression (`max_uncompressed_bytes`, default `4 MiB`).
- **Sticky `site_by_gateway`:** Maps `detail.network.gateway` to a friendly site label and retains it across subsequent status-only pushes while `status.address` matches the last `detail.network.ip`.
- **Offline watchdog:** Transitions a push-only device to `online: 0` (`offline_timeout`) once `freshness_limit` elapses without a push, while keeping the fleet snapshot timestamp `at` fresh so observer liveness stays green.

---

## 4. Freshness Contract & Data Semantics

1. **Three independent timestamps (Unix seconds, UTC):** `at` (server poll/publish time), `source_at` (handheld epoch), and `last_seen_at` (last verified contact).
2. **Symmetric clock-skew guard (`max_clock_skew`, default `60s`):** Handhelds without battery-backed RTC often boot with clocks in the past before NTP syncs. When `abs(source_at - at) > max_clock_skew`, `source_clock_valid = 0` and stalled-source detection falls back to `uptime_s` progression instead of false `stale_source` errors.
3. **Explicit unknown (`null` + `valid: 0`):** Volatile fields serialize as JSON `null` while offline; stale measurements are never re-emitted as fresh.
4. **Bounded error classes:** `offline_timeout`, `connection_refused`, `http_status`, `decode_error`, `body_too_large`, `identity_mismatch`, `stale_source`.
5. **Loki retention safety:** Outer event `ts` is always server emission time (UTC); historical `started_at` / `ended_at` live inside the JSON payload and SQLite.

---

## 5. State Machine, Battery Analytics & Sessions

### 5.1 Presence Hysteresis (`session_grace`) & Restarts
- Brief Wi-Fi blips immediately flip live snapshot `valid: 0` without faking metrics, while an open gaming session stays alive in SQLite `active_sessions` for `session_grace` (default `150s`) before closing.
- Graceful shutdown (`SIGINT`/`SIGTERM`) flushes SQLite WAL and JSONL without splitting active sessions; on startup, unexpired sessions with monotonic `uptime_s` resume seamlessly.

### 5.2 Battery Drain Analytics
- **OS-native `power.off_delta`:** Tracks shutdown → boot battery drop reported directly by muOS `detail.json` (`power_off_drain_measured`).
- **Live S3 `sleep_drain_pct` / `sleep_drain_pct_per_h`:** Computed on `offline → online` transitions only when discharging (`charging == 0`), battery did not increase, `uptime_s` did not reset (reboot guard), tracker playtime delta stayed within `delta_tolerance` (offline play guard), and sleep duration is within `[30m, 72h]`.
- **Active `play_drain_pct_per_h`:** Computed on completed discharging live sessions of at least `5m`.

### 5.3 Idempotent Tracker & System Normalization
- `tracker.json` entries upsert cumulative game stats into SQLite `games` and insert individual `sessions[]` idempotently by natural key `(device_id, game_key, start_at)`.
- `analytics.normalize_legacy_systems` (enabled by default) maps pre-Andromeda folder prefixes (`FC`, `GBA`, `SFC`, `MD`, etc.) onto canonical Andromeda system names so playtime breakdowns do not split across OS upgrades. User-defined case-insensitive `analytics.system_aliases` take highest precedence.

---

## 6. Sinks & Operational Contracts

All sinks implement `engine.Sink` (`PublishSnapshot`, `PublishEvents`, `Close`) and stay disabled unless configured.

- **`file_snapshot`:** Atomically writes `muos.json` (`schema_version: 1`, `lld_devices`, `devices`) via temp file in the target directory (safe under systemd `PrivateTmp=true`), `Chmod` before `Rename`. Optional `wrapped_path` atomically exports the SQLite `WrappedSummary` JSON alongside `muos.json` for air-gapped or internal-network Grafana Infinity proxies.
- **`jsonl_events`:** `0640` JSONL log safe with `logrotate` `create` + `delaycompress` (reopens on `SIGHUP` and automatically via `os.SameFile`).
- **`http`:** Single `net/http` listener (default `127.0.0.1:9477`) with explicit timeouts and security headers serving `/healthz`, read-only `/api/v1/{status,games,sessions,wrapped}`, and hardened `POST /api/v1/ingest/{device_id}`.
- **`loki_http`:** Pure stdlib gzip+JSON push to `/loki/api/v1/push` with optional `X-Scope-OrgID` and Loki 3.x structured metadata.

---

## 7. Dependencies & Repository Layout

- **SQLite:** `github.com/ncruces/go-sqlite3` (pure-Go AOT `wasm2go`, `CGO_ENABLED=0`, WAL mode, `SetMaxOpenConns(1)`).
- **YAML:** `go.yaml.in/yaml/v3`.
- **Everything else:** Go standard library (`net/http`, `log/slog`, `compress/gzip`, `crypto/sha256`, `crypto/subtle`, `flag`).

```text
muos-observer/
├── cmd/muos-observer/          # CLI: run, validate, probe, version
├── configs/
│   └── muos-observer.example.yaml
├── dashboards/                 # Zabbix 7/8 active template, Grafana dashboard & contract test
├── docs/
│   ├── ARCHITECTURE.md
│   └── HTTPS-PUSH.md
├── internal/
│   ├── config/                 # Strict YAML loader (KnownFields), defaults, validation
│   ├── engine/                 # Poll loops, push watchdog, state machine, drain & tracker ingestion
│   ├── model/                  # Snapshot, Event, GameRecord, SessionRecord, WrappedSummary
│   ├── muos/                   # Andromeda parsers, identity matcher, system normalizer
│   ├── sink/
│   │   ├── filesnapshot/       # Atomic fleet & optional wrapped JSON writer
│   │   ├── httpserver/         # /healthz, /api/v1/*, hardened POST /api/v1/ingest/{device_id}
│   │   ├── jsonl/              # Logrotate-safe JSONL writer
│   │   └── lokihttp/           # Direct Loki JSON+gzip push
│   ├── source/webdashboard/    # Multi-site roaming HTTP client
│   └── store/                  # Pure-Go SQLite persistence & Wrapped queries
├── presets/
│   ├── zabbix-alloy-systemd/
│   └── zabbix-loki-docker/
├── scripts/                    # BusyBox HTTPS push daemon + env template
└── testdata/andromeda/         # Sanitized live /state/*.json fixtures
```

---

## 8. Verified muOS Andromeda Schema Notes (`2606.0_ANDROMEDA`)

Confirmed directly against live endpoints on Anbernic RG40XX H (`testdata/andromeda/`):

1. **Endpoints used:** `/state/status.json`, `/state/detail.json`, `/state/tracker.json`. `/state/activity.json` is legacy/redundant (keyed by display name, prone to cross-platform title collisions) and is not polled.
2. **Unique device identity (in `detail.json` only):** `system.serial`, `network.mac`, `network.hostname`, `system.device`.
3. **Confirmed units & quirks in `detail.json`:**
   - `runtime.temperature`: millidegrees Celsius (`49958` = `49.958 °C`).
   - `runtime.load`: array of numeric strings (`["2.57", "2.53", "1.88"]`), decoded via `FlexFloat`.
   - `runtime.memory` / `runtime.swap`: KiB (`* 1024` for bytes).
   - `processor.speed`: kHz; `processor.gpu_speed`: Hz.
   - `battery.voltage`: mV; `battery.design`: mAh.
   - `power`: OS-native `last_charged`, `time_on_battery`, `unplug`, `shutdown`, `boot`, `off_duration`, `off_delta`.
   - `network`: Wi-Fi telemetry (`ssid` redacted by default unless `expose_ssid: true`, `signal` dBm, `frequency` MHz, `ip`, `gateway`, `dns`).
   - `integrity`: 11 boolean flags (`signature`, `provenance`, `kernel`, `dtb`, `ramdisk`, `bootloader`, `boot_resources`, `scripts`, `frontend`, `device`, `modules`).
4. **Native session history in `/state/tracker.json`:**
   - Each game carries a canonical `key` (e.g. `"fc/battletoads (usa).nes"`) and `sessions[]` with `start`, `length`, `core`, `runtime`, `mode`, `battery`, `temperature`, `governor`, `suspends`, `ended`, `exit`.
   - Legacy pre-Andromeda games (`sessions: []`, `system: ""`) retain exact `total_time`/`launches` and infer system code from the `key` prefix.
5. **Active-gameplay `running` payload (`status_playing.json`):**
   - `running.content` is `{"name", "system", "core"}` while playing and `null` in menus.
   - `activity.launches` increments on launch; `activity.total_time` and `tracker.json -> sessions[]` finalize on exit.
