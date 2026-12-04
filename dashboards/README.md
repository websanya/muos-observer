# Dashboards & Zabbix Templates

## 1. Zabbix Template (`zabbix-template-muos-observer.yaml`)

- **Compatibility:** Zabbix **7.0+** and **8.0+** (exported in 7.0 schema for forward compatibility).
- **How it works:**
  - One master item (`fleet.muos.snapshot`, every 30s) reads the atomic JSON snapshot written by `muos-observer` (`/var/lib/zabbix-fleet/muos.json`).
  - Uses Low-Level Discovery (`$.lld_devices`) to automatically provision items for 1..N handhelds.
  - Every nullable numeric item uses two-step preprocessing (`JSONPATH` + numeric `MATCHES_REGEX` with `error_handler: DISCARD_VALUE`) so `null` values while the handheld sleeps **never** turn items `Unsupported`.
  - No noisy "host offline" triggers: alerts only fire if `muos-observer` itself becomes unhealthy/stale (`fuzzytime`/`nodata` on `$.at`), battery drops below `{$MUOS.BATTERY.LOW_PCT}` while online & discharging, SoC exceeds `{$MUOS.TEMP.HIGH_C}`, or clock skew persists for >10m.

### Import steps
1. Ensure `/etc/zabbix/zabbix_agent2.d/muos-observer.conf` contains:
   ```ini
   UserParameter=fleet.muos.snapshot,cat /var/lib/zabbix-fleet/muos.json
   ```
   *(Alternatively, change the master item key to `vfs.file.contents[/var/lib/zabbix-fleet/muos.json]` if you prefer zero `UserParameter` config.)*
2. In Zabbix UI: **Data collection → Templates → Import** → select `zabbix-template-muos-observer.yaml`.
3. Link template **`muOS Observer by Zabbix agent`** to the host running `muos-observer` (e.g., `monitoring-host`).

## 2. Grafana Dashboard (`grafana-muos-observer.json`)

- **Data sources used (all configurable via top-level template variables):**
  1. **Zabbix** (`alexanderzobnin-zabbix-datasource`) — live status, site, battery/charging, SoC temperature, CPU freq, RAM/load, power off-delta & sleep drain.
  2. **Loki** (`loki`) — operational event stream (`device_online`, `device_offline`, `site_changed`, `game_started`, `game_stopped`, `sleep_drain_measured`, `session_recorded`).
  3. **Infinity** (`yesoreyeram-infinity-datasource`) — long-term SQLite Gaming Wrapped (`/api/v1/wrapped`, `/api/v1/games`, `/api/v1/sessions`) that survives short Loki retention windows (e.g., 7 days).

### Import steps
1. In Grafana UI: **Dashboards → New → Import** → upload `grafana-muos-observer.json`.
2. Select your Zabbix, Loki, and Infinity data sources in the top dropdowns and set `host`, `device`, `device_name`, and `api_base` (e.g. `http://127.0.0.1:9477` when Grafana and `muos-observer` share a host/network).
