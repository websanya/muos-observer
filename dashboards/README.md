# Dashboards and Zabbix templates

**English** | [Русский](README.ru.md)

## 1. Standalone Prometheus + Grafana dashboard (`grafana-prometheus-only.json`)

Use this dashboard if you run Prometheus and Grafana without Zabbix or Loki.

- **Data sources:**
  1. **Prometheus** scraping `GET /metrics` on `muos-observer` (`sinks.http.metrics.enabled: true`).
  2. **Infinity** (`yesoreyeram-infinity-datasource`) reading `GET /api/v1/wrapped` for top games.
- **Quick start:** See [presets/grafana-prometheus-docker/docker-compose.yml](../presets/grafana-prometheus-docker/docker-compose.yml) for a complete Compose stack.

## 2. Zabbix template (`zabbix-template-muos-observer.yaml`)

- **Compatibility:** Zabbix 7.0+ and 8.0+ (active agent master item `fleet.muos.snapshot`).
- **How it works:**
  - One master item reads `/var/lib/zabbix-fleet/muos.json` every 30s.
  - Low-Level Discovery (`$.lld_devices`) provisions items for every configured handheld.
  - Nullable numeric items use `JSONPATH` plus numeric `MATCHES_REGEX` with `DISCARD_VALUE` so sleeping handhelds never turn items `Unsupported`.
  - Triggers alert on daemon staleness (`$.at`), low battery while discharging, high SoC temperature, and sustained clock skew, not normal sleep.

### Import steps
1. Put `UserParameter=fleet.muos.snapshot,cat /var/lib/zabbix-fleet/muos.json` in `/etc/zabbix/zabbix_agent2.d/muos-observer.conf`.
2. In Zabbix, go to **Data collection > Templates > Import** and select `zabbix-template-muos-observer.yaml`.
3. Link **muOS Observer by Zabbix agent** to the host running `muos-observer`.

## 3. Zabbix + Loki + Grafana dashboard (`grafana-muos-observer.json`)

- **Data sources (all configurable via top dropdowns):**
  1. **Zabbix** (`alexanderzobnin-zabbix-datasource`) for live telemetry, battery, SoC temperature, RAM, and sleep drain.
  2. **Loki** (`loki`) for operational events (`device_online`, `device_offline`, `site_changed`, `game_started`, `game_stopped`, `sleep_drain_measured`, `session_recorded`).
  3. **Infinity** (`yesoreyeram-infinity-datasource`) for SQLite Gaming Wrapped (`/api/v1/wrapped`, `/api/v1/games`, `/api/v1/sessions`).

### Import steps
1. In Grafana, go to **Dashboards > New > Import** and upload `grafana-muos-observer.json`.
2. Select your Zabbix, Loki, and Infinity data sources and set `host`, `device`, `device_name`, and `api_base`.
