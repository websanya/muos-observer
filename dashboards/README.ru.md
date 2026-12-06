# Дашборды Grafana и шаблоны Zabbix

[English](README.md) | **Русский**

## 1. Отдельный дашборд Prometheus и Grafana (`grafana-prometheus-only.json`)

Используйте этот дашборд, если у вас работают Prometheus и Grafana без Zabbix и Loki.

- **Источники данных.**
  1. **Prometheus**, опрашивающий `GET /metrics` у `muos-observer` (`sinks.http.metrics.enabled: true`).
  2. **Infinity** (`yesoreyeram-infinity-datasource`), читающий `GET /api/v1/wrapped` для таблицы топ игр.
- **Быстрый старт.** Готовый стек Docker Compose лежит в [presets/grafana-prometheus-docker/docker-compose.yml](../presets/grafana-prometheus-docker/docker-compose.yml).

## 2. Шаблон Zabbix (`zabbix-template-muos-observer.yaml`)

- **Совместимость.** Zabbix 7.0+ и 8.0+ (мастер-элемент активного агента `fleet.muos.snapshot`).
- **Как это работает.**
  - Один мастер-элемент читает `/var/lib/zabbix-fleet/muos.json` каждые 30 секунд.
  - Правило обнаружения Low-Level Discovery (`$.lld_devices`) автоматически создает элементы данных для каждой настроенной консоли.
  - Числовые поля, которые могут быть `null`, используют `JSONPATH` и числовой `MATCHES_REGEX` с опцией `DISCARD_VALUE`, чтобы спящие консоли никогда не переводили элементы в статус `Unsupported`.
  - Триггеры срабатывают на зависание демона (`$.at`), низкий заряд при разрядке, высокую температуру SoC и длительное расхождение часов, но не на обычный сон.

### Шаги импорта
1. Добавьте строку `UserParameter=fleet.muos.snapshot,cat /var/lib/zabbix-fleet/muos.json` в `/etc/zabbix/zabbix_agent2.d/muos-observer.conf`.
2. В веб-интерфейсе Zabbix перейдите в **Data collection > Templates > Import** и выберите `zabbix-template-muos-observer.yaml`.
3. Привяжите шаблон **muOS Observer by Zabbix agent** к узлу, на котором работает `muos-observer`.

## 3. Дашборд Zabbix + Loki + Grafana (`grafana-muos-observer.json`)

- **Источники данных (настраиваются через верхние выпадающие списки).**
  1. **Zabbix** (`alexanderzobnin-zabbix-datasource`) для живой телеметрии, батареи, температуры SoC, RAM и разряда во сне.
  2. **Loki** (`loki`) для операционных событий (`device_online`, `device_offline`, `site_changed`, `game_started`, `game_stopped`, `sleep_drain_measured`, `session_recorded`).
  3. **Infinity** (`yesoreyeram-infinity-datasource`) для SQLite Gaming Wrapped (`/api/v1/wrapped`, `/api/v1/games`, `/api/v1/sessions`).

### Шаги импорта
1. В Grafana откройте **Dashboards > New > Import** и загрузите `grafana-muos-observer.json`.
2. Выберите ваши источники Zabbix, Loki и Infinity, затем задайте переменные `host`, `device`, `device_name` и `api_base`.
