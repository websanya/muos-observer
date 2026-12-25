# Дашборды Grafana и шаблоны Zabbix

[English](README.md) | **Русский**

## 1. Отдельный дашборд Prometheus и Grafana `grafana-prometheus-only.json`

Используйте этот дашборд, если у вас работают Prometheus и Grafana без Zabbix и Loki.

![Дашборд muOS Observer для Prometheus и Grafana](../docs/assets/grafana-dashboard.png)

Источники данных и плагины визуализации:

1. Prometheus опрашивает `GET /metrics` у `muos-observer` при включенном `sinks.http.metrics.enabled: true`.
2. Infinity, плагин `yesoreyeram-infinity-datasource`, читает `GET /api/v1/wrapped` для таблицы популярных игр.
3. Business Text (`marcusolsson-dynamictext-panel`) и Business Charts (`volkovlabs-echarts-panel`) рисуют карточки `v6.1`, графики ECharts и таблицу игр.

Запустите готовый стек Docker Compose из [presets/grafana-prometheus-docker/docker-compose.yml](../presets/grafana-prometheus-docker/docker-compose.yml), он сам ставит все три плагина. При ручном импорте `grafana-prometheus-only.json` вне этого стека поставьте эти плагины и задайте переменные `device` и `api_base`.

## 2. Шаблон Zabbix `zabbix-template-muos-observer.yaml`

Шаблон работает в Zabbix 7.0+ и 8.0+ через мастер-элемент активного агента `fleet.muos.snapshot`.

### Как это работает

- Один мастер-элемент читает `/var/lib/zabbix-fleet/muos.json` каждые 30 секунд.
- Правило обнаружения Low-Level Discovery по пути `$.lld_devices` создает элементы данных для каждой настроенной консоли.
- Для числовых полей, которые могут принимать `null`, настроена предобработка `JSONPATH` и числовой `MATCHES_REGEX` с действием `DISCARD_VALUE`, чтобы спящие консоли не переводили элементы в статус `Unsupported`.
- Триггеры срабатывают на сбой демона по `$.observer.ok`, зависание снимка по `$.at`, низкий заряд при разрядке, высокую температуру SoC и длительное расхождение часов, но игнорируют обычный сон.

### Шаги импорта

1. Добавьте строку `UserParameter=fleet.muos.snapshot,cat /var/lib/zabbix-fleet/muos.json` в `/etc/zabbix/zabbix_agent2.d/muos-observer.conf`.
2. В веб-интерфейсе Zabbix откройте **Data collection**, перейдите в **Templates**, нажмите **Import** и выберите `zabbix-template-muos-observer.yaml`.
3. Привяжите шаблон **muOS Observer by Zabbix agent** к узлу, на котором работает `muos-observer`.

## 3. Дашборд Zabbix, Loki и Grafana `grafana-muos-observer.json`

Вы можете выбрать все три источника данных в выпадающих списках в верхней части дашборда:

1. Zabbix, плагин `alexanderzobnin-zabbix-datasource`, показывает текущую телеметрию, заряд батареи, температуру SoC, RAM и разряд во сне.
2. Loki, плагин `loki`, отображает операционные события `device_online`, `device_offline`, `site_changed`, `game_started`, `game_stopped`, `sleep_drain_measured` и `session_recorded`.
3. Infinity, плагин `yesoreyeram-infinity-datasource`, запрашивает данные SQLite Gaming Wrapped с маршрутов `/api/v1/wrapped`, `/api/v1/games` и `/api/v1/sessions`.
4. Плагины визуализации `marcusolsson-dynamictext-panel` (Business Text) и `volkovlabs-echarts-panel` (Business Charts) рисуют карточки `v6.1` и графики ECharts.

### Шаги импорта

1. В Grafana откройте **Dashboards**, нажмите **New**, выберите **Import** и загрузите `grafana-muos-observer.json`.
2. Выберите ваши источники Zabbix, Loki и Infinity, затем задайте переменные `host`, `device`, `device_name` и `api_base`.
