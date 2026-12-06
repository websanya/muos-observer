# Архитектура и устройство `muos-observer`

[English](ARCHITECTURE.md) | **Русский**

`muos-observer` это статический демон на Go (`CGO_ENABLED=0`), который подключает портативные игровые консоли на **muOS Andromeda (`2606.0+`)** ко встроенному Web UI, **Prometheus, Grafana, Zabbix и Loki** без тяжелого экспортера на самой консоли.

## 1. Принципы проектирования

1. **Опрос без установки или легкий POSIX-пуш.**
   - **Режим опроса (LAN / VPN).** Демон опрашивает встроенный JSON API Web Dashboard в muOS Andromeda (`/state/status.json`, `/state/detail.json`, `/state/tracker.json`). На самой консоли ничего не запускается.
   - **Режим HTTPS-пуша (любой интернет).** Скрипт BusyBox объемом 5 КБ (`scripts/muos-push.sh`) в папке `MUOS/init/` читает `/state/*.json` в оперативную память `/tmp` tmpfs (ноль записей на microSD) и отправляет сжатые gzip `POST`-пакеты размером около 1 КБ за тик на порт 443.
2. **Единое ядро, узкая настройка при установке.** Один статический бинарный файл со встроенным SQLite на чистом Go, подключаемыми выходами (отключены, пока явно не настроены) и готовыми пресетами для systemd и Docker (`presets/`).
3. **Расчет на мобильные устройства с батареей.** Портативные консоли проводят от 85 до 95% времени во сне или вне сети, переключаясь между точками доступа. Офлайн это штатное состояние, а не повод для ложной тревоги о падении хоста.
4. **Строгий контроль свежести и низкой кардинальности.**
   - Каждый снимок разделяет серверное время `at`, время консоли `source_at` и время последнего контакта `last_seen_at`, с явными флагами `valid` и значениями JSON `null` для неизвестных показателей.
   - В системы временных рядов попадают только измерения низкой кардинальности (`device`, `site`, `system`, `core`). Поле `active_game` передается только как скалярный текст или поле события, но никогда не становится лейблом потока Loki, лейблом Prometheus или сущностью Zabbix LLD. Детальные списки игр и сессий хранятся в SQLite и структурированных событиях JSONL и Loki.

---

## 2. Общая архитектура

```text
+------------------------------+     +----------------------------------------+     +------------------------------+
|          ИСТОЧНИКИ           |     |               ЯДРО ДЕМОНА              |     |      ПОДКЛЮЧАЕМЫЕ ВЫХОДЫ     |
+------------------------------+     +----------------------------------------+     +------------------------------+
| web_dashboard (HTTP pull)    |     | * Опрос по нескольким локациям         |     | * file_snapshot (muos.json   |
|   /state/status.json         |---->| * Проверка железа (serial / MAC)       |---->|   и опциональный wrapped)    |
|   /state/detail.json         |     | * Защита от сбитых часов и свежести    |     | * jsonl_events (Alloy/Vector)|
|   /state/tracker.json        |     | * Конечный автомат присутствия + grace |     | * http (/, /wrapped, /metrics|
|                              |     | * Анализ разряда батареи во сне и игре |     |   /api/v1/*, POST ingest)    |
| push (HTTPS ingest)          |---->| * Идемпотентный импорт tracker.json    |     | * loki_http (прямой пуш)     |
|   POST /api/v1/ingest/{id}   |     | * Встроенный SQLite (Gaming Wrapped)   |     |                              |
+------------------------------+     +----------------------------------------+     +------------------------------+
```

---

## 3. Способы доставки и идентификация устройства

### 3.1 Проверка аппаратного идентификатора (защита от подмены)
- Каждый входящий пакет проходит структурную валидацию JSON muOS (`io.LimitReader(body, max+1)` и обязательные поля) и сверку с полями `identity` (`serial`, `mac`, `hostname`, `device`) из `/state/detail.json`.
- Так как `status.json` не содержит уникальных аппаратных идентификаторов, подтверждение через `detail.json` обязательно при старте и смене локации (в режиме опроса), а также перед приемом первого пуша после перезапуска демона (в режиме push сервер отвечает `422 detail_required_for_identity`, и `muos-push.sh` прикладывает `detail.json` на следующем тике).
- При ошибке `identity_mismatch` чужой ответ отклоняется без порчи состояния, а в журнал пишется событие с ограничением частоты.

