# Архитектура и устройство `muos-observer`

[English](ARCHITECTURE.md) | **Русский**

Демон `muos-observer`, собранный в один статический бинарный файл Go с флагом `CGO_ENABLED=0`, подключает портативные консоли на muOS Andromeda `2606.0+` ко встроенному Web UI, Prometheus, Grafana, Zabbix и Loki без установки агента телеметрии на саму консоль.

## 1. Принципы проектирования

1. Опрос без установки или отправка через shell-скрипт:
   - По локальной сети или VPN демон опрашивает встроенные эндпоинты Web Dashboard в muOS Andromeda (`/state/status.json`, `/state/detail.json` и `/state/tracker.json`). На самой консоли ничего не запускается.
   - Для HTTPS-пуша из любой сети скрипт BusyBox размером 5 КБ (`scripts/muos-push.sh`) запускается из каталога `init`, держит буферы `/state/*.json` в tmpfs по пути `/tmp` без записей на microSD и отправляет сжатые gzip `POST`-запросы размером около 1 КБ за тик на порт 443. В конфигурациях с двумя картами SD на muOS Andromeda `2606.0_ANDROMEDA` Archive Manager распаковывает `init/` в `/run/muos/storage/init/` на SD2, а скрипт сначала ищет `muos-observer.env` в каталоге скрипта и только затем проверяет `/run/muos/storage/init/` и `/mnt/mmc/MUOS/init/`.
2. Один статический бинарник объединяет встроенный SQLite на чистом Go, подключаемые выходы (отключены, пока не включены в YAML) и готовые пресеты для systemd и Docker в каталоге `presets/`.
3. Офлайн считается штатным состоянием для устройств на батарее. Консоли проводят во сне или вне сети от 85% до 95% времени при перемещении между сетями, поэтому офлайн не поднимает тревогу о падении хоста.
4. Контроль свежести и низкая кардинальность метрик:
   - Каждый снимок разделяет серверное время `at`, время часов консоли `source_at` и время последнего подтвержденного контакта `last_seen_at`, а также задает явные флаги `valid` и значения JSON `null` для неизвестных величин.
   - Системы временных рядов получают только метки низкой кардинальности (`device`, `model`, `site`, `mount`, `system`, `core` и `error_class`). Значение `active_game` передается только как скалярное текстовое поле в снимке или внутри структурированного события и никогда не попадает в лейблы Prometheus, лейблы потоков Loki или сущности Zabbix LLD. Детальные списки игр, сессии и история разряда во сне хранятся в SQLite и событиях JSONL или Loki.

## 2. Общая архитектура

```text
+------------------------------+     +----------------------------------------+     +------------------------------+
|          ИСТОЧНИКИ           |     |               ЯДРО ДЕМОНА              |     |      ПОДКЛЮЧАЕМЫЕ ВЫХОДЫ     |
+------------------------------+     +----------------------------------------+     +------------------------------+
| web_dashboard (HTTP pull)    |     | * Опрос по нескольким локациям         |     | * file_snapshot (muos.json   |
|   /state/status.json         |---->| * Сверка железа по serial и MAC        |---->|   и опциональный wrapped)    |
|   /state/detail.json         |     | * Защита от сбитых часов и свежести    |     | * jsonl_events (Alloy/Vector)|
|   /state/tracker.json        |     | * Конечный автомат + таймер grace      |     | * http (/, /wrapped, /metrics|
|                              |     | * Анализ разряда батареи во сне и игре |     |   /wrapped/card.svg,         |
| push (HTTPS ingest)          |---->| * Идемпотентный импорт tracker.json    |     |   /api/v1/*, POST ingest)    |
|   POST /api/v1/ingest/{id}   |     | * Встроенный SQLite (Wrapped и разряд) |     | * loki_http (прямой пуш)     |
+------------------------------+     +----------------------------------------+     +------------------------------+
```

## 3. Способы доставки и идентификация устройства

### 3.1 Проверка устройства и защита от подмены

- Каждый входящий пакет проходит структурную валидацию JSON muOS с лимитом чтения через `io.LimitReader` и проверкой обязательных полей, после чего сверяется с параметрами `identity` (`serial`, `mac`, `hostname` и `device`) из `/state/detail.json`.
- Поскольку `status.json` не содержит уникальных аппаратных идентификаторов, подтверждение через `detail.json` обязательно при старте и смене локации в режиме опроса, а также перед приемом первого пуша после перезапуска демона. При отсутствии подтверждения сервер пуша возвращает HTTP `422` с ошибкой `detail_required_for_identity`, и `muos-push.sh` прикладывает `detail.json` на следующем тике.
- При `identity_mismatch` движок отклоняет ответ от хоста с неверным `identity` без перезаписи состояния устройства и отправляет событие `endpoint_identity_mismatch` или `push_identity_mismatch` не чаще раза в 5 минут.

