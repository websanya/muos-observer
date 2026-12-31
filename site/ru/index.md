# muos-observer. История игр и ночной разряд батареи на muOS

> Сервис для вашего компьютера, Raspberry Pi или NAS. История игр хранится в локальном SQLite, а дома на консоль на muOS ничего ставить не нужно. Battery Lab отличает подтвержденный сон от неизвестных перерывов. Сервис также подтягивает RetroAchievements, собирает карточки 1080x1350 и передает показания в Home Assistant.

Для портативок на muOS Andromeda 2606 и Supernova 2612.

- Каноническая страница https://websanya.github.io/muos-observer/ru/
- GitHub https://github.com/websanya/muos-observer
- Релиз `v1.5.1` (2026-12-29) https://github.com/websanya/muos-observer/releases/tag/v1.5.1
- `llms.txt` https://websanya.github.io/muos-observer/llms.txt
- Markdown-версия (EN) https://websanya.github.io/muos-observer/index.md

## Ключевые возможности

- Подтвержденный сон вместо догадок (Battery Lab). На Supernova Battery Lab берет длительность сна и заряд из журнала ядра. При обрыве Wi-Fi без подтвержденного сна интервал можно найти в исключенных замерах.
- Датчики по MQTT из коробки (Home Assistant). Укажите свой MQTT-брокер в sinks.mqtt, и датчики появятся в Home Assistant сами. Пока консоль спит, текущие датчики переходят в unavailable, а последний расход во сне остается сохраненным.
- Итоговые карточки и RetroAchievements (Карточки + RA). Собирает итоговые карточки 1080x1350 в SVG и PNG с обложками игр и счетчиками открытых, пройденных и закрытых на 100% наборов из RetroAchievements Web API v1.

## Как менялся заряд за ночь без ложных провалов в 0%

Консоль отключает Wi-Fi сразу после нажатия кнопки питания. Переключите состояние от игры к потере сети и пробуждению, чтобы увидеть логику Battery Lab.

- Без обрыва в 0%, когда пропадает Wi-Fi. Пока консоль не отвечает, muos-observer не отдает текущие метрики батареи и температуры в Prometheus и переводит живые датчики MQTT в unavailable.
- Оценка появляется после пробуждения, а не по таймауту. Пропавший Wi-Fi сам по себе не доказывает сон. После возвращения в сеть Battery Lab проверяет uptime, часы, зарядку и сессии без сети, а затем считает %/ч с границами погрешности.
- Работает на платах без часов реального времени. Если системные часы консоли сбились до синхронизации по сети, расчет опирается на монотонный uptime и отмечает точность оценки.

## Попробуйте демо или подключите свою консоль

Можно открыть временное демо без консоли или сразу пройти рабочий запуск по шагам через init, doctor и run.

### 1. Создайте конфиг и запустите muos-observer

#### Docker (рекомендуется)
Создает каталоги ./config и ./state, генерирует config.yaml по опросу консоли, проверяет все командой doctor и запускает контейнер на http://127.0.0.1:9477/.

```bash
mkdir -p ./config ./state

# Replace 192.0.2.50 with your handheld Wi-Fi IP
# 1. Generate config.yaml from your handheld (Web Dashboard ON)
docker run --rm --user "$(id -u):$(id -g)" \
  -v "$PWD/config:/out" \
  ghcr.io/websanya/muos-observer:1.5.1 init \
  -url http://192.0.2.50 \
  -sqlite /var/lib/muos-observer/state.db \
  -out /out/config.yaml

# 2. Run live diagnostics before starting the daemon
docker run --rm --user "$(id -u):$(id -g)" \
  -v "$PWD/config:/etc/muos-observer:ro" \
  -v "$PWD/state:/var/lib/muos-observer" \
  ghcr.io/websanya/muos-observer:1.5.1 doctor \
  -config /etc/muos-observer/config.yaml

# 3. Start muos-observer with persistent SQLite
docker run -d --name muos-observer \
  --user "$(id -u):$(id -g)" \
  -p 127.0.0.1:9477:9477 \
  --restart unless-stopped \
  -v "$PWD/config:/etc/muos-observer:ro" \
  -v "$PWD/state:/var/lib/muos-observer" \
  ghcr.io/websanya/muos-observer:1.5.1
```

На том же компьютере откройте http://127.0.0.1:9477/ (Web UI, /wrapped карточки, /api/v1/battery-lab разбор сна). Для Raspberry Pi или NAS без монитора опубликуйте -p SERVER_LAN_IP:9477:9477 или пробросьте ssh -L 9477:127.0.0.1:9477 user@server. У Web UI нет экрана входа, поэтому порт 9477 никогда не выставляйте в интернет.

