# `muos-observer` — Architecture & Design

> **Status:** Spec Locked for v0.1 (verified against live Anbernic RG40XX H on muOS `2606.0_ANDROMEDA`, both idle and in-game; sanitized fixtures in `testdata/andromeda/`).

## 1. Goals & Design Principles

`muos-observer` is a lightweight, open-source Go daemon that connects retro gaming handhelds running **muOS (Andromeda / MustardOS 2606.0+)** to modern observability and homelab stacks (**Zabbix, Grafana, Loki, Prometheus, Home Assistant**).

Core principles:
1. **Zero-install on the handheld (by default):** Consumes muOS Andromeda's built-in Web Dashboard JSON API (`/state/status.json`, `/state/detail.json`, `/state/tracker.json`, and optionally `/state/activity.json` if needed) and, in v0.2, an optional Syncthing-synced `MUOS/info/track/` directory. No background exporters on the handheld, no extra RAM overhead, no microSD wear, and nothing breaks on muOS upgrades.
2. **Universal core, narrow at install time:** One static Go binary (`CGO_ENABLED=0`) with minimal dependencies, pluggable **Sources** and **Sinks**, and copy-paste **Presets** (`presets/`). Operators enable only the 1–2 sinks matching their stack.
3. **Built for roaming, battery-powered devices:** Handhelds are offline/asleep 85–95% of the time and move across networks (multiple home/office sites, travel). Offline is normal state—never a false "host down" alert.
4. **Strict freshness & low-cardinality discipline:**
   - Every snapshot separates collection time (`at`), source observation time (`source_at`), and explicit validity (`ok`, `valid` flags, `null` for unknown). Stale cache reads never extend freshness; clock jumps after cold boot or suspend are guarded symmetrically.
   - Time-series backends (Zabbix / Prometheus) receive only low-cardinality dimensions (`device`, `site`, `system`, `core`). `active_game` is permitted **only** as a scalar text field/item or event payload—**never** as a Prometheus/Loki stream label or Zabbix LLD entity. High-cardinality game titles and individual sessions live in structured events (**JSONL / Loki**) and embedded **SQLite**.

---

## 2. High-Level Architecture

```text
┌───────────────────────────┐     ┌────────────────────────────────────────┐     ┌──────────────────────────────┐
│          SOURCES          │     │              CORE ENGINE               │     │       PLUGGABLE SINKS        │
├───────────────────────────┤     ├────────────────────────────────────────┤     ├──────────────────────────────┤
│ v0.1: web_dashboard (HTTP)│     │ • Single-Flight Multi-Site Roaming     │     │ v0.1:                        │
│   /state/status.json      ├────►│ • Identity Verification & Site Priority├────►│ • file_snapshot (Fleet JSON) │
│   /state/detail.json      │     │ • Symmetric Clock-Skew & Freshness     │     │   (Zabbix Agent2 + LLD)      │
│   /state/tracker.json     │     │ • State Machine + session_grace        │     │ • jsonl_events (Alloy/Vector)│
│                           │     │ • Battery Drain Analyzer (uptime+track)│     │ • http (/healthz, /api/v1/*) │
│ v0.2: syncthing_dir (FS)  ├────►│ • Sessionizer + Checkpoint Reconciler  │     │ • loki_http (direct push)    │
│   MUOS/info/track/        │     │ • Pure-Go SQLite (Wrapped > Loki TTL)  │     │ v0.2:                        │
│                           │     │                                        │     │ • zabbix_trapper (TCP 10051) │
│                           │     │                                        │     │ • http /metrics (Prometheus) │
│                           │     │                                        │     │ • mqtt (Home Assistant)      │
└───────────────────────────┘     └────────────────────────────────────────┘     └──────────────────────────────┘
```

---

## 3. Roaming, Multi-Site Polling & Device Identity

Because a handheld constantly moves between networks (e.g. multiple sites over WireGuard, or travelling offline), each device is configured with an ordered list of candidate `endpoints` plus an `identity` matcher:

### 3.1 Identity Verification (Anti-Poisoning)
- Every candidate response must pass **both** structural muOS JSON schema validation (`200 OK`, bounded body `io.LimitReader(body, max+1)`, valid required fields) **and** configured `identity` matching (e.g., `mac`, `hostname`, or device identifier—exact field locked from Andromeda fixtures in §9; `model` alone is insufficient for multi-device setups with two identical handhelds).
- If the unique identity field only exists in `/state/detail.json` (not `status.json`), a mandatory confirmation fetch of `detail.json` runs on daemon startup and on any `site` change before committing `current_site`.
- An `identity_mismatch` marks that endpoint as foreign: `current_site` and `last_seen_at` are **not** updated, probing continues to remaining endpoints within the same cycle, and a rate-limited `endpoint_identity_mismatch` event is emitted.

### 3.2 Concurrency, Priority & Adaptive Cadence
- **Single-flight poll loop per device:** A new tick never starts while the previous poll cycle for that device is still running; `sync.WaitGroup` + `context.WithTimeout` always drain all probe goroutines before the cycle ends.
- **Fast path + same-cycle fallback:** Poll the last-known active `site` first (1 GET to `/state/status.json`, timeout `1.5s`). If it fails for any reason (timeout, refused, decode error, `identity_mismatch`), probe the remaining `endpoints` concurrently **within the same cycle** (no waiting for `offline_interval`).
- **Safe cancellation & deterministic priority:** Concurrent probe goroutines are cancelled only *after* a candidate has passed full body read, JSON decode, and identity verification—never on a fast `404`/`RST` or foreign response. If 2+ endpoints respond validly in the same cycle (e.g., overlapping LAN + VPN subnets), select deterministically by `endpoints` order (highest priority first) to prevent `site_changed` flapping.
- **No stale keep-alive sockets:** The HTTP client sets `DisableKeepAlives: true` (or very short idle timeout) so S3 suspend on the handheld does not leave half-open TCP connections that stall the next wake poll.
- **Adaptive cadence:**
  - While **online**: `status.json` every `20s`, `detail.json` every `60s`, `tracker.json` on wake + on active content change + every `5m`.
  - While **offline**: back off to `offline_interval` (`60s`).

---

## 4. Freshness Contract & Data Semantics

1. **Three independent timestamps (Unix seconds, UTC):**
   - `at`: server timestamp when `muos-observer` executed the poll cycle.
   - `source_at`: timestamp reported by the handheld (or synced file).
   - `last_seen_at`: last verified contact with the handheld (informational; never used to claim current metrics are fresh).
2. **Symmetric clock-skew guard (`max_clock_skew`, default `60s`):**
   - Handhelds without battery-backed RTC (Allwinner H700) often boot with clocks shifted into the **past** (e.g., 1970 or build date) before NTP syncs, or jump on suspend resume.
   - Check `abs(source_at - at) > max_clock_skew`. When violated, `source_clock_valid = 0`, live metrics are stamped using server `at`, and `clock_skew_s` is exported as a diagnostic field.
   - While `source_clock_valid == 0`, stalled-snapshot detection uses progression of `uptime_s` (or changing payload timestamps) across consecutive polls rather than `at - source_at > freshness_limit`, avoiding false `stale_source` on live devices before NTP converges.
3. **Explicit unknown (`null` + `valid: 0`):**
   - When offline/sleeping, volatile metrics (`battery_percent`, `cpu_temp_c`, `active_game`, etc.) are `null` with `valid: 0`. Stale readings are never re-emitted as fresh.
   - `observer.ok` (`0/1`) and snapshot freshness (`at`) track daemon health independently of `device.online` (`0/1`).
4. **Bounded error classes:**
   - `offline_timeout`, `connection_refused`, `http_status`, `decode_error`, `body_too_large`, `identity_mismatch`, `stale_source`. Never raw credentials or stack traces.
5. **Event timestamp invariant (Loki retention safety):**
   - Backends like Loki often enforce short retention / `reject_old_samples_max_age` (e.g., 7 days). Therefore, the outer log timestamp (`ts`) emitted to `jsonl_events` and `loki_http` is **always server emission time (`at`)**, while historical `started_at`, `ended_at`, and `occurred_at` live inside the structured JSON payload and SQLite.

