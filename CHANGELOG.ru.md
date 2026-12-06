# История изменений

[English](CHANGELOG.md) | **Русский**

Этот файл содержит историю всех заметных изменений в `muos-observer`.

## [1.2.0], 2026-12-06

### Добавлено
- **Серверный резолвер обложек игр и кеш миниатюр.** Пакет `internal/artwork` читает обложки из опционального локального каталога `artwork.local_dir` в формате каталога muOS через `os.OpenRoot`, а также кеширует скачанные обложки и иконки RetroAchievements в `artwork.cache_dir` с лимитом 4 МиБ, проверкой размеров до 4096x4096 и 16 Мп и сжатием на чистом Go до 240 пикселей. Маршрут `GET /api/v1/artwork/{id}` отдает миниатюры строго по 16-символьному hex-идентификатору, а `GET /wrapped/card.svg` встраивает обложку главной игры как `data:` URI.
- **Опциональная интеграция с RetroAchievements Web API v1.** Параметр `integrations.retroachievements.enabled: true` периодически опрашивает `API_GetUserCompletionProgress.php` и `API_GetUserRecentlyPlayedGames.php`, без потерь объединяет прогресс и обложки в таблице SQLite `ra_games` и сопоставляет игры консоли через `internal/gamematch` с учетом тегов регионов No-Intro и порядка артиклей. Совпавшие игры получают сводку достижений в `/api/v1/status`, `/api/v1/games`, `/api/v1/wrapped` и на карточке `/wrapped/card.svg`.
- **Палитры NeoRetro Daylight и Midnight для Web UI и карточек Wrapped.** Встроенная панель на `/` и генератор на `/wrapped` получили переключатель тем `System`, `Daylight` и `Midnight`, миниатюры обложек и бейджи достижений. Маршрут `GET /wrapped/card.svg` принимает параметр `?theme=midnight`, `?theme=daylight` или `?theme=default`.
- **Демо-обложки и тестовые достижения.** Команда `muos-observer demo` теперь генерирует процедурные обложки картриджей и заполняет примеры достижений в памяти без API-ключей.

## [1.1.1], 2026-12-06

### Исправлено
- **Поиск конфигурации после Archive Manager.** Скрипт `scripts/muos-push.sh`, который `muos-observer pack-muxzip` встраивает в архивы `.muxzip`, теперь ищет `muos-observer.env` относительно своего каталога через `dirname "$0"`, а затем проверяет `/run/muos/storage/init/` и `/mnt/mmc/MUOS/init/`. Мы проверили исправление на консоли с muOS Andromeda `2606.0_ANDROMEDA` и двумя картами SD, где Archive Manager распаковывает `init/` в `/run/muos/storage/init/` на SD2.

## [1.1.0], 2026-12-06

### Добавлено
- **Встроенный Web UI и карточки Gaming Wrapped.** Маршрут `GET /` показывает текущее состояние консоли и топ игр. Страница `GET /wrapped` фильтрует статистику по устройству и периоду из значений `all`, `year`, `month` и `30d` с экспортом в PNG в браузере, а `GET /wrapped/card.svg` рендерит векторную карточку 1080x1350 напрямую из Go.
- **Фильтры по периодам и история разряда во сне S3.** SQLite теперь сохраняет проверенные события `sleep_drain_events`, а `GET /api/v1/wrapped` принимает параметры запроса `period`, `year` и `month`. Запросы за ограниченный период читают датированные строки сессий и устанавливают флаг `session_history_only: true`.
- **Эндпоинт Prometheus и отдельный пресет Grafana.** Параметр `sinks.http.metrics.enabled: true` открывает низкокардинальные метрики железа, батареи, накопителей и игрового времени по адресу `GET /metrics`. Во время сна консоли `muos-observer` опускает изменчивые метрики. Релиз добавляет `dashboards/grafana-prometheus-only.json` и `presets/grafana-prometheus-docker/`.
- **Демо в оперативной памяти.** Команда `muos-observer demo` запускается за секунды на сдвинутых по времени фикстурах из `testdata/andromeda/`, чтобы вы могли проверить `/`, `/wrapped` и `/metrics` без консоли.
- **Установщик одним файлом.** Команда `muos-observer pack-muxzip` собирает персональный архив `.muxzip` со скриптом `init/muos-observer-push.sh` и файлом `init/muos-observer.env` с правами `0600` для установки через Archive Manager без SSH.
- **Обезличенный дамп фикстур.** Команда `muos-observer probe -dump-sanitized <dir>` сохраняет очищенные файлы `/state/*.json` и оставляет неизвестные поля и старые префиксы ключей для отладки новых сборок muOS.
- **Публикация образов и автоматические релизы.** CI публикует мультиархитектурные образы `ghcr.io/websanya/muos-observer` для `linux/amd64` и `linux/arm64`, а по тегам `v*` создает GitHub Releases со статическими бинарниками и `SHA256SUMS.txt`.

### Исправлено
- Устройства, работающие только в режиме push, теперь используют `push.session_grace` и `push.freshness_limit` вместо значений по умолчанию из `web_dashboard.*`.
- `config.Validate()` возвращает явную ошибку при включении запланированных, но еще не реализованных выходов `zabbix_trapper`, `mqtt` или `syncthing_dir`.
- `muos-observer probe` проверяет нулевые указатели перед разыменованием, а Bearer-аутентификация для push устраняет различия по времени ответа для разных `device_id`.

## [1.0.0], 2026-12-04

Этот первый проверенный в работе релиз тестировался на Anbernic RG40XX H с muOS Andromeda `2606.0_ANDROMEDA`, Zabbix 8.0, Grafana Loki 3.x с Alloy и Grafana 13.3.

### Основное
- Опрос по локальной сети через `web_dashboard` и HTTPS-пуш из любой сети через `POST /api/v1/ingest/{device_id}` используют скрипт BusyBox `scripts/muos-push.sh` размером 5 КБ, сравнение токенов через SHA-256 за постоянное время, защиту от gzip-бомб, привязку `site_by_gateway` и сторожевой таймер офлайна.
- Встроенный SQLite на чистом Go, собранный с `CGO_ENABLED=0`, выполняет идемпотентный импорт сессий `tracker.json`, нормализует устаревшие названия систем вроде `FC` в `Nintendo NES - Famicom` и применяет пользовательские `system_aliases`.
- Выходы формируют атомарный `file_snapshot` для `muos.json` и опционального `wrapped_path`, совместимый с `logrotate` журнал `jsonl_events`, прямой сжатый поток `loki_http`, активный шаблон для Zabbix 7 и 8, а также дашборд Grafana с контрактными тестами.
