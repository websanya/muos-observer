# muos-observer

[English](README.md) | **Русский** · [Превью и документация](https://websanya.github.io/muos-observer/ru/) · [Тема NeoRetro для muOS](https://websanya.github.io/muos-neoretro/ru/)

[![CI](https://github.com/websanya/muos-observer/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/websanya/muos-observer/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/websanya/muos-observer)](https://github.com/websanya/muos-observer/releases/latest)
[![GHCR: muos-observer](https://img.shields.io/badge/GHCR-muos--observer-2496ED)](https://github.com/websanya/muos-observer/pkgs/container/muos-observer)
[![muOS: 2606.0+](https://img.shields.io/badge/muOS-2606.0%2B-6753AD)](#проверенное-оборудование)
[![License: MIT](https://img.shields.io/badge/License-MIT-green)](LICENSE)

`muos-observer` считает игровое время, строит итоговые карточки 1080x1350 (в стиле Spotify Wrapped) и собирает телеметрию батареи с портативных консолей на muOS Andromeda 2606 и Supernova 2612. Данные лежат в локальной базе SQLite на вашем сервере. Облачные аккаунты не нужны, а на карту microSD консоли при сборе телеметрии ничего не пишется.

Посмотрите интерактивное превью и документацию на сайте [websanya.github.io/muos-observer/ru/](https://websanya.github.io/muos-observer/ru/).

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wrapped-card-midnight.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/wrapped-card-daylight.svg">
    <img src="docs/assets/wrapped-card-midnight.svg" alt="Пример карточки muOS Gaming Wrapped с обложкой и достижениями RetroAchievements" width="420">
  </picture>
</p>

На [Boosty](https://boosty.to/websanya) можно поддержать тесты расхода батареи на разных моделях консолей.

## Скриншоты

Встроенный Web UI на `/` переключается между палитрами Daylight и Midnight из темы-компаньона [NeoRetro для muOS](https://github.com/websanya/muos-neoretro) ([превью в браузере](https://websanya.github.io/muos-neoretro/ru/)) и показывает текущее состояние консоли, миниатюры обложек и прогресс RetroAchievements:

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/webui-midnight.png">
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/webui-daylight.png">
    <img src="docs/assets/webui-midnight.png" alt="Встроенный Web UI muos-observer в теме NeoRetro" width="840">
  </picture>
</p>

Отдельный дашборд для Prometheus и Grafana ([dashboards/grafana-prometheus-only.json](dashboards/grafana-prometheus-only.json)) рисует разрывы во время сна вместо ложных падений до `0%` заряда или `0 °C`, считает скорость разряда во сне и подтягивает таблицу игр из SQLite через Infinity:

<p align="center">
  <img src="docs/assets/grafana-dashboard.png" alt="Дашборд muos-observer в Grafana с разрывами во время сна" width="840">
</p>

## Попробуйте за 10 секунд

Хотите посмотреть интерфейс без реальной консоли и конфига? Команда `demo` поднимает временный сервер в оперативной памяти с тестовыми консолями, обложками и RetroAchievements (на диск ничего не пишется, остановка по `Ctrl+C`):

```bash
docker run --rm -p 127.0.0.1:9477:9477 ghcr.io/websanya/muos-observer:1.5.1 demo
```

Откройте в браузере:

- `http://localhost:9477/` показывает состояние консоли и топ игр.
- `http://localhost:9477/wrapped` выводит итоговую карточку 1080x1350 с выбором периода и скачиванием PNG и SVG. Ссылка на Boosty остается на странице и не попадает на карточку.
- `http://localhost:9477/metrics` отдает метрики Prometheus.

## Выберите свой стек

Включайте только нужные выходы. Один статический бинарный файл Go размером около 12 МБ (собран с `CGO_ENABLED=0`) поддерживает все режимы.

| Задача | Что нужно запустить | Готовый пресет |
| :--- | :--- | :--- |
| Только статистика игр, Battery Lab и карточки Wrapped | Один контейнер `muos-observer` на порту 9477 | Встроенный Web UI на `/` и `/wrapped` |
| Графики для хоумлаба в Prometheus и Grafana | `muos-observer`, Prometheus и Grafana | [presets/grafana-prometheus-docker/](presets/grafana-prometheus-docker/docker-compose.yml) |
| Сенсоры умного дома в Home Assistant | `muos-observer` с автообнаружением `sinks.mqtt` | Секция `sinks.mqtt` в [configs/muos-observer.example.yaml](configs/muos-observer.example.yaml) |
| Мониторинг в Zabbix и Loki | `muos-observer`, Zabbix Agent 2, Alloy и Loki | [presets/zabbix-alloy-systemd/](presets/zabbix-alloy-systemd/muos-observer.service) |
| Прямая отправка в Loki в Docker | `muos-observer` с выходом `loki_http` | [presets/zabbix-loki-docker/](presets/zabbix-loki-docker/docker-compose.yml) |

## Как данные уходят с консоли

Вы можете выбрать один из способов доставки или использовать оба одновременно:

1. По локальной сети `muos-observer` опрашивает встроенный Web Dashboard в muOS Andromeda по путям `/state/status.json`, `/state/detail.json` и `/state/tracker.json`. На консоль ничего ставить не нужно, а список из нескольких адресов позволяет находить устройство дома, в офисе или через VPN.
2. Для HTTPS-пуша из любой сети скрипт BusyBox [scripts/muos-push.sh](scripts/muos-push.sh) запускается из `MUOS/init/` на 2606 или `MUOS/hook/startup/` на 2612, держит временные файлы в памяти (`/tmp`) и отправляет пакеты gzip около 1 КБ на порт 443 через любой Wi-Fi или мобильную точку доступа.

## Быстрая настройка для вашей консоли (домашний Wi-Fi и опрос по локальной сети)

В режиме опроса по локальной сети на консоль ничего ставить не нужно. Включите **Web Dashboard** в настройках muOS и выберите удобный способ запуска ниже.

Храните базу SQLite `state.db` только на **локальном диске** (не размещайте ее на NFS или SMB). Для воспроизводимых развертываний в Docker фиксируйте образ по неизменяемому digest из файла `IMAGE_DIGEST.txt` в релизе (`ghcr.io/websanya/muos-observer@sha256:...`).

### Вариант A. Docker на Linux (рекомендуется для серверов и Raspberry Pi)

Монтируйте весь **каталог** конфигурации (`./config:/etc/muos-observer:ro`), а не одиночный файл `config.yaml`: тогда соседние файлы секретов (`token_file`, `api_key_file`) будут видны внутри контейнера, а атомарное сохранение в редакторе не сломает bind-mount. В образе уже задано `MUOS_OBSERVER_LISTEN=0.0.0.0:9477`, поэтому править `listen` в YAML вручную не нужно.

1. Сгенерируйте минимальный конфиг по живому опросу консоли (или скопируйте [configs/quickstart.yaml](configs/quickstart.yaml) в `./config/config.yaml`):
   ```bash
   mkdir -p ./config ./state
   docker run --rm --user "$(id -u):$(id -g)" -v "$PWD/config:/out" \
     ghcr.io/websanya/muos-observer:1.5.1 init \
     -url http://192.0.2.50 -sqlite /var/lib/muos-observer/state.db -out /out/config.yaml
   ```
2. Проверьте всю цепочку командой `doctor` (конфиг, запись в SQLite, порт, доступность консоли, совпадение `identity`, расхождение часов и единицы температуры):
   ```bash
   docker run --rm --user "$(id -u):$(id -g)" \
     -v "$PWD/config:/etc/muos-observer:ro" \
     -v "$PWD/state:/var/lib/muos-observer" \
     ghcr.io/websanya/muos-observer:1.5.1 doctor -config /etc/muos-observer/config.yaml
   ```
3. Запустите контейнер от своего UID/GID (`--user "$(id -u):$(id -g)"` избавляет от `chown 65532` и работает в rootless Docker и Podman):
   ```bash
   docker run -d --name muos-observer \
     --user "$(id -u):$(id -g)" \
     -p 127.0.0.1:9477:9477 \
     -v "$PWD/config:/etc/muos-observer:ro" \
     -v "$PWD/state:/var/lib/muos-observer" \
     ghcr.io/websanya/muos-observer:1.5.1
   ```
   Проверьте `/healthz` (`curl -fsS http://127.0.0.1:9477/healthz`) или статус встроенного Docker `HEALTHCHECK` (`docker inspect --format '{{.State.Health.Status}}' muos-observer`).

### Вариант B. Docker Desktop (macOS и Windows)

```bash
mkdir -p ./config ./state
docker run --rm -v "$PWD/config:/out" \
  ghcr.io/websanya/muos-observer:1.5.1 init \
  -url http://192.0.2.50 -sqlite /var/lib/muos-observer/state.db -out /out/config.yaml

docker run -d --name muos-observer \
  -p 127.0.0.1:9477:9477 \
  -v "$PWD/config:/etc/muos-observer:ro" \
  -v "$PWD/state:/var/lib/muos-observer" \
  ghcr.io/websanya/muos-observer:1.5.1
```

### Вариант C. Нативный бинарник (Linux и macOS, без Docker)

Скачайте архив `.tar.gz` под свою архитектуру из [GitHub Releases](https://github.com/websanya/muos-observer/releases/latest), распакуйте `muos-observer` и храните SQLite в локальном `./state.db` (права root на `/var/lib` не требуются):

```bash
muos-observer init -url http://192.0.2.50 -sqlite ./state.db -out ./config.yaml
muos-observer doctor -config ./config.yaml
muos-observer run -config ./config.yaml
```

Полный справочник всех настроек (роуминг по нескольким сетям, RetroAchievements, Home Assistant MQTT, Prometheus, Zabbix, Loki) приведен в [configs/muos-observer.example.yaml](configs/muos-observer.example.yaml).

## Установка на консоль без SSH (опциональный HTTPS-пуш для поездок)

> **Supernova 2612.** В командах ниже добавьте `-target supernova` после `pack-muxzip`. Включите Web Dashboard и User Hook Scripts. Архив по умолчанию предназначен для Andromeda 2606. На Supernova его каталог `init/` может затереть другие файлы автозапуска. [Инструкция по установке](docs/HTTPS-PUSH.ru.md)

Предварительные условия перед сборкой `.muxzip`:

1. Включите `push.enabled: true` и укажите `token_file` (или `token_env`) для устройства в `config.yaml`, разместив файл токена внутри примонтированного каталога конфигурации.
2. Включите `sinks.http.ingest.enabled: true` (при желании задайте отдельный `sinks.http.ingest.listen: 127.0.0.1:9478`, чтобы обратный прокси имел доступ только к `/api/v1/ingest/*`, а интерфейс `/` и `/api/v1/*` не попадали наружу).
3. Настройте HTTPS-прокси (Nginx или Caddy) для пересылки `POST /api/v1/ingest/*` на порт 443.

Соберите на сервере персональный архив `.muxzip` со своим адресом приема и Bearer-токеном:

```bash
muos-observer pack-muxzip \
  -config ./config/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out muos-observer-rg40xxh.muxzip
```

Через Docker (сохранит архив в текущий каталог):

```bash
docker run --rm --user "$(id -u):$(id -g)" \
  -v "$PWD/config:/etc/muos-observer:ro" \
  -v "$PWD:/out" \
  ghcr.io/websanya/muos-observer:1.5.1 pack-muxzip \
  -config /etc/muos-observer/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out /out/muos-observer-rg40xxh.muxzip
```

Скопируйте `muos-observer-rg40xxh.muxzip` в каталог `SD1/ARCHIVE/` или `SD2/ARCHIVE/` на карте памяти, затем на консоли откройте **Applications** и установите архив через **Archive Manager**.

> **Предупреждение о безопасности:** Внутри архива `.muxzip` зашит персональный Bearer-токен устройства. Хотя на Linux/macOS файл создается с правами `0600`, файловые системы FAT32 и exFAT на SD-картах эти права не поддерживают. **Удалите копию `.muxzip` из `ARCHIVE/` сразу после установки**, не загружайте ее в облачные резервные копии SD-карты и **никогда не прикладывайте к багрепортам**.
>
> **Замена токена при утечке без переустановки сервера:** Запишите новый 64-символьный hex-токен (`openssl rand -hex 32`) в `token_file`, перезапустите `muos-observer`, соберите новый `.muxzip` командой `pack-muxzip`, установите его через Archive Manager и удалите файл из `ARCHIVE/`.

Примеры настройки обратного прокси для Nginx и Caddy, а также ручной установки по SSH описаны в [docs/HTTPS-PUSH.ru.md](docs/HTTPS-PUSH.ru.md).

## Что измеряет muos-observer

- Встроенная база SQLite на чистом Go идемпотентно импортирует сессии из `tracker.json`. `muos-observer` сводит устаревшие префиксы каталогов вроде `FC` к `Nintendo NES - Famicom`, применяет пользовательский словарь `system_aliases` и строит карточки Wrapped 1080x1350 в SVG и PNG (NeoRetro Midnight, NeoRetro Daylight или Classic Dark) за все время, год, месяц или последние 30 дней.
- Локальный каталог обложек `artwork.local_dir` и синхронизация с RetroAchievements Web API v1 через `integrations.retroachievements` добавляют в Web UI и на карточки Wrapped бокс-арты игр, прогресс достижений и число освоенных (mastered) игр без передачи картинок с консоли.
- `muos-observer` считает системный разряд между выключением и включением через `power.off_delta`, расход в активной игре и скорость разряда в спящем режиме (`suspend-to-RAM`) в `%/ч`. Раздел **Battery Lab** (`/api/v1/battery-lab` и Web UI) классифицирует каждый офлайн-интервал (`confirmed_sleep`, `probable_sleep`, `offline_unknown`, `reboot`, `charging_interrupted`, `insufficient_data`), оценивает достоверность с учетом шага батареи 1% (`low` / `medium` / `high`), считает медиану за 7 ночей и показывает исключенные интервалы с причинами. Начиная с v1.4.0 Battery Lab также разбирает `/opt/muos/log/wake.trace`, если файл передает опциональный [скрипт HTTPS-пуша](docs/HTTPS-PUSH.ru.md), разделяя пробуждения на `kernel_s3` и `userspace` по времени residency, показывая средний ток в мА и сработавшие прерывания каждого пробуждения и отдавая метрики Prometheus `muos_wake_last_*`.
- В Supernova счетчик времени работы включает сон. Battery Lab определяет время сна по соответствующей записи ядра о S3. Обновление не пересчитывает прежние замеры.
- Строгий контракт `runtime.temperature` проверяет единицы (миллиградусы Цельсия) и физические границы SoC (`-20 C` .. `130 C`), возвращая `null` и предупреждение вместо ложных значений вроде `0.045 C` или `45000 C` на незнакомых платах.
- Опциональное автообнаружение **Home Assistant MQTT** (`sinks.mqtt`) публикует заряд, статус зарядки, температуру, присутствие, время последнего контакта, длительность текущей сессии и сохраненный ночной разряд с двухуровневой доступностью (LWT сервиса и `expire_after` на живых сенсорах); `publish_game_title: false` по умолчанию.
- Консоли без батарейки RTC загружаются с неверным временем до синхронизации по NTP. `muos-observer` отслеживает расхождение в обе стороны относительно `max_clock_skew` и переключается на монотонный `uptime`, чтобы живая консоль не давала ложных срабатываний.
- Когда консоль спит, `/metrics` опускает текущие метрики, а Zabbix отбрасывает значения `null`. На графиках видны разрывы вместо ложных падений до 0% или 0 °C.
- Названия игр, имена хостов, IP-адреса и Wi-Fi SSID никогда не попадают в лейблы Prometheus, лейблы потоков Loki или ключи обнаружения Zabbix.

## Проверенное оборудование

На Anbernic RG40XX H с Andromeda 2606 клиент работает с одной и двумя картами SD. На Supernova 2612 сборки `d6fe7afd8` с двумя картами клиент запускается из `MUOS/hook/startup/` и передает данные Web Dashboard в Observer по HTTPS. Для каждой прошивки нужен свой [вариант пакета](docs/HTTPS-PUSH.ru.md).

## Сообщения о новых версиях muOS и других консолях

Если будущая сборка muOS изменит формат `/state/*.json`, соберите обезличенные дампы бинарником из [GitHub Releases](https://github.com/websanya/muos-observer/releases/latest) или через Docker и прикрепите полученные файлы к issue:

```bash
muos-observer probe -url http://192.0.2.50 -dump-sanitized ./muos-fixtures
```

Через Docker (сохранит файлы в `./muos-fixtures` от вашего пользователя):

```bash
mkdir -p ./muos-fixtures
docker run --rm -u "$(id -u):$(id -g)" -v "$PWD/muos-fixtures:/out" \
  ghcr.io/websanya/muos-observer:1.5.1 probe -url http://192.0.2.50 -dump-sanitized /out
```

Команда использует строгий белый список полей: известные безопасные метрики сохраняют значения, приватные поля (серийный номер, MAC, имя хоста, SSID, BSSID, локальные IP, названия и пути ROM) заменяются заглушками, а любые неизвестные строковые поля будущих версий muOS заменяются на `<redacted-unknown-string>` с сохранением структуры JSON. Проверьте созданные файлы перед публикацией.

## Сборка и тестирование

Запустите проверку и сборку через Docker:

```bash
make docker-test
make docker-build
```

Или запустите проверку и сборку с локальным Go 1.26 или новее:

```bash
make vet
make test
make build
```

## Документация

- [docs/ARCHITECTURE.ru.md](docs/ARCHITECTURE.ru.md): потоки данных, конечный автомат и заметки по схеме muOS Andromeda.
- [docs/HTTPS-PUSH.ru.md](docs/HTTPS-PUSH.ru.md): настройка HTTPS-пуша за Nginx и Caddy и экспорт `wrapped_path` для изолированной Grafana.
- [dashboards/README.ru.md](dashboards/README.ru.md): дашборд Grafana для Prometheus, шаблон Zabbix 7/8 и дашборд для Zabbix и Loki.
- [CHANGELOG.ru.md](CHANGELOG.ru.md): список изменений по релизам.
- [CONTRIBUTING.ru.md](CONTRIBUTING.ru.md), [SECURITY.ru.md](SECURITY.ru.md) и [CODE_OF_CONDUCT.ru.md](CODE_OF_CONDUCT.ru.md): правила участия, политика безопасности и кодекс поведения.

## Лицензия

[MIT](LICENSE)