---

## 5. State Machine, Battery Analytics & Session Reconciliation

### 5.1 Presence Hysteresis (`session_grace`) & Daemon Restarts
- **Snapshot freshness vs session lifecycle are separate:** A single missed `1.5s` poll immediately marks the live poll `poll_ok: 0` / `valid: 0` (no faked fresh readings), but an active gaming session transitions to `pending_close` for `session_grace` (default `150s`) instead of splitting on brief Wi-Fi/WG/AP blips.
- If the device returns within `session_grace` with continuous `uptime_s` (`uptime_after >= uptime_before`) and the same canonical game, the session resumes seamlessly without fragmentation or a false sleep event.
- **Restart resilience:** SQLite persists `active_sessions` (updating `last_seen_at` and `battery_last` as polls arrive) and `device_state` (`pre_sleep_snapshot`, `last_site`, `last_uptime_s`, `last_tracker_baseline`).
  - On `SIGTERM`/`SIGINT`: flush SQLite WAL and JSONL cleanly **without** forcibly closing active sessions (a 5-second daemon upgrade should not split a play session).
  - On startup: inspect `active_sessions`; resume if the device is online on the same game with monotonic uptime, otherwise close with `ended_at = last_seen_at` and `close_reason = "observer_downtime"`.

### 5.2 Battery Drain Analytics (`sleep_drain` & `play_drain`)
- **Sleep drain (`sleep_battery_drain_pct`, `sleep_drain_rate_pct_per_hour`):**
  Computed on `offline → online` transitions **only when all conditions hold**:
  1. Both pre-sleep and post-wake battery readings are valid and discharging (`charging == 0`),
  2. Battery level did not increase (rules out unobserved charging),
  3. **No reboot / cold power-off:** `uptime_after >= uptime_before` (if `uptime_after < uptime_before`, classify as reboot/power-cycle and skip sleep drain),
  4. **No offline play:** tracker playtime delta across the offline window does not exceed `tracker_reconcile.delta_tolerance` (prevents offline flight gaming from inflating sleep drain),
  5. Offline interval is within `[min_duration, max_duration]` (default `30m..72h`—long enough to suppress 1%-step quantization noise, short enough to avoid hidden charge-then-discharge cycles).
- **Active play drain (`play_drain_rate_pct_per_hour`):**
  Computed on completed live gaming sessions while discharging (`duration >= 5m`).

### 5.3 Sessionizer & Checkpoint Reconciliation
Play history combines:
1. **Live feed (`status.json`):** Exact start/end timestamps, `site`, `battery_start`/`battery_end`, `core`, `runner` (`pickles` / `retroarch` / `portmaster` / `wasabi`).
2. **Cumulative tracker (`/state/tracker.json`, plus `MUOS/info/track/` via Syncthing in v0.2):** Durable totals per game that survive offline trips.

**Reconciliation rules (no double counting, no rounding drift):**
- **Canonical `game_key`:** Both live content names and tracker entries are normalized into a canonical `game_key` (while preserving `raw_title`), preventing 2x counting when `status.json` exposes a ROM path and `tracker.json` exposes a cleaned display name.
- **Checkpoint reconciliation:** Whenever a fresh `tracker.json` arrives, sum only **completed** live sessions with `ended_at <= tracker_observed_at` (never include an open in-progress session), compare against `tracker_total - last_baseline`, record a synthetic `origin="tracker_sync"` (`approximate=true`) catch-up session if the unexplained positive delta exceeds `delta_tolerance` (`60s`), and **reset `last_baseline` directly to `tracker_total`** (eliminating cumulative rounding drift).
- **Out-of-order protection (v0.2 `syncthing_dir` vs HTTP):** A stale Syncthing file with `total < last_baseline` and an older `mtime`/`source_at` is ignored. `tracker_baseline_reset` (e.g. user wiped tracker or reflashed SD) is accepted only from authoritative HTTP `tracker.json` (or repeated confirmation).

---

## 6. Sinks, Contracts & Deployment Presets

All sinks implement a single `Sink` interface (`PublishSnapshot`, `PublishEvents`, `Close`) and remain **disabled unless explicitly configured**.