### 3.2 Опрос по нескольким точкам (`web_dashboard`)
- **Отдельный цикл на устройство.** Каждая консоль опрашивается в своей горутине с адаптивным интервалом (`online_interval` по умолчанию `20s`, `offline_interval` `60s`, `detail_interval` `60s`, `tracker_interval` `5m`).
- **Быстрый путь и параллельный перебор.** Сначала проверяется `last_site`. При промахе остальные настроенные адреса опрашиваются параллельно в рамках того же цикла, а выбор победителя детерминирован порядком списка в конфиге.
- **Без зависших keep-alive соединений.** Флаг `DisableKeepAlives: true` предотвращает зависание полуоткрытых TCP-сокетов после ухода консоли в сон S3.

### 3.3 HTTPS-пуш из любой сети (`push` и `sinks.http.ingest`)
- Персональный Bearer-токен на устройство (`token_file`, `token_env` или `token`, минимум 32 символа) проверяется сравнением хеша SHA-256 за постоянное время с привязкой к `{device_id}`. Дополнительно действуют лимиты ошибок авторизации по IP и token-bucket лимит по устройству.
- Двойные лимиты размера тела: `http.MaxBytesReader` на сжатое HTTP-тело (`max_compressed_bytes`, по умолчанию `1 MiB`) и `io.LimitReader` после распаковки gzip (`max_uncompressed_bytes`, по умолчанию `4 MiB`).
- **Липкое определение локации (`site_by_gateway`).** Сопоставляет `detail.network.gateway` с понятным именем сети и сохраняет метку на последующих легких пушах без `detail.json`, пока `status.address` совпадает с последним `detail.network.ip`.
- **Сторожевой таймер офлайна.** Переводит push-устройство в `online: 0` (`offline_timeout`), когда проходит `freshness_limit` без новых пакетов, но продолжает обновлять общий timestamp `at` снимка, чтобы мониторинг самого демона оставался зеленым.

---

## 4. Контракт свежести и семантика данных

1. **Три независимые метки времени (секунды Unix, UTC).** `at` (время опроса или публикации на сервере), `source_at` (часы самой консоли) и `last_seen_at` (время последнего подтвержденного контакта).
2. **Симметричная защита от сбитых часов (`max_clock_skew`, по умолчанию `60s`).** Платы без батарейки RTC часто загружаются с датой из прошлого до синхронизации NTP. Если `abs(source_at - at) > max_clock_skew`, флаг `source_clock_valid` становится `0`, а проверка зависания источника переключается на рост `uptime_s` вместо ложных ошибок `stale_source`.
3. **Явное неизвестное состояние (`null` и `valid: 0`).** Текущие показатели железа сериализуются как JSON `null` в офлайне и опускаются в Prometheus `/metrics`. Устаревшие замеры никогда не выдаются за свежие.
4. **Ограниченный список классов ошибок.** `offline_timeout`, `connection_refused`, `http_status`, `decode_error`, `body_too_large`, `identity_mismatch`, `stale_source`.
5. **Безопасность хранения в Loki.** Внешнее поле `ts` события всегда равно времени отправки с сервера (UTC), а исторические `started_at` и `ended_at` лежат внутри JSON-тела и в SQLite.

---

## 5. Конечный автомат, аналитика батареи и сессии

### 5.1 Гистерезис присутствия (`session_grace`) и перезапуски
- Короткие обрывы Wi-Fi сразу переключают `valid` живого снимка в `0` без подмены значений, но открытая игровая сессия удерживается в таблице SQLite `active_sessions` в течение `session_grace` (по умолчанию `150s`) до закрытия.
- Корректная остановка (`SIGINT` или `SIGTERM`) сбрасывает WAL SQLite и JSONL без разрыва активной сессии. При следующем старте неистекшие сессии с монотонным `uptime_s` продолжаются без дубликатов.