### 3.2 Опрос по нескольким локациям через `web_dashboard`

- Каждая консоль опрашивается в собственной горутине с адаптивными интервалами. Значения по умолчанию: `20s` для `online_interval`, `60s` для `offline_interval` и `detail_interval`, `5m` для `tracker_interval`.
- Опросчик сначала проверяет `last_site`. При неудаче модуль параллельно опрашивает все остальные настроенные адреса в том же цикле и выбирает первый рабочий адрес по порядку в списке конфигурации.
- Параметр `DisableKeepAlives: true` закрывает TCP-соединение после каждого опроса, чтобы переходы в сон S3 и пробуждение не оставляли полуоткрытых сокетов.

### 3.3 HTTPS-пуш из любой сети через `push` и `sinks.http.ingest`

- Для каждого push-устройства задается Bearer-токен длиной не менее 32 символов из `token_file`, `token_env` или `token`. Обработчик проверяет токен сравнением хеша SHA-256 за постоянное время с привязкой к `{device_id}` и вычисляет хеш даже при неизвестном идентификаторе, чтобы исключить утечку списка устройств по времени ответа. Дополнительную защиту обеспечивают лимит ошибок авторизации по IP и лимит запросов по алгоритму token bucket на устройство.
- Два лимита по размеру защищают приемник от слишком крупных сжатых пакетов: `http.MaxBytesReader` ограничивает размер сжатого HTTP-запроса по `max_compressed_bytes` (по умолчанию `1 MiB`), а `io.LimitReader` ограничивает распакованный поток после gzip по `max_uncompressed_bytes` (по умолчанию `4 MiB`).
- Таблица `site_by_gateway` сопоставляет `detail.network.gateway` с читаемой меткой локации и сохраняет эту метку для последующих легких пушей без `detail.json`, пока `status.address` совпадает с последним `detail.network.ip`.
- Устройства в режиме только push используют собственные параметры `push.freshness_limit` и `push.session_grace` вместо значений `web_dashboard`. Если за интервал `freshness_limit` не приходят новые пакеты, сторожевой таймер выставляет `online: 0` с ошибкой `offline_timeout`, но продолжает обновлять общую метку `at`, чтобы проверка доступности демона возвращала `ok: 1`.

## 4. Контракт свежести и семантика данных

1. В каждый снимок попадают три независимые метки времени Unix в UTC: время опроса или публикации на сервере `at`, время часов самой консоли `source_at` и момент последнего подтвержденного контакта `last_seen_at`.
2. Консоли без батарейки RTC часто загружаются со сбитой датой из прошлого до синхронизации по NTP. Когда `source_at` отличается от `at` больше чем на `max_clock_skew` (по умолчанию `60s`), флаг `source_clock_valid` сбрасывается в `0`, а проверка зависания источника следит за ростом `uptime_s` и не выдает ложных ошибок `stale_source`.
3. Текущие метрики оборудования в офлайне сериализуются как JSON `null` с `valid: 0` и не попадают в Prometheus `/metrics`. Устаревшие замеры никогда не публикуются повторно как свежие.
4. Ошибки сбора строго делятся на семь классов: `offline_timeout`, `connection_refused`, `http_status`, `decode_error`, `body_too_large`, `identity_mismatch` и `stale_source`.
5. Для безопасного хранения в Loki внешнее поле события `ts` всегда берет время отправки сервером в UTC, а исторические поля `started_at` и `ended_at` остаются внутри тела JSON и в базе SQLite.

## 5. Конечный автомат, аналитика батареи и сессии

### 5.1 Гистерезис присутствия и перезапуски демона

- Кратковременные обрывы Wi-Fi сразу сбрасывают флаг `valid` текущего снимка в `0` без подмены значений, но открытая игровая сессия держится в таблице SQLite `active_sessions` в течение `session_grace` (по умолчанию `150s`), прежде чем закрыться.
- По сигналам `SIGINT` и `SIGTERM` демон сбрасывает буфер WAL SQLite и файлы JSONL без разрыва активной сессии. При следующем запуске незакрытые сессии продолжаются, если `uptime_s` растет монотонно.

### 5.2 Аналитика разряда батареи

- Счетчик `power.off_delta` считывает системное падение заряда между выключением и включением напрямую из `detail.json` и порождает событие `power_off_drain_measured`.
- Для расчета разряда во сне S3 при переходе из офлайна в онлайн движок вычисляет `sleep_drain_pct` и `sleep_drain_pct_per_h` только при `charging == 0`, если процент заряда не вырос, значение `uptime_s` не сбросилось, прирост времени в `tracker.json` уложился в `delta_tolerance`, а сон длился от 30 минут до 72 часов. Подтвержденные записи сохраняются в таблице SQLite `sleep_drain_events`.
- Для расчета разряда в активной игре движок вычисляет `play_drain_pct_per_h` по завершенным игровым сессиям на батарее длительностью от 5 минут.