#### Бинарник (Linux / macOS)
Скачайте архив около 7 МБ под Linux (amd64/arm64) или macOS (arm64) из GitHub Releases. Во всех командах используется один путь ./config/config.yaml.

```bash
mkdir -p ./config ./state

# Replace 192.0.2.50 with your handheld Wi-Fi IP
# 1. Probe handheld and write ./config/config.yaml
./muos-observer init \
  -url http://192.0.2.50 \
  -sqlite ./state/state.db \
  -out ./config/config.yaml

# 2. Check handheld, database, clock, and temperature units
./muos-observer doctor -config ./config/config.yaml

# 3. Start the server (UI opens on http://127.0.0.1:9477/)
./muos-observer run -config ./config/config.yaml
```

По умолчанию слушает 127.0.0.1:9477. Если до этого запускали демо, остановите его, чтобы освободить порт 9477.

#### Демо (без консоли)
Поднимает временный сервер в оперативной памяти с тестовыми данными, обложками, историей Battery Lab и RetroAchievements. Остановка по Ctrl+C.

```bash
docker run --rm -p 127.0.0.1:9477:9477 \
  ghcr.io/websanya/muos-observer:1.5.1 demo
```

Откройте http://127.0.0.1:9477/ (дашборд), /wrapped (карточки) и /metrics (Prometheus).

### 2. Выберите способ подключения консоли

#### Домашний Wi-Fi (ничего на консоль)
Дома muos-observer сам опрашивает встроенный Web Dashboard в muOS по локальной сети. На саму консоль ничего ставить не нужно, и на карту памяти ничего не пишется.

```bash
# Verify healthcheck endpoint once muos-observer is running
./muos-observer healthcheck -url http://127.0.0.1:9477/healthz

# Or re-run full live diagnostics via Docker
docker run --rm --user "$(id -u):$(id -g)" \
  -v "$PWD/config:/etc/muos-observer:ro" \
  -v "$PWD/state:/var/lib/muos-observer" \
  ghcr.io/websanya/muos-observer:1.5.1 doctor \
  -config /etc/muos-observer/config.yaml
```

Никакого SSH и фоновых скриптов на консоли. Работает с одной и двумя картами SD.

#### HTTPS-пуш в поездках (.muxzip)
В поездках без VPN консоль сама шлет сжатые пакеты около 1 КБ по HTTPS (порт 443) через ваш Nginx или Caddy. Архив ставится один раз через Archive Manager.

В архиве .muxzip лежит токен вашей консоли, а SD-карты с FAT/exFAT не хранят права 0600. Удалите архив из ARCHIVE/ сразу после установки и не прикладывайте его к отчету об ошибке. Если файл попал в чужие руки, обновите token_file, перезапустите сервис и установите новый архив.

```bash
# Run ONLY the block for your firmware (do not paste all three at once).
mkdir -p ./out

# Supernova 2612 (writes MUOS/hook/startup/)
./muos-observer pack-muxzip \
  -target supernova \
  -config ./config/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out ./out/muos-observer-supernova-rg40xxh.muxzip

# Andromeda 2606 (writes MUOS/init/)
./muos-observer pack-muxzip \
  -target andromeda \
  -config ./config/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out ./out/muos-observer-andromeda-rg40xxh.muxzip

# Docker example (Supernova 2612; change -target to andromeda on 2606)
docker run --rm --user "$(id -u):$(id -g)" \
  -v "$PWD/config:/etc/muos-observer:ro" \
  -v "$PWD/out:/out" \
  ghcr.io/websanya/muos-observer:1.5.1 pack-muxzip \
  -target supernova \
  -config /etc/muos-observer/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out /out/muos-observer-supernova-rg40xxh.muxzip
```

Замените https://muos.example.com на адрес своего сервера. Внутри .muxzip лежит ваш Bearer-токен, поэтому удалите копию из ARCHIVE/ до перезагрузки.

## Home Assistant, Prometheus, Grafana, Zabbix или Loki

Готовые фрагменты конфига и пресеты Docker Compose. Встроенный Web UI работает и без них.

### Home Assistant (MQTT)
Если у вас уже есть MQTT-брокер, включите sinks.mqtt. При активном MQTT Discovery датчики батареи, разряда во сне, температуры и присутствия появятся в Home Assistant автоматически.

```yaml
sinks:
  mqtt:
    enabled: true
    # 127.0.0.1 is for native host runs; in Docker use your broker LAN IP or Compose service name
    broker: tcp://127.0.0.1:1883
    client_id: muos-observer
    discovery_prefix: homeassistant
    topic_prefix: muos_observer
    expire_after: 5m
    publish_game_title: false
```