### 5.2 Аналитика разряда батареи
- **Системный `power.off_delta`.** Отслеживает падение заряда между выключением и включением напрямую из `detail.json` (`power_off_drain_measured`).
- **Разряд во сне S3 (`sleep_drain_pct` и `sleep_drain_pct_per_h`).** Считается на переходе из офлайна в онлайн только при разрядке (`charging == 0`), если заряд не вырос, `uptime_s` не сбросился (защита от перезагрузки), прирост времени в `tracker.json` уложился в `delta_tolerance` (защита от офлайн-игры), а длительность сна попала в окно от 30 минут до 72 часов.
- **Разряд в активной игре (`play_drain_pct_per_h`).** Рассчитывается по завершенным игровым сессиям на батарее длительностью не менее 5 минут.

### 5.3 Идемпотентный импорт трекера и нормализация систем
- Записи `tracker.json` обновляют суммарную статистику игр в таблице `games` и идемпотентно вставляют отдельные `sessions[]` по естественному ключу `(device_id, game_key, start_at)`.
- Опция `analytics.normalize_legacy_systems` (включена по умолчанию) преобразует префиксы папок до Andromeda (`FC`, `GBA`, `SFC`, `MD` и другие) в канонические названия систем Andromeda, чтобы статистика не дробилась после обновления прошивки. Пользовательский словарь `analytics.system_aliases` без учета регистра имеет наивысший приоритет.

---

## 6. Выходы (sinks) и эксплуатационные контракты

Все выходы реализуют интерфейс `engine.Sink` (`PublishSnapshot`, `PublishEvents`, `Close`) и остаются выключенными до явного указания в конфигурации.

- **`file_snapshot`.** Атомарно записывает `muos.json` (`schema_version: 1`, `lld_devices`, `devices`) через временный файл в целевом каталоге (безопасно при systemd `PrivateTmp=true`), вызывая `Chmod` до `Rename`. Опциональный `wrapped_path` атомарно выгружает `WrappedSummary` JSON рядом с `muos.json` для изолированных прокси Grafana Infinity.
- **`jsonl_events`.** Журнал JSONL с правами `0640`, совместимый с `logrotate` (`create` и `delaycompress`). Переоткрывает файл по `SIGHUP` и автоматически через проверку `os.SameFile`.
- **`http`.** Единый `net/http` сервер (по умолчанию `127.0.0.1:9477`) с явными таймаутами и заголовками безопасности. Обслуживает `/healthz`, встроенный Web UI (`/`, `/wrapped`, `/wrapped/card.svg`), Prometheus `/metrics`, read-only API `/api/v1/{status,games,sessions,wrapped}` и защищенный `POST /api/v1/ingest/{device_id}`.
- **`loki_http`.** Отправка JSON+gzip на `/loki/api/v1/push` средствами стандартной библиотеки с опциональным заголовком `X-Scope-OrgID` и structured metadata для Loki 3.x.

---

## 7. Зависимости и структура репозитория

- **SQLite:** `github.com/ncruces/go-sqlite3` (чистый Go, AOT `wasm2go`, `CGO_ENABLED=0`, режим WAL, `SetMaxOpenConns(1)`).
- **YAML:** `go.yaml.in/yaml/v3`.
- **Все остальное:** стандартная библиотека Go (`net/http`, `log/slog`, `compress/gzip`, `crypto/sha256`, `crypto/subtle`, `flag`).