### 5.3 Идемпотентный импорт трекера и нормализация систем

- Записи из `tracker.json` обновляют суммарную статистику игр в таблице SQLite `games` и идемпотентно вставляют отдельные `sessions[]` по естественному первичному ключу (`device_id`, `game_key`, `start_at`).
- Включенный по умолчанию параметр `analytics.normalize_legacy_systems` преобразует префиксы каталогов до выхода Andromeda (например, `FC`, `GBA`, `SFC` и `MD`) в канонические названия систем Andromeda, чтобы статистика не дробилась после обновления прошивки. Пользовательские правила без учета регистра в `analytics.system_aliases` имеют наивысший приоритет.
- Запросы Gaming Wrapped за период с параметрами `period=year`, `period=month` или `period=30d` агрегируют датированные строки из таблиц SQLite `sessions` и `sleep_drain_events`, выставляют флаг `session_history_only: true` и исключают устаревшие общие счетчики без временных меток отдельных сессий.

## 6. Выходы данных и эксплуатационные контракты

Все выходы реализуют интерфейс `engine.Sink` с методами `Name`, `PublishSnapshot`, `PublishEvents` и `Close` и остаются отключенными, если не включены в YAML. Вызов `config.Validate` возвращает явную ошибку при попытке включить запланированные, но еще не реализованные модули `devices[].syncthing_dir`, `sinks.zabbix_trapper` и `sinks.mqtt`.

- `file_snapshot` записывает `muos.json` (`schema_version: 1`, `lld_devices` и `devices`) атомарно через временный файл в целевом каталоге, вызывая `Chmod` и `Sync` перед `Rename`, чтобы избежать ошибок переноса между разными ФС при `PrivateTmp=true` в systemd. Если задан `wrapped_path`, этот выход атомарно сохраняет сводку `WrappedSummary` в формате JSON рядом с `muos.json` для изолированных прокси Grafana Infinity.
- `jsonl_events` пишет события JSONL с правами `0640`, совместимые с правилами `create` и `delaycompress` в `logrotate`, и переоткрывает файл по сигналу `SIGHUP` или автоматически при ротации по проверке `os.SameFile`.
- `http` запускает один сервер `net/http` (по умолчанию на `127.0.0.1:9477`) с явными таймаутами, заголовками `X-Content-Type-Options`, `X-Frame-Options`, `Cache-Control: no-store` и эндпоинтом `/healthz`. При `api.enabled: true` сервер отдает встроенный Web UI на `/` и `/wrapped`, SVG-карточку 1080x1350 на `/wrapped/card.svg` (темы `default`, `daylight` и `midnight`), JSON API (`/api/v1/status`, `/api/v1/games`, `/api/v1/sessions`, `/api/v1/wrapped`) и кешированные миниатюры на `/api/v1/artwork/{id}`. При `metrics.enabled: true` отдаются метрики Prometheus на `/metrics`, а при `ingest.enabled: true` принимаются авторизованные пуши на `POST /api/v1/ingest/{device_id}`.
- Пакет `internal/artwork` открывает локальный каталог обложек `artwork.local_dir` через `os.OpenRoot`, уменьшает и кеширует миниатюры на сервере с лимитами 4 МиБ и 16 Мп и отдает миниатюры строго по 16-символьному hex-идентификатору. Пакет `internal/integrations/retroachievements` синхронизирует прогресс достижений и обложки в таблицу SQLite `ra_games`, сопоставляя игры консоли через `internal/gamematch`.
- `loki_http` напрямую отправляет сжатый gzip JSON на `/loki/api/v1/push` средствами стандартной библиотеки Go и поддерживает заголовок `X-Scope-OrgID` вместе со structured metadata для Loki 3.x.

## 7. Зависимости и структура репозитория

- База данных SQLite работает на библиотеке `github.com/ncruces/go-sqlite3`, скомпилированной в чистый Go через AOT `wasm2go` с `CGO_ENABLED=0`, режимом WAL и ограничением `SetMaxOpenConns(1)`.
- Конфигурация YAML разбирается через `go.yaml.in/yaml/v3`.
- Остальные компоненты написаны на стандартной библиотеке Go, включая `net/http`, `log/slog`, `compress/gzip`, `crypto/sha256`, `crypto/subtle`, `archive/zip`, `html/template`, `embed` и `flag`.