### Prometheus и Grafana
Prometheus собирает метрики батареи, температуры, накопителей и времени в играх, а плагин Infinity берет топ игр из /api/v1/wrapped.

```yaml
sinks:
  http:
    enabled: true
    # Keep loopback on host; Docker sets MUOS_OBSERVER_LISTEN=0.0.0.0:9477.
    listen: 127.0.0.1:9477
    api:
      enabled: true
    metrics:
      enabled: true
```

```bash
docker compose \
  -f presets/grafana-prometheus-docker/docker-compose.yml up -d
```

### Zabbix и Loki
Атомарный снимок muos.json для Zabbix 7 и 8 работает в паре с журналом JSONL (права 0640, с поддержкой logrotate), который Grafana Alloy передает в Loki.

```yaml
sinks:
  file_snapshot:
    enabled: true
    path: /var/lib/zabbix-fleet/muos.json
    mode: "0644"
  jsonl_events:
    enabled: true
    path: /var/log/muos-observer/events.jsonl
    mode: "0640"
```

### Раздельный ingest и Loki
Вынесите sinks.http.ingest.listen на отдельный порт за Nginx или Caddy, чтобы наружу смотрел только POST /api/v1/ingest/{device_id}, а веб-интерфейс оставался только дома.

```yaml
devices:
  - id: rg40xxh
    push:
      enabled: true
      token_file: /etc/muos-observer/rg40xxh.token
      site_by_gateway:
        "192.168.1.1": home
sinks:
  http:
    enabled: true
    listen: 127.0.0.1:9477
    ingest:
      enabled: true
      # Separate listener for reverse proxy (isolates /api/v1/ingest/* from / and /api/v1/*)
      # For Docker split ingest set listen to 0.0.0.0:9478 and publish -p 127.0.0.1:9478:9478
      listen: 127.0.0.1:9478
  loki_http:
    enabled: true
    # For Docker replace 127.0.0.1 with the Loki LAN IP or Compose service name
    url: http://127.0.0.1:3100/loki/api/v1/push
```

## Чем muos-observer отличается от аналогов

| Параметр | muos-observer | RetroShelf | Только штатный трекер muOS |
|---|---|---|---|
| Где хранятся данные и аккаунт | Локальный SQLite на сервере, без аккаунта | Облачный сервер, нужен аккаунт | JSON-файлы на microSD консоли |
| Итоговые карточки и обложки | SVG/PNG 1080x1350, обложки, 3 темы | Веб-полка и итоги года | Нет |
| RetroAchievements | Опциональная синхронизация Web API v1 (открыто, пройдено, 100%) | Не интегрировано | Не отслеживается |
| Разряд батареи во сне и в игре | Классы сна и границы в Battery Lab, расход в игре (%/ч) | Не отслеживается | Не отслеживается |
| Телеметрия железа (SoC, RAM, Wi-Fi) | Текущие метрики и история в SQLite | Не отслеживается | Только текущий экран Web Dashboard |
| Запись на microSD консоли | Опрос по LAN не пишет на SD; HTTPS-пуш буферизует в /tmp | Зависит от клиента синхронизации | Пишет файлы сессий на карту SD |
| История сессий и несколько консолей | Без лимита в SQLite по всем консолям | Хранение в облаке, общий профиль | Ограниченная история на игру, отдельно на каждом устройстве |
| Интеграции и прошивки | Home Assistant (MQTT), Prometheus, Grafana, Zabbix, Loki (muOS 2606 и 2612) | Только веб (muOS, OnionOS, Knulli, ROCKNIX, Android) | Сырой локальный JSON (штатный muOS) |

## Проверенное железо и границы проекта

Проверено на Anbernic RG40XX H с Andromeda 2606 (1 или 2 карты SD) и Supernova 2612 (2 карты SD, HTTPS-пуш через hook/startup/).

Для сбора данных включите Web Dashboard. Другие консоли на muOS 2606 и 2612 должны работать, но на железе пока не проверялись.

### Чего muos-observer не делает
Это не облачный сервис, он не синхронизирует сохранения и ROM и не содержит встроенного входа по паролю для веб-интерфейса (держите порт 9477 на 127.0.0.1 или в домашней сети, а внешний прием пушей выносите на sinks.http.ingest.listen).

## Под капотом, как обработаны особенности портативок