```text
muos-observer/
├── cmd/muos-observer/          # CLI: run, demo, validate, probe, pack-muxzip, version
├── configs/
│   └── muos-observer.example.yaml
├── dashboards/                 # Шаблон Zabbix 7/8, дашборды Grafana и контрактные тесты
├── docs/
│   ├── ARCHITECTURE.md         # Архитектура (EN / RU)
│   └── HTTPS-PUSH.md           # Настройка HTTPS-пуша (EN / RU)
├── internal/
│   ├── config/                 # Строгий загрузчик YAML (KnownFields), дефолты, валидация
│   ├── engine/                 # Циклы опроса, watchdog пуша, автомат состояний, аналитика
│   ├── model/                  # Snapshot, Event, GameRecord, SessionRecord, WrappedSummary
│   ├── muos/                   # Парсеры Andromeda, проверка identity, санитайзер, системы
│   ├── muxzip/                 # Сборщик персональных архивов .muxzip (mode 0600)
│   ├── sink/
│   │   ├── filesnapshot/       # Атомарный снимок флота и опциональный wrapped.json
│   │   ├── httpserver/         # Web UI, SVG Wrapped, /metrics, /api/v1/*, POST ingest
│   │   ├── jsonl/              # Безопасный для logrotate журнал JSONL
│   │   └── lokihttp/           # Прямая отправка JSON+gzip в Loki
│   ├── source/webdashboard/    # HTTP-клиент опроса по нескольким локациям
│   └── store/                  # Встроенный SQLite и выборки Gaming Wrapped
├── presets/
│   ├── grafana-prometheus-docker/
│   ├── zabbix-alloy-systemd/
│   └── zabbix-loki-docker/
├── scripts/                    # BusyBox-скрипт HTTPS-пуша и шаблон env
├── site/                       # Статический лендинг GitHub Pages
└── testdata/andromeda/         # Обезличенные живые фикстуры /state/*.json
```

---

## 8. Проверенная схема muOS Andromeda (`2606.0_ANDROMEDA`)

Подтверждено напрямую на живых эндпоинтах Anbernic RG40XX H (`testdata/andromeda/`):

1. **Используемые эндпоинты.** `/state/status.json`, `/state/detail.json`, `/state/tracker.json`. Устаревший `/state/activity.json` индексируется по отображаемому имени (что вызывает коллизии одинаковых названий на разных платформах) и не опрашивается.
2. **Уникальные поля устройства (только в `detail.json`).** `system.serial`, `network.mac`, `network.hostname`, `system.device`.
3. **Подтвержденные единицы измерения и особенности `detail.json`.**
   - `runtime.temperature`: миллиградусы Цельсия (`49958` равно `49.958 C`).
   - `runtime.load`: массив числовых строк (`["2.57", "2.53", "1.88"]`), декодируется через `FlexFloat`.
   - `runtime.memory` и `runtime.swap`: кибибайты (умножаются на `1024` для байт).
   - `processor.speed`: кГц; `processor.gpu_speed`: Гц.
   - `battery.voltage`: мВ; `battery.design`: мАч.
   - `power`: нативные счетчики ОС `last_charged`, `time_on_battery`, `unplug`, `shutdown`, `boot`, `off_duration`, `off_delta`.
   - `network`: телеметрия Wi-Fi (`ssid` скрыт по умолчанию, пока не включен `expose_ssid: true`, `signal` в дБм, `frequency` в МГц, `ip`, `gateway`, `dns`).
   - `integrity`: 11 булевых флагов целостности прошивки (`signature`, `provenance`, `kernel`, `dtb`, `ramdisk`, `bootloader`, `boot_resources`, `scripts`, `frontend`, `device`, `modules`).
4. **Нативная история сессий в `/state/tracker.json`.**
   - Каждая игра имеет канонический ключ `key` (например, `"fc/battletoads (usa).nes"`) и массив `sessions[]` с полями `start`, `length`, `core`, `runtime`, `mode`, `battery`, `temperature`, `governor`, `suspends`, `ended`, `exit`.
   - Старые записи до Andromeda (`sessions: []`, `system: ""`) сохраняют точные `total_time` и `launches`, а система выводится из префикса `key`.
5. **Текущая запущенная игра (`status_playing.json`).**
   - Поле `running.content` содержит `{"name", "system", "core"}` во время игры и `null` в меню.
   - Счетчик `activity.launches` растет при запуске, а `activity.total_time` и `tracker.json` (`sessions[]`) финализируются при выходе из игры.