```text
muos-observer/
├── cmd/muos-observer/          # CLI: run, demo, pack-muxzip, validate, probe, version
├── configs/
│   └── muos-observer.example.yaml
├── dashboards/                 # Шаблон Zabbix 7/8, дашборды Grafana и контрактные тесты
├── docs/                       # Документация по архитектуре и HTTPS-пушу на EN и RU
├── internal/
│   ├── artwork/                # Чтение локальных обложек, загрузка и кеш миниатюр
│   ├── config/                 # Строгий загрузчик YAML с KnownFields, дефолты, валидация
│   ├── engine/                 # Циклы опроса, watchdog пуша, автомат состояний, аналитика
│   ├── gamematch/              # Нормализация названий и сопоставление игр с RA
│   ├── integrations/
│   │   └── retroachievements/  # Опциональный клиент и синхронизатор RetroAchievements
│   ├── model/                  # Snapshot, Event, GameRecord, SessionRecord, WrappedSummary
│   ├── muos/                   # Парсеры Andromeda, проверка identity, санитайзер, системы
│   ├── muxzip/                 # Сборщик персональных архивов .muxzip с правами 0600
│   ├── sink/
│   │   ├── filesnapshot/       # Атомарный снимок muos.json и опциональный wrapped.json
│   │   ├── httpserver/         # Web UI, SVG Wrapped, /metrics, /api/v1/*, POST ingest
│   │   ├── jsonl/              # Безопасный для logrotate журнал JSONL
│   │   └── lokihttp/           # Прямая отправка JSON и gzip в Loki
│   ├── source/webdashboard/    # HTTP-клиент опроса по нескольким локациям
│   └── store/                  # Встроенный SQLite, история разряда, RA и выборки Wrapped
├── presets/
│   ├── grafana-prometheus-docker/
│   ├── zabbix-alloy-systemd/
│   └── zabbix-loki-docker/
├── scripts/                    # BusyBox-скрипт HTTPS-пуша и шаблон env
├── site/                       # Статический сайт GitHub Pages
└── testdata/andromeda/         # Обезличенные фикстуры /state/*.json с реальной консоли
```

## 8. Проверенная схема muOS Andromeda для `2606.0_ANDROMEDA`

Эти поля подтверждены на работающих эндпоинтах `/state/*.json` консоли Anbernic RG40XX H и сохранены как обезличенные фикстуры в `testdata/andromeda/`.

1. Демон опрашивает `/state/status.json`, `/state/detail.json` и `/state/tracker.json`. Устаревший файл `/state/activity.json` не читается: записи там индексируются по отображаемому имени, что дает коллизии при одинаковых названиях игр на разных платформах.
2. Для идентификации оборудования из `detail.json` считываются `system.serial`, `network.mac`, `network.hostname` и `system.device`.
3. Подтвержденные единицы измерения и особенности `detail.json`:
   - Поле `runtime.temperature` хранит миллиградусы Цельсия, поэтому `49958` равно `49.958 °C`.
   - Поле `runtime.load` содержит массив числовых строк вроде `["2.57", "2.53", "1.88"]` и декодируется через `FlexFloat`.
   - Поля `runtime.memory` и `runtime.swap` передают кибибайты, которые парсер умножает на `1024` для получения байтов.
   - Поле `processor.speed` отдает значение в килогерцах, а `processor.gpu_speed` использует герцы.
   - Поле `battery.voltage` хранит милливольты, а `battery.design` задается в миллиампер-часах.
   - Раздел `power` содержит системные счетчики `last_charged`, `time_on_battery`, `unplug`, `shutdown`, `boot`, `off_duration` и `off_delta`.
   - Раздел `network` отдает телеметрию Wi-Fi, включая `signal` в дБм, `frequency` в МГц, `ip`, `gateway`, `dns` и `ssid`, причем `ssid` скрывается по умолчанию, если не включен `expose_ssid: true`.
   - Раздел `integrity` содержит 11 булевых флагов целостности прошивки: `signature`, `provenance`, `kernel`, `dtb`, `ramdisk`, `bootloader`, `boot_resources`, `scripts`, `frontend`, `device` и `modules`.
4. История сессий в `/state/tracker.json`:
   - Каждая игра содержит канонический ключ `key`, например `"fc/battletoads (usa).nes"`, и массив `sessions[]` с полями `start`, `length`, `core`, `runtime`, `mode`, `battery`, `temperature`, `governor`, `suspends`, `ended` и `exit`.
   - Устаревшие записи до Andromeda имеют пустой список `sessions: []` и пустое поле `system: ""`, сохраняют точные значения `total_time` и `launches`, а систему определяют по префиксу ключа `key`.
5. Текущая запущенная игра в `status_playing.json`:
   - Поле `running.content` хранит объект `{"name", "system", "core"}` во время игры и `null` в меню.
   - Счетчик `activity.launches` растет при запуске, а `activity.total_time` и массив `sessions[]` в `tracker.json` финализируются при выходе из игры.