- Одна сессия не попадет в историю дважды (SQLite). Сессии из tracker.json сохраняются по ключу (device_id, game_key, start_at). Повторные опросы и пуши не дублируют игровое время.
- Как учитываются игры из старых папок (Папки). Старые префиксы вроде FC и SFC автоматически приводятся к полным названиям систем Andromeda. Любое правило можно переопределить в system_aliases.
- Что будет, если на минуту пропадет Wi-Fi (Буфер 150 с). При обрыве связи статус в сети сразу падает в 0, но открытая игровая сессия держится в SQLite 150 секунд и не дробится на две.
- Другое устройство на том же IP не испортит базу (Идентификация). При запуске, перезапуске и смене сети сверяются serial, mac, hostname или device из detail.json. Чужой хост на переиспользованном DHCP-адресе отклоняется.
- Никаких лишних лейблов в таймсериях (Метрики). Названия игр, SSID, IP-адреса и имена хостов остаются только в SQLite и не раздувают метрики Prometheus, Loki и Zabbix.
- Обезличенный дамп по строгому белому списку (Багрепорты). Команда probe -dump-sanitized пропускает status.json, detail.json и tracker.json через строгий allowlist, оставляя только безопасные поля телеметрии и убирая серийники, MAC, IP, SSID и названия ROM.

## Частые вопросы

### Чем muos-observer отличается от RetroShelf и встроенного muOS Activity Tracker?
RetroShelf работает через облачный сервер с аккаунтом и не собирает телеметрию железа, а встроенный muOS Activity Tracker держит ограниченную историю по играм в JSON на карте microSD. muos-observer хранит неограниченную историю по всем консолям в локальном SQLite, добавляет диагностику сна Battery Lab, синхронизацию RetroAchievements, итоговые карточки 1080x1350 и выгрузку в Home Assistant (MQTT), Prometheus, Grafana, Zabbix и Loki.

### Какие консоли и версии muOS работают?
Проверено на Anbernic RG40XX H с Andromeda 2606 (1 или 2 карты SD) и Supernova 2612 (2 карты SD, HTTPS-пуш из hook/startup/). Другие консоли на muOS 2606 и 2612 с включенным Web Dashboard должны работать, но на железе пока не проверялись.

### Как Battery Lab отличает настоящий сон от пропавшего Wi-Fi или перезагрузки?
Пока консоль не отвечает, muos-observer не отдает текущие метрики батареи, поэтому график не падает в 0%, и не называет перерыв сном заранее. После возвращения в сеть Battery Lab сверяет монотонный uptime, часы, зарядку и игровые сессии без сети, а затем присваивает класс confirmed_sleep, probable_sleep, offline_unknown, reboot, charging_interrupted или insufficient_data с границами погрешности.

### Можно ли подключить Home Assistant без Prometheus и Grafana?
Да. Включите sinks.mqtt в config.yaml и укажите адрес вашего MQTT-брокера. При включенном MQTT Discovery Home Assistant сам создаст датчики батареи, ночного разряда, температуры и присутствия без дополнительных экспортеров.

### Как работает синхронизация с RetroAchievements?
Укажите свой ник и ключ Web API в разделе integrations.retroachievements файла config.yaml. Сервер сам сопоставит сыгранные игры, сохранит открытые, пройденные и закрытые на 100% наборы в SQLite и покажет их в Web UI и на итоговых карточках без нагрузки на консоль.

### Изнашивает ли трекер карту памяти microSD?
В режиме опроса по домашней сети на консоль ничего не ставится и на карту ничего не пишется. В режиме HTTPS-пуша один небольшой скрипт ставится разово через Archive Manager, читает /run/muos/state из RAM и держит временные буферы только в /tmp (tmpfs).

### Нужен ли SSH на консоли для настройки пуша в поездках?
Нет. Соберите архив на сервере через pack-muxzip и на 2612 передайте -target supernova, потому что архивы init/ по умолчанию могут перезаписать чужие файлы автозапуска на Supernova. Включите Web Dashboard и Configuration -> General Settings -> Advanced -> User Hook Scripts на 2612 (User Init Scripts на 2606), установите архив через Archive Manager и сразу удалите его с карты, поскольку в нем есть токен.

### Какие права и тома нужны Docker-контейнеру?
Заранее создайте каталоги ./config и ./state, передайте --user "$(id -u):$(id -g)", смонтируйте ./state на локальный диск (не на NFS или SMB), а ./config подключите в режиме только чтения в /etc/muos-observer:ro. Для воспроизводимых обновлений фиксируйте образ по @sha256 из IMAGE_DIGEST.txt.

## Тема NeoRetro для muOS

Темная и светлая темы под все 5 разрешений muOS в тех же палитрах Daylight paper и Midnight plum, что и этот дашборд.
- https://websanya.github.io/muos-neoretro/ru/
- Автор Александр Гончаров (`websanya`), https://websanya.ru/
