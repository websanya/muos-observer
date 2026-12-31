# muos-observer

[English](README.md) | **Русский** · [Превью и документация](https://websanya.github.io/muos-observer/ru/) · [Тема NeoRetro для muOS](https://websanya.github.io/muos-neoretro/ru/)

[![CI](https://github.com/websanya/muos-observer/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/websanya/muos-observer/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/websanya/muos-observer)](https://github.com/websanya/muos-observer/releases/latest)
[![GHCR: muos-observer](https://img.shields.io/badge/GHCR-muos--observer-2496ED)](https://github.com/websanya/muos-observer/pkgs/container/muos-observer)
[![muOS: 2606 | 2612](https://img.shields.io/badge/muOS-2606_%7C_2612-6753AD)](#проверенное-оборудование)
[![License: MIT](https://img.shields.io/badge/License-MIT-green)](LICENSE)

Сервис `muos-observer` работает на вашем ПК, Raspberry Pi или NAS, считает игровое время и расход батареи на консолях muOS Andromeda 2606 и Supernova 2612 по Wi-Fi без записи на microSD консоли и строит итоговые карточки 1080x1350 в формате Wrapped. Архив `.tar.gz` весит около 7 МБ, статический бинарник со встроенной базой SQLite около 12 МБ, облачные аккаунты не нужны.

Смотрите интерактивное превью и документацию на [websanya.github.io/muos-observer/ru/](https://websanya.github.io/muos-observer/ru/).

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wrapped-card-midnight.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/wrapped-card-daylight.svg">
    <img src="docs/assets/wrapped-card-midnight.svg" alt="Пример карточки muOS Gaming Wrapped с обложкой и достижениями RetroAchievements" width="420">
  </picture>
</p>

## Попробуйте демо (без консоли)

Команда `demo` поднимает временный сервер в оперативной памяти с тестовыми данными консоли, обложками и RetroAchievements. На диск ничего не пишется, остановка по `Ctrl+C`.

```bash
docker run --rm -p 127.0.0.1:9477:9477 ghcr.io/websanya/muos-observer:1.5.1 demo
```

Или запустите нативный бинарник.

```bash
./muos-observer demo
```

Откройте в браузере:

- `http://localhost:9477/` показывает состояние консоли и топ игр.
- `http://localhost:9477/wrapped` выводит итоговую карточку 1080x1350 с выбором периода и скачиванием PNG и SVG.
- `http://localhost:9477/metrics` отдает метрики Prometheus.

Первый запуск Docker скачивает образ один раз, а данные демо остаются в памяти, пока вы не остановите процесс.

## Быстрая настройка (домашний Wi-Fi и опрос по локальной сети)

В режиме опроса по локальной сети на консоль ничего не ставят. Включите встроенный Web Dashboard в muOS и выберите способ запуска ниже.

### Перед стартом на консоли

1. Включите Web Dashboard в меню Configuration -> Connectivity -> Web Services -> Web Dashboard. На Supernova 2612 состояние read-only работает даже с включенной аутентификацией.
2. Запишите Wi-Fi IP консоли. В примерах используется `192.0.2.50`, поэтому замените его на адрес вашей консоли и по возможности закрепите этот адрес в DHCP роутера.
3. Держите консоль бодрой на главном экране во время `init` и `doctor`, потому что во сне Wi-Fi отключается.

### Вариант A. Docker на Linux, Raspberry Pi и NAS

1. Создайте каталоги и соберите минимальный конфиг опросом консоли (или скопируйте [configs/quickstart.yaml](configs/quickstart.yaml) в `./config/config.yaml`).
   ```bash
   mkdir -p ./config ./state
   docker run --rm --user "$(id -u):$(id -g)" -v "$PWD/config:/out" \
     ghcr.io/websanya/muos-observer:1.5.1 init \
     -url http://192.0.2.50 -sqlite /var/lib/muos-observer/state.db -out /out/config.yaml
   ```
2. Проверьте всю цепочку командой `doctor`, которая смотрит конфиг, путь к SQLite, слушателя, доступность консоли, совпадение `identity`, расхождение часов и единицы температуры.
   ```bash
   docker run --rm --user "$(id -u):$(id -g)" \
     -v "$PWD/config:/etc/muos-observer:ro" \
     -v "$PWD/state:/var/lib/muos-observer" \
     ghcr.io/websanya/muos-observer:1.5.1 doctor -config /etc/muos-observer/config.yaml
   ```
3. Запустите контейнер от своего UID и GID. `--user "$(id -u):$(id -g)"` избавляет от возни с `chown 65532` и работает в rootless Docker и Podman.
   ```bash
   docker run -d --name muos-observer \
     --restart unless-stopped \
     --user "$(id -u):$(id -g)" \
     -p 127.0.0.1:9477:9477 \
     -v "$PWD/config:/etc/muos-observer:ro" \
     -v "$PWD/state:/var/lib/muos-observer" \
     ghcr.io/websanya/muos-observer:1.5.1
   ```

#### Открытие Web UI и заметка о безопасности

- На той же машине откройте `http://127.0.0.1:9477/`.
- С другого устройства в вашей сети замените `-p 127.0.0.1:9477:9477` на `-p SERVER_LAN_IP:9477:9477` или пробросьте порт командой `ssh -L 9477:127.0.0.1:9477 user@server`.

> У Web UI нет экрана входа. Никогда не выставляйте порт 9477 в интернет.

#### Заметки по эксплуатации в Docker

- Монтируйте весь каталог `./config` только на чтение (`./config:/etc/muos-observer:ro`), чтобы `token_file` и `api_key_file` оставались видимыми внутри контейнера.
- Держите `state.db` на локальном диске, а не на NFS или SMB.
- Внутри контейнера уже задано `MUOS_OBSERVER_LISTEN=0.0.0.0:9477`, поэтому `listen` в YAML править не нужно.
- Для воспроизводимых сборок фиксируйте образ по digest `@sha256:...` из `IMAGE_DIGEST.txt` в релизе.
- Проверка здоровья через `curl -fsS http://127.0.0.1:9477/healthz` или `docker inspect --format '{{.State.Health.Status}}' muos-observer`.
- Обновление сводится к тому, чтобы обновить тег образа (например, дальше `1.5.1`), скачать новый образ, удалить контейнер и запустить его с теми же монтированиями.

### Вариант B. Docker Desktop на macOS и Windows

Bash (macOS или WSL2; на Windows без WSL2 используйте PowerShell ниже)

```bash
mkdir -p ./config ./state

docker run --rm --user "$(id -u):$(id -g)" -v "$PWD/config:/out" \
  ghcr.io/websanya/muos-observer:1.5.1 init \
  -url http://192.0.2.50 -sqlite /var/lib/muos-observer/state.db -out /out/config.yaml

docker run --rm --user "$(id -u):$(id -g)" \
  -v "$PWD/config:/etc/muos-observer:ro" \
  -v "$PWD/state:/var/lib/muos-observer" \
  ghcr.io/websanya/muos-observer:1.5.1 doctor -config /etc/muos-observer/config.yaml

docker run -d --name muos-observer \
  --restart unless-stopped \
  --user "$(id -u):$(id -g)" \
  -p 127.0.0.1:9477:9477 \
  -v "$PWD/config:/etc/muos-observer:ro" \
  -v "$PWD/state:/var/lib/muos-observer" \
  ghcr.io/websanya/muos-observer:1.5.1
```

PowerShell

```powershell
New-Item -ItemType Directory -Force config, state

docker run --rm -v "${PWD}/config:/out" ghcr.io/websanya/muos-observer:1.5.1 init -url http://192.0.2.50 -sqlite /var/lib/muos-observer/state.db -out /out/config.yaml

docker run --rm -v "${PWD}/config:/etc/muos-observer:ro" -v "${PWD}/state:/var/lib/muos-observer" ghcr.io/websanya/muos-observer:1.5.1 doctor -config /etc/muos-observer/config.yaml

docker run -d --name muos-observer --restart unless-stopped -p 127.0.0.1:9477:9477 -v "${PWD}/config:/etc/muos-observer:ro" -v "${PWD}/state:/var/lib/muos-observer" ghcr.io/websanya/muos-observer:1.5.1
```

Откройте `http://localhost:9477/`, когда контейнер поднимется.

### Вариант C. Статический бинарник (Linux amd64/arm64 и macOS arm64 Apple Silicon)

Скачайте архив `.tar.gz` под свою архитектуру из [GitHub Releases](https://github.com/websanya/muos-observer/releases/latest) и распакуйте `muos-observer`. На macOS сборка есть только для Apple Silicon (`arm64`), а если Gatekeeper блокирует запуск, снимите карантин командой `xattr -d com.apple.quarantine ./muos-observer`.

```bash
mkdir -p ./config ./state
./muos-observer init -url http://192.0.2.50 -sqlite ./state/state.db -out ./config/config.yaml
./muos-observer doctor -config ./config/config.yaml
./muos-observer run -config ./config/config.yaml
```

Откройте `http://127.0.0.1:9477/`.

В Linux systemd-юнит лежит в [presets/zabbix-alloy-systemd/muos-observer.service](presets/zabbix-alloy-systemd/muos-observer.service) и работает самостоятельно, пока выходы Zabbix и Alloy отключены.

Полный справочный набор опций для multi-site roaming, RetroAchievements, Home Assistant MQTT, Prometheus, Zabbix и Loki описан в [configs/muos-observer.example.yaml](configs/muos-observer.example.yaml).

## Скриншоты

Встроенный Web UI на `/` переключается между палитрами Daylight и Midnight из темы-компаньона [NeoRetro для muOS](https://github.com/websanya/muos-neoretro) ([превью в браузере](https://websanya.github.io/muos-neoretro/ru/)) и показывает текущее состояние консоли, миниатюры обложек и прогресс RetroAchievements:

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/webui-midnight.png">
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/webui-daylight.png">
    <img src="docs/assets/webui-midnight.png" alt="Встроенный Web UI muos-observer в теме NeoRetro" width="840">
  </picture>
</p>

Отдельный дашборд для Prometheus и Grafana ([dashboards/grafana-prometheus-only.json](dashboards/grafana-prometheus-only.json)) рисует разрывы во время сна вместо ложных падений до `0%` заряда или `0 °C`, а также скорость разряда во сне и таблицу Top Games из SQLite через Infinity:

<p align="center">
  <img src="docs/assets/grafana-dashboard.png" alt="Дашборд muos-observer в Grafana с разрывами во время сна" width="840">
</p>

## Выберите свой стек

Включайте только нужные выходы. Один статический бинарник Go, собранный с `CGO_ENABLED=0`, поддерживает все режимы, архив `.tar.gz` весит около 7 МБ, а сам бинарник около 12 МБ.

| Задача | Что нужно запустить | Готовый пресет |
| :--- | :--- | :--- |
| Только статистика игр, Battery Lab и карточки Wrapped | Один контейнер `muos-observer` на порту 9477 | Встроенный Web UI на `/` и `/wrapped` |
| Графики для хоумлаба в Prometheus и Grafana | `muos-observer`, Prometheus и Grafana | [presets/grafana-prometheus-docker/](presets/grafana-prometheus-docker/docker-compose.yml) |
| Сенсоры умного дома в Home Assistant | `muos-observer` с автообнаружением `sinks.mqtt` | Секция `sinks.mqtt` в [configs/muos-observer.example.yaml](configs/muos-observer.example.yaml) |
| Мониторинг в Zabbix и Loki | `muos-observer`, Zabbix Agent 2, Alloy и Loki | [presets/zabbix-alloy-systemd/](presets/zabbix-alloy-systemd/muos-observer.service) |
| Прямая отправка в Loki в Docker | `muos-observer` с выходом `loki_http` | [presets/zabbix-loki-docker/](presets/zabbix-loki-docker/docker-compose.yml) |

## Как данные уходят с консоли

Выберите один способ доставки или используйте оба одновременно:

1. В режиме опроса по локальной сети `muos-observer` опрашивает встроенный Web Dashboard в muOS 2606 и 2612 по путям `/state/status.json`, `/state/detail.json` и `/state/tracker.json`. На консоль ничего ставить не нужно, а список из нескольких адресов позволяет доставать данные дома, в офисе или через VPN.
2. В режиме HTTPS-пуша BusyBox-скрипт [scripts/muos-push.sh](scripts/muos-push.sh) запускается из `MUOS/init/` на 2606 или `MUOS/hook/startup/` на 2612, держит временные файлы в `/tmp` и отправляет gzip-пакеты около 1 КБ на порт 443 через любой Wi-Fi или мобильную точку доступа.

## Опциональный режим для поездок (HTTPS-пуш без SSH)

Что нужно до сборки пакета `.muxzip`:

1. Публичное имя хоста с TLS-сертификатом на порту 443. Nginx или Caddy принимает HTTPS на порту 443 и пересылает `POST /api/v1/ingest/*` в `muos-observer`.
2. Сгенерированный токен из 64 hex-символов, например `(umask 077; openssl rand -hex 32 > ./config/rg40xxh.token)`.
3. `push.enabled: true` и `sinks.http.ingest.enabled: true` в `config.yaml`, `-device` совпадает с `devices[].id`, а `push.token_file` указывает на `./config/rg40xxh.token` для нативного запуска или на `/etc/muos-observer/rg40xxh.token` в Docker.

Дальше разделите слушатель приема между нативным хостом и Docker:

- На нативном хосте задайте `sinks.http.ingest.listen` равным `127.0.0.1:9478` и проксируйте на `127.0.0.1:9478`.
- В Docker задайте `sinks.http.ingest.listen` равным `0.0.0.0:9478`, опубликуйте `-p 127.0.0.1:9478:9478` и проксируйте на `127.0.0.1:9478`.

> **Supernova 2612.** Никогда не ставьте архив 2606 с каталогом `init/` на Supernova 2612, потому что старый обработчик init перемещает каталог и может затереть другие файлы автозапуска. Всегда передавайте `-target supernova` и включайте Web Dashboard вместе с Configuration -> General Settings -> Advanced -> User Hook Scripts на 2612 (User Init Scripts на 2606).

### Supernova 2612, нативный бинарник

```bash
./muos-observer pack-muxzip \
  -target supernova \
  -config ./config/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out muos-observer-supernova-rg40xxh.muxzip
```

### Andromeda 2606, нативный бинарник

```bash
./muos-observer pack-muxzip \
  -target andromeda \
  -config ./config/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out muos-observer-andromeda-rg40xxh.muxzip
```

### Docker

На 2606 замените `-target supernova` на `-target andromeda`.

```bash
docker run --rm --user "$(id -u):$(id -g)" \
  -v "$PWD/config:/etc/muos-observer:ro" \
  -v "$PWD:/out" \
  ghcr.io/websanya/muos-observer:1.5.1 pack-muxzip \
  -target supernova \
  -config /etc/muos-observer/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out /out/muos-observer-supernova-rg40xxh.muxzip
```

Скопируйте файл `.muxzip` в `SD1/ARCHIVE/` или `SD2/ARCHIVE/` на карте памяти, откройте на консоли **Applications**, выберите **Archive Manager**, установите архив, удалите копию `.muxzip` из `ARCHIVE/` и перезагрузите консоль.

> Внутри архива `.muxzip` зашит персональный Bearer-токен устройства. `pack-muxzip` создает файл с правами `0600` на Linux и macOS, но файловые системы FAT32 и exFAT на SD-картах игнорируют права Unix. **Удалите копию `.muxzip` из `ARCHIVE/` сразу после установки**, не загружайте ее в облачные резервные копии SD-карты и **никогда не прикладывайте к багрепортам**.
>
> Чтобы заменить утекший токен без переустановки сервера, запишите новый токен из 64 hex-символов (`openssl rand -hex 32`) в `token_file`, перезапустите `muos-observer`, снова выполните `pack-muxzip` с нужным `-target`, установите новый `.muxzip` через Archive Manager и удалите архив из `ARCHIVE/`.

Примеры настройки обратного прокси для Nginx и Caddy, а также ручной установки по SSH, описаны в [docs/HTTPS-PUSH.ru.md](docs/HTTPS-PUSH.ru.md).

## Что измеряет muos-observer

- Встроенная база SQLite на чистом Go идемпотентно импортирует сессии из `tracker.json`, сводит устаревшие префиксы каталогов вроде `FC` к `Nintendo NES - Famicom` и применяет словарь `system_aliases`.
- Карточки Wrapped строятся в 1080x1350 в SVG и PNG за все время, год, месяц или последние 30 дней, с обложками и прогрессом RetroAchievements, которые подтягиваются на сервере.
- Battery Lab считает разряд между выключением и включением, расход в активной игре и ночной разряд во сне, классифицирует каждый офлайн-интервал и отдает медианы за 7 ночей с оценкой достоверности.
- Строгий контракт `runtime.temperature` проверяет миллиградусы Цельсия и физические границы SoC и возвращает диагностическое предупреждение вместо ложных значений.
- Опциональное автообнаружение Home Assistant MQTT публикует заряд, статус зарядки, температуру, присутствие, время последнего контакта и сохраненный ночной разряд.
- Расхождение часов ловится в обе стороны, а разрывы сна остаются чистыми, поэтому `/metrics` опускает текущие метрики, а графики показывают разрывы вместо ложных падений до 0% или 0 °C.

Названия игр, имена хостов, IP-адреса и Wi-Fi SSID никогда не попадают в лейблы Prometheus, лейблы потоков Loki и ключи обнаружения Zabbix. Полный поток данных описан в [docs/ARCHITECTURE.ru.md](docs/ARCHITECTURE.ru.md).

## Что он не делает

- Это не облачный сервис. Все лежит в локальной базе SQLite на вашей машине.
- Сейвы и ROM не синхронизируются. Консоль продолжает играть сама по себе.
- У встроенного Web UI нет аутентификации, поэтому держите порт 9477 подальше от интернета.

## Проверенное оборудование

| Устройство | Прошивка | Опрос по LAN | HTTPS-пуш | Раскладка SD | Статус |
| :--- | :--- | :--- | :--- | :--- | :--- |
| Anbernic RG40XX H | Andromeda 2606 | Проверено | Проверено | 1 или 2 карты | Проверено |
| Anbernic RG40XX H | Supernova 2612, сборка `d6fe7afd8` | Ожидается | Проверено из `MUOS/hook/startup/` | 2 карты | Проверен HTTPS-пуш |
| Другие консоли на muOS 2606 и 2612 с Web Dashboard | 2606 или 2612 | Ожидается | Ожидается | 1 или 2 карты | Не проверялось |

## Сообщения о новых версиях muOS и других консолях

Если будущая сборка muOS изменит формат `/state/*.json`, запустите команду `probe` из бинарника на [GitHub Releases](https://github.com/websanya/muos-observer/releases/latest) и прикрепите вывод к issue.

```bash
./muos-observer probe -url http://192.0.2.50 -dump-sanitized ./muos-fixtures
```

Тот же probe через Docker, который сохранит `./muos-fixtures` от вашего пользователя.

```bash
mkdir -p ./muos-fixtures
docker run --rm -u "$(id -u):$(id -g)" -v "$PWD/muos-fixtures:/out" \
  ghcr.io/websanya/muos-observer:1.5.1 probe -url http://192.0.2.50 -dump-sanitized /out
```

Команда использует строгий белый список. Известные безопасные метрики сохраняют значения, приватные поля (серийный номер, MAC, имя хоста, SSID, BSSID, локальные IP, названия и пути ROM) заменяются заглушками, а неизвестные строковые поля будущих версий muOS превращаются в `<redacted-unknown-string>`, при этом структура и типы JSON остаются нетронутыми. Проверьте созданные файлы перед публикацией.

## Сборка и тестирование

Запустите проверку и сборку через Docker.

```bash
make docker-test
make docker-build
```

Запустите проверку и сборку с локальным Go 1.26 или новее.

```bash
make vet
make test
make build
```

## Документация

- [docs/ARCHITECTURE.ru.md](docs/ARCHITECTURE.ru.md) описывает поток данных, правила конечного автомата и заметки по схеме muOS.
- [docs/HTTPS-PUSH.ru.md](docs/HTTPS-PUSH.ru.md) описывает настройку HTTPS-пуша за Nginx и Caddy и экспорт `wrapped_path` для изолированной Grafana.
- [dashboards/README.ru.md](dashboards/README.ru.md) описывает дашборд Grafana для Prometheus, шаблон Zabbix 7 и 8 и дашборд для Zabbix и Loki.
- [CHANGELOG.ru.md](CHANGELOG.ru.md) содержит список изменений.
- [CONTRIBUTING.ru.md](CONTRIBUTING.ru.md), [SECURITY.ru.md](SECURITY.ru.md) и [CODE_OF_CONDUCT.ru.md](CODE_OF_CONDUCT.ru.md) описывают правила участия, политику безопасности и кодекс поведения.

## Другие проекты для muOS

| Проект | Что делает |
| :--- | :--- |
| [muos-neoretro](https://github.com/websanya/muos-neoretro) | Темные и светлые темы для всех 5 разрешений muOS |
| [muos-observer](https://github.com/websanya/muos-observer) | Локальный сервис учета времени в играх, карточек Wrapped и разряда во сне (Battery Lab) |
| [muos-theme-lint](https://github.com/websanya/muos-theme-lint) | Статический линтер для распакованных тем muOS (консоль не нужна) |
| [muos-device-lab](https://github.com/websanya/muos-device-lab) | Живая автоматизация UI, ввод и снимки экрана по SSH |
| [muos-sd-doctor](https://github.com/websanya/muos-sd-doctor) | Офлайн-диагностика раскладки SD и архивов (стадия проектирования) |

## Поддержка

Если проект экономит ваше время, [Boosty](https://boosty.to/websanya) покрывает тестовое железо и электричество.

## Лицензия

[MIT](LICENSE)