### 6.1 `file_snapshot` (v0.1 — Fleet JSON Contract for Zabbix Agent 2)
Supports 1..N devices in a single atomic file without collisions:

```json
{
  "schema_version": 1,
  "at": 1733300000,
  "observer": {
    "ok": 1,
    "version": "0.1.0"
  },
  "lld_devices": [
    { "id": "rg40xxh", "name": "Anbernic RG40XX H", "model": "rg40xx-h" }
  ],
  "devices": {
    "rg40xxh": {
      "online": 1,
      "valid": 1,
      "source_clock_valid": 1,
      "source_at": 1733299998,
      "last_seen_at": 1733300000,
      "site": "home",
      "error": null,
      "values": {
        "battery_percent": 74,
        "battery_charging": 0,
        "uptime_s": 5420,
        "active_game": "Chrono Trigger",
        "active_core": "snes9x",
        "active_runner": "pickles"
      },
      "field_valid": {
        "battery_percent": 1,
        "battery_charging": 1,
        "uptime_s": 1
      }
    }
  }
}
```

- **Atomic write rules:** Create temp file **in the same directory** (e.g., `/var/lib/zabbix-fleet/.muos.json.tmp.*` — never `/tmp`, which breaks `rename` with `EXDEV` under `systemd` `PrivateTmp=true`), `Chmod(0644)` **before** `Rename`, then `Rename` atomically.
- **Zabbix 8.0 template rules:**
  - Single master item (`vfs.file.contents[/var/lib/zabbix-fleet/muos.json]`) + LLD on `$.lld_devices` + dependent items `$.devices['{#DEVICE_ID}'].*`.
  - All volatile numeric dependent items **must** include preprocessing `Custom on fail -> Discard value` (and/or check `field_valid == 1`) so JSON `null` never turns items `Unsupported`.
  - Observer liveness trigger checks both `$.observer.ok == 0` **and** `fuzzytime(180)=0` / `nodata(180)=1` on `$.at`.

### 6.2 `jsonl_events` (v0.1 — Alloy / Vector / Promtail)
- Default file mode **`0640`** (owned by `muos-observer`, readable by `alloy`/`adm` group—never `0600` if Alloy runs as its own user).
- **Logrotate policy:** Strictly `create 0640` + `delaycompress` (so Alloy finishes tailing `.1` before gzip). **`copytruncate` is forbidden** (causes line loss and broken tail offsets).
- **Reopen logic:** Reopen the file handle both on `SIGHUP` **and** automatically when `os.SameFile(openFileInfo, statInfo)` reports a rotated/replaced inode before writing. Each event is flushed in a single `Write([]byte(line + "\n"))`.

### 6.3 Unified `http` Sink (v0.1 API + v0.2 Prometheus)
One HTTP listener (default `127.0.0.1:9477`) using Go stdlib `net/http.ServeMux` with explicit server timeouts (`ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`):
- `GET /healthz` — liveness & last poll status.
- `GET /api/v1/status`, `/api/v1/games`, `/api/v1/sessions`, `/api/v1/wrapped` — read-only JSON endpoints backed by SQLite for **Grafana Infinity** (solves short Loki retention such as 7 days).
- `GET /metrics` (**v0.2**) — OpenMetrics / Prometheus endpoint (strictly low-cardinality metrics).

### 6.4 Direct Push & Community Sinks
- `loki_http` (**v0.1**): Pure stdlib `net/http` + `compress/gzip` + JSON (`/loki/api/v1/push`), supporting Loki 3.x 3-element `[ns, line, structured_metadata]` tuples without Protobuf/gRPC dependencies.
- `zabbix_trapper` (**v0.2**): Native Go Zabbix sender protocol (TCP `10051`) mapping `devices[].id` to standalone Zabbix hosts via validated `host_map`. On `valid == 0`, volatile numeric metrics are omitted completely (only `observer.ok`, `device.online=0`, `device.valid=0`, `device.site`, `device.error`, `device.last_seen_at` are sent).
- `mqtt` (**v0.2**): Home Assistant MQTT Auto-Discovery (`battery`, `online`, `site`, `current_game`, `charging`).

