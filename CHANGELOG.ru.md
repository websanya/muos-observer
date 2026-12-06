# История изменений

[English](CHANGELOG.md) | **Русский**

Все заметные изменения в `muos-observer` фиксируются в этом файле.

## [1.1.1] - 2026-12-06

### Исправлено
- **Поддержка конфигураций с двумя картами SD в `scripts/muos-push.sh` и `pack-muxzip`.** Скрипт `muos-push.sh` теперь ищет `muos-observer.env` относительно собственной директории (`dirname "$0"`), а затем проверяет `/run/muos/storage/init/` и `/mnt/mmc/MUOS/init/`. Проверено на живой системе muOS Andromeda (`2606.0_ANDROMEDA`) с двумя картами SD, где Archive Manager распаковывает `init/` в `/run/muos/storage/init/` на SD2.

## [1.1.0] - 2026-12-06

### Добавлено
- **Встроенный Web UI и карточки Gaming Wrapped.** Маршрут `GET /` показывает живое состояние консоли и топ игр, `GET /wrapped` позволяет фильтровать данные по устройству и периоду (`all`, `year`, `month`, `30d`) с экспортом в PNG в браузере, а `GET /wrapped/card.svg` рендерит векторную карточку 1080x1350 напрямую из Go.
- **Выборка Wrapped по периодам и история разряда во сне S3.** SQLite сохраняет проверенные события `sleep_drain_events`, а `GET /api/v1/wrapped` поддерживает параметры запроса `period`, `year` и `month`. Запросы за период используют датированные сессии и возвращают флаг `session_history_only: true`.
- **Эндпоинт Prometheus `/metrics` и отдельный пресет Grafana.** Включите `sinks.http.metrics.enabled: true` для сбора низкокардинальных метрик железа, батареи, дисков и игрового времени. Текущие показатели железа опускаются во время сна консоли. Добавлены `dashboards/grafana-prometheus-only.json` и `presets/grafana-prometheus-docker/`.
- **Живое демо в памяти (`muos-observer demo`).** Запускается за секунды на сдвинутых по времени фикстурах из `testdata/andromeda/`, чтобы можно было оценить `/`, `/wrapped` и `/metrics` без консоли.
- **Установщик одним файлом (`muos-observer pack-muxzip`).** Собирает персональный архив `.muxzip` (`init/muos-observer-push.sh` и `init/muos-observer.env`, права `0600`) для установки через Archive Manager в muOS без SSH.
- **Обезличенный дамп фикстур (`muos-observer probe -dump-sanitized <dir>`).** Сохраняет очищенные сырые файлы `/state/*.json` с сохранением неизвестных полей и старых префиксов ключей для отладки новых сборок muOS.
- **Публикация образов в GHCR и автоматические релизы на GitHub.** CI теперь публикует мультиархитектурные образы `ghcr.io/websanya/muos-observer` (`linux/amd64`, `linux/arm64`) и создает GitHub Releases со статическими бинарниками и `SHA256SUMS.txt` по тегам `v*`.

### Исправлено
- Устройства в режиме только push теперь используют `push.session_grace` и `push.freshness_limit` вместо значений по умолчанию из `web_dashboard.*`.
- `config.Validate()` возвращает явную ошибку при включении еще не реализованных запланированных выходов (`zabbix_trapper`, `mqtt`, `syncthing_dir`).
- Добавлены проверки нулевых указателей в `muos-observer probe` и устранены различия по времени ответа для разных `device_id` при проверке Bearer-токена.

## [1.0.0] - 2026-12-04

Первый релиз, проверенный в работе на Anbernic RG40XX H с muOS Andromeda (`2606.0_ANDROMEDA`), Zabbix 8.0, Grafana Loki 3.x + Alloy и Grafana 13.3.

### Основное
- Опрос по локальной сети с поддержкой нескольких точек (`web_dashboard`) и HTTPS-пуш из любой сети (`POST /api/v1/ingest/{device_id}` со скриптом BusyBox 5 КБ `scripts/muos-push.sh`, сравнением токенов через SHA-256 за постоянное время, защитой от gzip-бомб, привязкой `site_by_gateway` и сторожевым таймером офлайна).
- Встроенный SQLite на чистом Go (`CGO_ENABLED=0`) с идемпотентным импортом сессий `tracker.json`, нормализацией устаревших названий систем (`FC` в `Nintendo NES - Famicom`) и пользовательскими `system_aliases`.
- Атомарный `file_snapshot` (`muos.json` и опциональный `wrapped_path`), безопасный для `logrotate` журнал `jsonl_events`, прямой сжатый выход `loki_http`, активный шаблон Zabbix 7/8 и дашборд Grafana с контрактными тестами.
