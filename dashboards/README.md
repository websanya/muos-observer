# Dashboards and Zabbix templates

**English** | [Русский](README.ru.md)

## 1. Standalone Prometheus and Grafana dashboard `grafana-prometheus-only.json`

Use this dashboard if you run Prometheus and Grafana without Zabbix or Loki.

![muOS Observer Prometheus and Grafana dashboard](../docs/assets/grafana-dashboard.png)

This dashboard uses two data sources and two visualization plugins:

1. Prometheus scrapes `GET /metrics` on `muos-observer` when `sinks.http.metrics.enabled` is `true`.
2. Infinity, plugin `yesoreyeram-infinity-datasource`, reads `GET /api/v1/wrapped` for top games.
3. Business Text (`marcusolsson-dynamictext-panel`) and Business Charts (`volkovlabs-echarts-panel`) render the `v6.1` status cards, ECharts graphs, and wrapped games table.

Use [presets/grafana-prometheus-docker/docker-compose.yml](../presets/grafana-prometheus-docker/docker-compose.yml) to launch the complete Compose stack (it installs all three plugins automatically). When importing `grafana-prometheus-only.json` manually outside that stack, install those plugins and configure the `device` and `api_base` variables.

## 2. Zabbix template `zabbix-template-muos-observer.yaml`

The template supports Zabbix 7.0+ and 8.0+ using the active agent master item `fleet.muos.snapshot`.

### How it works

- One master item reads `/var/lib/zabbix-fleet/muos.json` every 30 seconds.
- Low-Level Discovery at `$.lld_devices` provisions items for every configured handheld.
- Nullable numeric items apply `JSONPATH` and numeric `MATCHES_REGEX` preprocessing with `DISCARD_VALUE` so sleeping handhelds never turn items into `Unsupported`.
- Triggers alert on daemon health via `$.observer.ok`, daemon staleness via `$.at`, low battery while discharging, high SoC temperature, and sustained clock skew, while ignoring normal sleep.

### Import steps

1. Put `UserParameter=fleet.muos.snapshot,cat /var/lib/zabbix-fleet/muos.json` in `/etc/zabbix/zabbix_agent2.d/muos-observer.conf`.
2. In Zabbix, open **Data collection**, go to **Templates**, click **Import**, and select `zabbix-template-muos-observer.yaml`.
3. Link **muOS Observer by Zabbix agent** to the host running `muos-observer`.

## 3. Zabbix, Loki, and Grafana dashboard `grafana-muos-observer.json`

You can select all three data sources from the dropdown menus at the top of the dashboard:

1. Zabbix, plugin `alexanderzobnin-zabbix-datasource`, displays live telemetry, battery, SoC temperature, RAM, and sleep drain.
2. Loki, plugin `loki`, displays operational events including `device_online`, `device_offline`, `site_changed`, `game_started`, `game_stopped`, `sleep_drain_measured`, and `session_recorded`.
3. Infinity, plugin `yesoreyeram-infinity-datasource`, queries SQLite Gaming Wrapped endpoints `/api/v1/wrapped`, `/api/v1/games`, and `/api/v1/sessions`.
4. Visualization plugins `marcusolsson-dynamictext-panel` (Business Text) and `volkovlabs-echarts-panel` (Business Charts) render the `v6.1` cards and ECharts panels.

### Import steps

1. In Grafana, open **Dashboards**, select **New**, click **Import**, and upload `grafana-muos-observer.json`.
2. Choose your Zabbix, Loki, and Infinity data sources and set `host`, `device`, `device_name`, and `api_base`.