### 6.5 Phased Delivery Scope
- **v0.1 (Focused MVP):**
  - Sources: `web_dashboard` (multi-site roaming + `identity` check).
  - Core: state machine with `session_grace`, symmetric `max_clock_skew`, `sleep_drain` (with `uptime` + `tracker` guards), SQLite + checkpoint reconciliation.
  - Sinks: `file_snapshot`, `jsonl_events`, `http` (`/healthz` + `/api/v1/*`), `loki_http`.
  - CLI: `muos-observer run`, `validate`, `probe <url>`.
  - Presets: `presets/zabbix-alloy-systemd/` (native Linux systemd pattern) and `presets/zabbix-loki-docker/`.
- **v0.2 (Community Expansion):**
  - `syncthing_dir` source (polling `os.ReadDir`/`os.Stat`, ignoring `.syncthing.*.tmp` & `sync-conflict`).
  - `zabbix_trapper`, `http /metrics` (Prometheus), `mqtt` (Home Assistant).
  - `muos-observer init` interactive wizard + Prometheus/Grafana & Home Assistant presets.

---

## 7. Go Stack & Dependency Hygiene (`govulncheck`-first)

To keep the static binary compact, `CGO_ENABLED=0`-compatible, and effortless to audit with `govulncheck`:
- **SQLite:** Prefer **`github.com/ncruces/go-sqlite3`** (pure-Go AOT `wasm2go`, tiny dependency graph, fast upstream SQLite tracking) with `db.SetMaxOpenConns(1)`, `PRAGMA journal_mode=WAL`, and `PRAGMA busy_timeout=5000`.
- **YAML:** **`go.yaml.in/yaml/v3`** (maintained fork; replaces archived `gopkg.in/yaml.v3`; zero transitive deps).
- **Stdlib everywhere else:** `flag` (CLI), `log/slog` (logging), `net/http` (HTTP client & server), `compress/gzip` + `encoding/json` (Loki push & snapshots), `os.SameFile` (log rotation detection).

### Repository Layout
```text
muos-observer/
├── cmd/muos-observer/          # CLI: run, validate, probe (v0.2: init)
├── configs/
│   └── muos-observer.example.yaml
├── docs/
│   └── ARCHITECTURE.md
├── internal/
│   ├── config/                 # YAML loader, validation, defaults
│   ├── model/                  # Canonical DeviceSnapshot, Event, Session, Freshness
│   ├── muos/                   # Version-tolerant Andromeda parsers & game_key normalizer
│   ├── source/
│   │   ├── webdashboard/       # Multi-site HTTP client, identity check, roaming probe
│   │   └── syncthing/          # (v0.2) Local FS poller for MUOS/info/track
│   ├── engine/                 # Single-flight loop, state machine, drain analyzer, reconciler
│   ├── store/                  # SQLite persistence (active_sessions, device_state, sessions, totals)
│   └── sink/
│       ├── filesnapshot/       # Atomic fleet JSON writer
│       ├── jsonl/              # Logrotate-safe JSONL writer (SIGHUP + os.SameFile)
│       ├── httpserver/         # Unified /healthz, /api/v1/*, (v0.2 /metrics)
│       ├── lokihttp/           # Direct Loki JSON+gzip push
│       ├── zabbixtrapper/      # (v0.2) Native TCP 10051 sender
│       └── mqtt/               # (v0.2) Home Assistant Auto-Discovery
├── presets/
│   ├── zabbix-alloy-systemd/
│   └── zabbix-loki-docker/
├── dashboards/                 # Grafana dashboard JSON & Zabbix 8.0 template YAML
└── testdata/andromeda/         # Real anonymized /state/*.json fixtures
```

---

## 8. Security & Operational Hygiene

