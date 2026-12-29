# История изменений

[English](CHANGELOG.md) | **Русский**

Этот файл содержит историю всех заметных изменений в `muos-observer`.

## [1.5.1], 2026-12-29

### Wrapped

- На странице `/wrapped` под кнопками скачивания появилась ссылка для поддержки @websanya на [Boosty](https://boosty.to/websanya). В PNG и SVG попадает только сама карточка.

## [1.5.0], 2026-12-29

### Supernova 2612

- Для Supernova собирайте архив командой `muos-observer pack-muxzip -target supernova`. Клиент установится в `hook/startup/`. Для Andromeda 2606 по умолчанию остается каталог `init/`. Перед переустановкой сохраните копию `muos-observer.env`. После установки [перенесите свои настройки](https://github.com/websanya/muos-observer/blob/v1.5.0/docs/HTTPS-PUSH.ru.md).
- На Supernova клиент запрашивает свежие данные Web Dashboard и пропускает отправку, если панель не обновилась. На Supernova включите Web Dashboard и User Hook Scripts.

### Battery Lab

- Supernova учитывает сон в счетчике времени работы. Теперь Battery Lab берет длительность и показания батареи из подходящей записи ядра о сне S3. Время до засыпания и после пробуждения не попадает в расчет.
- Сервер находит событие сна, даже если статус устарел или ответ панели пришел раньше данных клиента. Зарядка, перезагрузка и игра без сети по-прежнему исключают замер. Обновление сохраняет прежнюю историю без пересчета.

## [1.4.0], 2026-12-26

### Добавлено
- Разбор трассировки пробуждений в `internal/muos/waketrace.go`: чтение `/opt/muos/log/wake.trace` (строки `Suspend metrics:` и `Woke from sleep:`), классификация каждого пробуждения как `kernel_s3`, `userspace` или `unknown` по значениям residency, отклонение `NaN`/`Inf` и отрицательных `elapsed` или residency, сохранение хвоста в пределах `MaxWakeTraceBytes` (64 КиБ) и `MaxWakeTraceLines` (200), а также обработка строк `residency=2.1 unavailable` и `(irq ...)` без исходного текста (#8).
- Таблица SQLite `wake_trace_events` хранит дедуплицированные записи пробуждений с условным backfill-выражением `WHERE`, точными суммами `COUNT(*) GROUP BY sleep_mode` по всем сохраненным строкам и медианой `MedianWakeCurrentMA` только для `userspace` по записям с `elapsed_s >= 60` и `average_current_ma > 0` (#8).
- События `wake_trace_recorded` содержат `logged_at`, `logged_at_text` и разыменованные float-значения, а `/metrics` отдает две низкокардинальные метрики Prometheus `muos_wake_last_kernel_residency_seconds` и `muos_wake_last_average_current_ma` только с лейблом `device` (#8).
- Battery Lab во встроенном Web UI получил счетчики `Kernel S3 wakes`, `Userspace wakes` и таблицу `Wake trace (kernel residency)`, собранную только через `el()`/`textContent`: дословный `logged_at_text` и приоритет `fired_irqs` над заглушками H700 (`unknown unnamed`, `no counted source`) (#8).
- `muos-observer demo` подставляет `testdata/andromeda/wake.trace` через `IngestPushWithWakeTrace` (#8).

### Изменено
- `POST /api/v1/ingest/{device_id}` принимает необязательное поле `wake_trace` через обратно совместимый `WakeTracePushIngester` и мягкую валидацию `parseWakeTrace` (`[]string` или `string`), поэтому отсутствующее или некорректное поле `wake_trace` никогда не блокирует прием телеметрии с HTTP 202 (#8).
- `scripts/muos-push.sh` обновлен до `v1.4.0`: необязательный `WAKE_TRACE_PATH` (по умолчанию `/opt/muos/log/wake.trace`), JSON-экранирование через `tail -n 60 | LC_ALL=C awk`, лимит 32 КиБ и проверка завершающей `]`, временные файлы только в `/tmp`, продвижение хеша при ответах `400` и `413`, чтобы испорченный фрагмент трассировки не блокировал отправку статуса, и сброс хеша при `422` (#8).
- Теги версии в `Dockerfile`, `Makefile`, `cmd/muos-observer/main.go`, `README*.md` и пресетах Docker Compose обновлены с `1.3.2` до `1.4.0` (#8).

## [1.3.2], 2026-12-17

### Исправлено
- В distroless `Dockerfile` заранее создан каталог `/var/lib/muos-observer` (`0750`, владелец `65532:65532`), чтобы Docker инициализировал пустые именованные тома (`muos_state:/var/lib/muos-observer`) с правами не-root пользователя, а не падал с `permission denied` при создании `state.db`. При обновлении уже существующего тома от `root` достаточно один раз выполнить `docker run --rm -v muos_state:/v busybox chown -R 65532:65532 /v`.
- Добавлен файл провижининга дашбордов Grafana (`presets/grafana-prometheus-docker/grafana-dashboards.yaml`), а монтирование `muos.json` перенесено в `/etc/grafana/provisioning/dashboards/files/muos.json`, чтобы дашборд `muOS Observer (Prometheus + Wrapped)` появлялся сразу после первого `docker compose up`.

### Изменено
- В `presets/grafana-prometheus-docker/docker-compose.yml` и `presets/zabbix-loki-docker/docker-compose.yml` тег образа обновлен до `ghcr.io/websanya/muos-observer:1.3.2`, монтирование переведено на каталог `./config:/etc/muos-observer:ro` (кладите `config.yaml` в `./config/`), добавлен `tmpfs: [/tmp]` для режима `read_only: true`.
- В `.github/workflows/ci.yml` добавлена регрессионная проверка свежего named volume под дефолтным `USER 65532:65532` (проверка владельца и непустой `state.db`), а теги Docker в `README.md` и `README.ru.md` обновлены до `1.3.2`.

## [1.3.1], 2026-12-14

### Добавлено
- Необязательное поле `client_version` в push-скрипте `scripts/muos-push.sh`, обработчике `POST /api/v1/ingest/{device_id}` и снапшоте устройства `/api/v1/status`. Мягкая валидация через `json.RawMessage`, нормализация префикса `v` и безусловное обновление на каждом принятом пуше гарантируют, что отсутствующая или некорректная версия никогда не отбросит телеметрию.

## [1.3.0], 2026-12-14

### Добавлено
- Диагностика разряда во сне и Battery Lab: классификация пауз на `confirmed_sleep`, `probable_sleep`, `offline_unknown`, `reboot`, `charging_interrupted` и `insufficient_data` с оценкой погрешности квантования, детерминированные replay-тесты и раздел Battery Lab в `/api/v1/status`, `/api/v1/battery-lab` и встроенном Web UI.
- Нативный приемник MQTT 3.1.1 без внешних зависимостей с автообнаружением Home Assistant (`sinks.mqtt`), двухуровневым LWT, `expire_after` и минимальным шаблоном `configs/quickstart.yaml`.
- Новые подкоманды CLI `init`, `doctor` и `healthcheck` (используется в `HEALTHCHECK` образа distroless), а также отдельный адрес `sinks.http.ingest.listen` для разделения локального веб-интерфейса и внешнего приема HTTPS-пушей.
- Типизированный контракт диапазона температур (`TempReading`) в `internal/muos` и строгая очистка по белому списку в `muos-observer probe -dump-sanitized`.

### Изменено
- Усилен релизный пайплайн (`.github/workflows/ci.yml`): Zero-TOCTOU мультиарх-публикация, прогон на Go 1.26 и 1.27 (`-race` и `CGO_ENABLED=0`), end-to-end smoke-тест Docker с сохранением SQLite, проверка Trivy по digest отдельно для `linux/amd64` и `linux/arm64` до публикации индекса, архивы `.tar.gz` с SLSA-аттестацией и SBOM, а также защита тега `:latest` от отката по SemVer.
- Обновлена документация запуска в Docker (`README.md`, `README.ru.md`, `site/`) на монтирование каталогов, добавлены предупреждения по хранению токена в `.muxzip`.

## [1.2.2], 2026-12-09

### Исправлено
- В дашбордах `dashboards/grafana-prometheus-only.json` и `dashboards/grafana-muos-observer.json` для всех запросов Grafana Infinity добавлены явные поля `parser: "backend"` и `url_options` (`GET`), исправляющие ошибки Infinity v4 в Grafana 12+; единица измерения панели `Sleep Drain` приведена к `suffix:%/h`, а образ в `presets/grafana-prometheus-docker/docker-compose.yml` обновлен до `grafana/grafana-oss:12.4.3`.

### Изменено
- Убрано техническое обозначение `S3` из подписи `SLEEP DRAIN` в шаблоне SVG-карточки (`GET /wrapped/card.svg`), встроенном Web UI (`/`, `/wrapped`) и текстах `HELP` на `/metrics` (имена самих метрик не менялись).
- Обновлены скриншоты в `docs/assets/` и лендинг в `site/`: добавлены двухшаговый быстрый старт, пререндер EN/RU страниц, локальные шрифты, `llms.txt` и понятные формулировки без жаргона.

## [1.2.1], 2026-12-07

### Изменено
- Выровнены формулировки и типографика в документации EN/RU, на лендинге (`site/`), в справке CLI, встроенном Web UI, комментариях примера конфигурации, описании юнита systemd и заголовке дашборда Grafana (Zabbix и Loki): единые обозначения единиц (`°C`, `%/ч`), единый регистр элементов интерфейса, без длинных тире.
- В шаблонах issue на GitHub обновлена версия `v1.2.1`, а уже добавленная интеграция RetroAchievements убрана из примеров запросов новых функций.

## [1.2.0], 2026-12-06

### Добавлено
- Пакет `internal/artwork` читает обложки из опциональной локальной папки `artwork.local_dir` в формате каталога muOS через `os.OpenRoot`, а также кеширует скачанные бокс-арты и иконки RetroAchievements в `artwork.cache_dir` с лимитом 4 МиБ, защитой от декомпрессионных бомб до 4096x4096 и 16 Мп и уменьшением до миниатюр 240 px на чистом Go. Маршрут `GET /api/v1/artwork/{id}` отдает миниатюры строго по 16-символьному hex-идентификатору в нижнем регистре, а `GET /wrapped/card.svg` встраивает обложку игры с первого места как `data:` URI.
- Опциональная интеграция с RetroAchievements Web API v1: при `integrations.retroachievements.enabled: true` сервис по расписанию опрашивает `API_GetUserCompletionProgress.php` и `API_GetUserRecentlyPlayedGames.php`, без потерь объединяет прогресс и обложки в таблице SQLite `ra_games` и сопоставляет игры консоли через `internal/gamematch` с учетом тегов регионов No-Intro и порядка артиклей. Для найденных игр сводки достижений выводятся в `/api/v1/status`, `/api/v1/games`, `/api/v1/wrapped` и на карточке `/wrapped/card.svg`.
- Встроенная панель на `/` и генератор на `/wrapped` получили переключатель тем `System`, `Daylight` и `Midnight` (NeoRetro Daylight и Midnight), миниатюры картриджей и бейджи достижений. Маршрут `GET /wrapped/card.svg` принимает параметр `?theme=midnight`, `?theme=daylight` или `?theme=default`.
- `muos-observer demo` теперь генерирует процедурные обложки картриджей и подставляет тестовые данные RetroAchievements в памяти без API-ключей.

## [1.1.1], 2026-12-06

### Исправлено
- Скрипт `scripts/muos-push.sh`, который `muos-observer pack-muxzip` встраивает в архивы `.muxzip`, теперь ищет `muos-observer.env` относительно своего каталога через `dirname "$0"`, а затем проверяет `/run/muos/storage/init/` и `/mnt/mmc/MUOS/init/`. Мы проверили исправление на консоли с muOS Andromeda `2606.0_ANDROMEDA` и двумя картами SD, где Archive Manager распаковывает `init/` в `/run/muos/storage/init/` на SD2.

## [1.1.0], 2026-12-06

### Добавлено
- Встроенный Web UI и карточки Gaming Wrapped: `GET /` показывает текущее состояние консоли и топ игр, `GET /wrapped` фильтрует статистику по устройству и периоду (`all`, `year`, `month`, `30d`) с экспортом в PNG в браузере, а `GET /wrapped/card.svg` рендерит векторную карточку 1080x1350 напрямую из Go.
- SQLite теперь сохраняет проверенные события `sleep_drain_events`, а `GET /api/v1/wrapped` принимает параметры `period`, `year` и `month`. Запросы за выбранный период читают записи сессий с датами и выставляют флаг `session_history_only: true`.
- При `sinks.http.metrics.enabled: true` эндпоинт `GET /metrics` отдает низкокардинальные метрики железа, батареи, накопителей и игрового времени, опуская текущие метрики во время сна консоли. В релиз добавлены `dashboards/grafana-prometheus-only.json` и `presets/grafana-prometheus-docker/`.
- `muos-observer demo` запускается за секунды на сдвинутых по времени фикстурах из `testdata/andromeda/`, чтобы проверить `/`, `/wrapped` и `/metrics` без консоли.
- `muos-observer pack-muxzip` собирает персональный архив `.muxzip` со скриптом `init/muos-observer-push.sh` и файлом `init/muos-observer.env` с правами `0600` для установки через Archive Manager без SSH.
- `muos-observer probe -dump-sanitized <dir>` сохраняет обезличенные файлы `/state/*.json` с неизвестными полями и старыми префиксами ключей для отладки новых сборок muOS.
- CI публикует мультиархитектурные образы `ghcr.io/websanya/muos-observer` для `linux/amd64` и `linux/arm64`, а по тегам `v*` создает GitHub Releases со статическими бинарниками и `SHA256SUMS.txt`.

### Исправлено
- Устройства, работающие только в режиме push, теперь используют `push.session_grace` и `push.freshness_limit` вместо значений по умолчанию из `web_dashboard.*`.
- `config.Validate()` возвращает явную ошибку при включении запланированных, но еще не реализованных выходов `zabbix_trapper`, `mqtt` или `syncthing_dir`.
- `muos-observer probe` проверяет нулевые указатели перед разыменованием, а Bearer-аутентификация для push устраняет различия по времени ответа для разных `device_id`.

## [1.0.0], 2026-12-04

Первый релиз проверен в работе на Anbernic RG40XX H с muOS Andromeda `2606.0_ANDROMEDA`, Zabbix 8.0, Grafana Loki 3.x с Alloy и Grafana 13.3.

### Основное
- Опрос по локальной сети через `web_dashboard` и HTTPS-пуш из любой сети через `POST /api/v1/ingest/{device_id}` используют скрипт BusyBox `scripts/muos-push.sh` размером 5 КБ, сравнение токенов через SHA-256 за постоянное время, защиту от gzip-бомб, привязку `site_by_gateway` и сторожевой таймер офлайна.
- Встроенный SQLite на чистом Go, собранный с `CGO_ENABLED=0`, выполняет идемпотентный импорт сессий `tracker.json`, нормализует устаревшие названия систем вроде `FC` в `Nintendo NES - Famicom` и применяет пользовательские `system_aliases`.
- Выходы формируют атомарный `file_snapshot` для `muos.json` и опционального `wrapped_path`, совместимый с `logrotate` журнал `jsonl_events`, прямой сжатый поток `loki_http`, активный шаблон для Zabbix 7 и 8, а также дашборд Grafana с контрактными тестами.
