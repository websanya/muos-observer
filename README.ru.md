# muos-observer

[English](README.md) | **Русский** · [Превью и документация](https://websanya.github.io/muos-observer/ru/) · [Тема NeoRetro для muOS](https://websanya.github.io/muos-neoretro/ru/)

[![CI](https://github.com/websanya/muos-observer/actions/workflows/ci.yml/badge.svg)](https://github.com/websanya/muos-observer/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/websanya/muos-observer)](https://github.com/websanya/muos-observer/releases/latest)
[![GHCR](https://img.shields.io/badge/GHCR-muos--observer-2496ED?logo=docker&logoColor=white)](https://github.com/websanya/muos-observer/pkgs/container/muos-observer)
[![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

`muos-observer` считает игровое время, строит итоговые карточки 1080x1350 (в стиле Spotify Wrapped) и собирает телеметрию батареи с портативных консолей на muOS Andromeda 2606.0 или новее. Данные лежат в локальной базе SQLite на вашем сервере. Облачные аккаунты не нужны, а на карту microSD консоли при сборе телеметрии ничего не пишется.

Посмотрите интерактивное превью и документацию на сайте [websanya.github.io/muos-observer/ru/](https://websanya.github.io/muos-observer/ru/).

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/wrapped-card-midnight.svg">
    <source media="(prefers-color-scheme: light)" srcset="docs/assets/wrapped-card-daylight.svg">
    <img src="docs/assets/wrapped-card-midnight.svg" alt="Пример карточки muOS Gaming Wrapped с обложкой и достижениями RetroAchievements" width="420">
  </picture>
</p>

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
docker run --rm -p 9477:9477 ghcr.io/websanya/muos-observer:latest demo
```

Откройте в браузере:

- `http://localhost:9477/` показывает состояние консоли и топ игр.
- `http://localhost:9477/wrapped` выводит итоговую карточку 1080x1350 с фильтрами по периодам и скачиванием PNG.
- `http://localhost:9477/metrics` отдает метрики Prometheus.

## Выберите свой стек

Включайте только нужные выходы. Один статический бинарный файл Go размером около 12 МБ (собран с `CGO_ENABLED=0`) поддерживает все режимы.

| Задача | Что нужно запустить | Готовый пресет |
| :--- | :--- | :--- |
| Только статистика игр и карточки Wrapped | Один контейнер `muos-observer` на порту 9477 | Встроенный Web UI на `/` и `/wrapped` |
| Графики для хоумлаба в Prometheus и Grafana | `muos-observer`, Prometheus и Grafana | [presets/grafana-prometheus-docker/](presets/grafana-prometheus-docker/docker-compose.yml) |
| Мониторинг в Zabbix и Loki | `muos-observer`, Zabbix Agent 2, Alloy и Loki | [presets/zabbix-alloy-systemd/](presets/zabbix-alloy-systemd/muos-observer.service) |
| Прямая отправка в Loki в Docker | `muos-observer` с выходом `loki_http` | [presets/zabbix-loki-docker/](presets/zabbix-loki-docker/docker-compose.yml) |

## Как данные уходят с консоли

Вы можете выбрать один из способов доставки или использовать оба одновременно:

1. По локальной сети `muos-observer` опрашивает встроенный Web Dashboard в muOS Andromeda по путям `/state/status.json`, `/state/detail.json` и `/state/tracker.json`. На консоль ничего ставить не нужно, а список из нескольких адресов позволяет находить устройство дома, в офисе или через VPN.
2. Для HTTPS-пуша из любой сети скрипт BusyBox [scripts/muos-push.sh](scripts/muos-push.sh) размером 5 КБ запускается из `MUOS/init/`, держит временные файлы в памяти (`/tmp`) и отправляет пакеты gzip около 1 КБ на порт 443 через любой Wi-Fi или мобильную точку доступа.

## Установка на консоль без SSH

Соберите на сервере персональный архив `.muxzip` со своим адресом приема и Bearer-токеном:

```bash
muos-observer pack-muxzip \
  -config /etc/muos-observer/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out muos-observer-rg40xxh.muxzip
```

Скопируйте `muos-observer-rg40xxh.muxzip` в каталог `/ARCHIVE` на карте памяти. На консоли откройте Applications и выберите Archive Manager, чтобы установить архив. Файл создается с правами `0600`, потому что внутри зашит токен устройства. Не передавайте этот архив посторонним.

Примеры настройки обратного прокси для Nginx и Caddy, а также ручной установки по SSH описаны в [docs/HTTPS-PUSH.ru.md](docs/HTTPS-PUSH.ru.md).

## Что измеряет muos-observer

- Встроенная база SQLite на чистом Go идемпотентно импортирует сессии из `tracker.json`. `muos-observer` сводит устаревшие префиксы каталогов вроде `FC` к `Nintendo NES - Famicom`, применяет пользовательский словарь `system_aliases` и строит карточки Wrapped 1080x1350 в SVG и PNG (NeoRetro Midnight, NeoRetro Daylight или Classic Dark) за все время, год, месяц или последние 30 дней.
- Локальный каталог обложек `artwork.local_dir` и синхронизация с RetroAchievements Web API v1 через `integrations.retroachievements` добавляют в Web UI и на карточки Wrapped бокс-арты игр, прогресс достижений и число освоенных (mastered) игр без передачи картинок с консоли.
- `muos-observer` считает системный разряд между выключением и включением через `power.off_delta`, расход в активной игре и скорость разряда в спящем режиме (`suspend-to-RAM`) в `%/ч`. При расчете разряда во сне исключаются перезагрузки, циклы зарядки и время игры в офлайне.
- Консоли без батарейки RTC загружаются с неверным временем до синхронизации по NTP. `muos-observer` отслеживает расхождение в обе стороны относительно `max_clock_skew` и переключается на монотонный `uptime`, чтобы живая консоль не давала ложных срабатываний.
- Когда консоль спит, `/metrics` опускает текущие метрики, а Zabbix отбрасывает значения `null`. На графиках видны разрывы вместо ложных падений до 0% или 0 °C.
- Названия игр, имена хостов, IP-адреса и Wi-Fi SSID никогда не попадают в лейблы Prometheus, лейблы потоков Loki или ключи обнаружения Zabbix.

## Быстрая настройка для вашей консоли

1. Просканируйте консоль в локальной сети, чтобы получить блок `identity`:
   ```bash
   muos-observer probe -url http://192.168.1.50
   ```
2. Скопируйте [configs/muos-observer.example.yaml](configs/muos-observer.example.yaml), вставьте поля `identity` и включите нужные выходы.
3. Проверьте конфигурацию:
   ```bash
   muos-observer validate -config /etc/muos-observer/config.yaml
   ```
4. Запустите контейнер. Образ distroless работает от UID `65532`, поэтому у примонтированного каталога состояния должны быть права на запись для UID `65532`:
   ```bash
   docker run -d --name muos-observer \
     -p 127.0.0.1:9477:9477 \
     -v /etc/muos-observer/config.yaml:/etc/muos-observer/config.yaml:ro \
     -v muos_state:/var/lib/muos-observer \
     ghcr.io/websanya/muos-observer:latest
   ```

## Проверенное оборудование

Мы проверили работу `muos-observer` на Anbernic RG40XX H с прошивкой muOS `2606.0_ANDROMEDA` в конфигурациях с одной и двумя картами SD, включая установку `.muxzip` через Archive Manager. Любая портативная консоль на muOS Andromeda с включенным Web Dashboard использует тот же API `/state/*.json`.

## Сообщения о новых версиях muOS и других консолях

Если будущая сборка muOS изменит формат `/state/*.json`, соберите обезличенные дампы одной командой и прикрепите полученные файлы к issue:

```bash
muos-observer probe -url http://192.168.1.50 -dump-sanitized ./muos-fixtures
```

Команда скрывает серийные номера, MAC-адреса, имена хостов, Wi-Fi SSID, локальные IP и названия ROM, но сохраняет неизвестные поля и старые префиксы ключей. Проверьте созданные файлы перед публикацией.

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