- **Read-only toward handhelds:** Only HTTP `GET` requests to `/state/*.json`.
- **Bounded I/O:** Strict per-request timeouts (`1.5–3s`), hard body cap (`io.LimitReader(body, max+1)`), explicit HTTP server timeouts, no secrets in logs or snapshots.
- **Permissions:** Fleet snapshot `0644`, JSONL event log `0640` (shared read group for Alloy), SQLite DB `0600`.
- **Systemd hardening:** Dedicated non-root user, `ProtectSystem=strict`, `ProtectHome=true`, `NoNewPrivileges=yes`, `PrivateTmp=true`, explicit `ReadWritePaths` for `/var/lib/muos-observer`, `/var/lib/zabbix-fleet`, and `/var/log/muos-observer`.

---

## 9. Verified muOS Andromeda Schema Notes (`2606.0_ANDROMEDA`)

Confirmed directly against live endpoints on Anbernic RG40XX H (`testdata/andromeda/`):

1. **Endpoints used:** `/state/status.json`, `/state/detail.json`, `/state/tracker.json`. `/state/activity.json` is legacy/redundant (keyed by display name, prone to cross-platform title collisions) and is **not** polled.
2. **Unique device identity (in `detail.json` only):**
   - `system.serial` (chip serial), `network.mac`, `network.hostname`, `system.device` (`"rg40xx-h"`).
   - Because `status.json` does not include `serial`/`mac`/`hostname`, confirmation via `detail.json` is mandatory on daemon startup and whenever `site` changes.
3. **Confirmed units & quirks in `detail.json`:**
   - `runtime.temperature`: millidegrees Celsius (`49958` = `49.958 °C`).
   - `runtime.load`: array of **strings** (`["2.57", "2.53", "1.88"]`), parsed via `strconv.ParseFloat`.
   - `runtime.memory` / `runtime.swap`: KiB (`* 1024` for bytes).
   - `processor.speed`: kHz (`1800000` = `1800 MHz`); `processor.gpu_speed`: Hz (`360000000` = `360 MHz`).
   - `battery.voltage`: mV (`4085` = `4.085 V`); `battery.design`: mAh (`3200`).
   - `power`: OS-native power analytics already present (`last_charged`, `time_on_battery`, `unplug`, `shutdown`, `boot`, `off_duration`, `off_delta`) — complements live S3 `sleep_drain`!
   - `network`: includes client-side Wi-Fi telemetry (`ssid`, `signal` dBm, `frequency` MHz, `ip`, `gateway`, `dns`). `ssid` is opt-in/redacted by default in public snapshots if desired.
   - `integrity`: 11 boolean flags (`signature`, `provenance`, `kernel`, `dtb`, `ramdisk`, `bootloader`, `boot_resources`, `scripts`, `frontend`, `device`, `modules`).
4. **Native session history in `/state/tracker.json`:**
   - Each game already has a canonical `key` (e.g. `"fc/battletoads (usa).nes"`) and an explicit `sessions[]` array with exact `start`, `length`, `core`, `runtime` (`pickles` / `retroarch` / `external`), `mode` (`handheld` / `console`), `battery` (nullable `%` delta), `temperature` (`°C`), `governor`, `suspends`, `ended` (`normal` / `error`), and `exit` (exit code).
   - This makes offline session ingestion **100% deterministic and idempotent** by natural key `(device_id, game_key, start)`—eliminating guesswork for Andromeda sessions, while legacy pre-Andromeda games (`sessions: []`, `system: ""`) retain exact `total_time`/`launches` and infer system code from the `key` prefix (`fc/`, `gba/`, `psp/`, etc.).
5. **Active-gameplay `running` payload (verified in `status_playing.json`):**
   - `running.process`: `"retroarch"` (or `"pickles"` / `"muxfrontend"` when idle), `running.module`: `""` in-game vs frontend module name (`"muxwebserv"`, etc.) in menus.
   - `running.elapsed`: nullable (`*int64`, observed `null` during RetroArch play).
   - `running.content`: JSON **object** `{"name", "system", "core"}` while playing, `null` when idle in menus.
   - `activity.launches` increments immediately on game launch, while `activity.total_time` and `tracker.json -> sessions[]` are finalized on content exit. Therefore, live `status.json` drives real-time **"Currently Playing"** state and live start/stop events, while `tracker.json -> sessions[]` is the authoritative, idempotent source for completed session records (`(device_id, game.key, start)`).
