# muos-observer

[English](README.md) | **Русский**

[![CI](https://github.com/websanya/muos-observer/actions/workflows/ci.yml/badge.svg)](https://github.com/websanya/muos-observer/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/websanya/muos-observer)](https://github.com/websanya/muos-observer/releases/latest)
[![GHCR](https://img.shields.io/badge/GHCR-muos--observer-2496ED?logo=docker&logoColor=white)](https://github.com/websanya/muos-observer/pkgs/container/muos-observer)
[![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go&logoColor=white)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

`muos-observer` отслеживает игровое время, создает карточки Gaming Wrapped и собирает телеметрию батареи с портативных консолей на muOS Andromeda версии 2606.0 или новее. Все данные остаются в локальной базе SQLite на вашем сервере, без облачных аккаунтов и без записи телеметрии на карту microSD консоли.

Посмотрите интерактивное превью и документацию на сайте [websanya.github.io/muos-observer](https://websanya.github.io/muos-observer/?lang=ru).

<p align="center">
  <img src="docs/assets/wrapped-card-demo.svg" alt="Пример карточки muOS Gaming Wrapped" width="420">
</p>

## Попробуйте за 10 секунд

Запустите встроенное демо с тестовыми данными консоли без файла конфигурации:

```bash
docker run --rm -p 9477:9477 ghcr.io/websanya/muos-observer:latest demo
```

Откройте в браузере следующие адреса:

- `http://localhost:9477/` открывает панель состояния консоли и список топ-игр.
- `http://localhost:9477/wrapped` показывает карточку Gaming Wrapped с фильтрами по периодам и загрузкой PNG.
- `http://localhost:9477/metrics` отдает метрики в формате Prometheus.

## Выберите свой стек

Включайте только те выходы, которые вам нужны. Один статический бинарный файл Go размером около 12 МБ, собранный с `CGO_ENABLED=0`, поддерживает все режимы работы.

| Задача | Что нужно запустить | Готовый пресет |
| :--- | :--- | :--- |
| Только статистика игр и карточки Wrapped | Один контейнер `muos-observer` на порту 9477 | Встроенный Web UI на `/` и `/wrapped` |
| Домашние графики в Prometheus и Grafana | `muos-observer`, Prometheus и Grafana | [presets/grafana-prometheus-docker/](presets/grafana-prometheus-docker/docker-compose.yml) |
| Мониторинг в Zabbix и Loki | `muos-observer`, Zabbix Agent 2, Alloy и Loki | [presets/zabbix-alloy-systemd/](presets/zabbix-alloy-systemd/muos-observer.service) |
| Прямая отправка в Loki в Docker | `muos-observer` с выходом `loki_http` | [presets/zabbix-loki-docker/](presets/zabbix-loki-docker/docker-compose.yml) |

## Как данные уходят с консоли

Вы можете выбрать один из способов доставки или использовать оба одновременно:

1. **Опрос по локальной сети.** `muos-observer` опрашивает встроенный Web Dashboard в muOS Andromeda по путям `/state/status.json`, `/state/detail.json` и `/state/tracker.json`. Вы ничего не устанавливаете на консоль. Поддержка нескольких адресов позволяет `muos-observer` находить консоль дома, в офисе или через VPN.
2. **HTTPS-пуш из любой сети.** Скрипт BusyBox [scripts/muos-push.sh](scripts/muos-push.sh) размером 5 КБ работает из каталога `MUOS/init/`, хранит временные файлы в оперативной памяти `/tmp` и отправляет пакеты gzip объемом около 1 КБ на порт 443 с любого Wi-Fi или мобильной точки доступа.

## Установка на консоль без SSH

Соберите персональный архив `.muxzip` на сервере с уже встроенным URL приема и Bearer-токеном:

```bash
muos-observer pack-muxzip \
  -config /etc/muos-observer/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out muos-observer-rg40xxh.muxzip
```

Скопируйте `muos-observer-rg40xxh.muxzip` в каталог `/ARCHIVE` на карте памяти. На консоли откройте Applications, затем выберите Archive Manager для установки. Команда создает архив с правами `0600`, так как внутри лежит токен вашей консоли. Не передавайте этот файл посторонним.

Примеры настройки обратного прокси для Nginx и Caddy, а также ручной установки по SSH описаны в [docs/HTTPS-PUSH.ru.md](docs/HTTPS-PUSH.ru.md).

## Что измеряет muos-observer

- **Игровое время и Gaming Wrapped.** Встроенная база SQLite на чистом Go идемпотентно импортирует сессии из `tracker.json`. Она объединяет устаревшие префиксы каталогов вроде `FC` с `Nintendo NES - Famicom`, применяет пользовательский словарь `system_aliases` и строит карточки Wrapped 1080x1350 в SVG и PNG в палитрах NeoRetro Midnight, NeoRetro Daylight или Classic Dark за все время, год, месяц или последние 30 дней.
- **Серверные обложки и RetroAchievements.** Опциональный локальный каталог обложек `artwork.local_dir` и синхронизация с RetroAchievements Web API v1 через `integrations.retroachievements` добавляют бокс-арты игр, прогресс достижений и счетчик мастерства в Web UI и на карточки Wrapped без передачи изображений с консоли.
- **Отслеживание разряда батареи.** `muos-observer` фиксирует системный разряд между выключением и включением через `power.off_delta`, расход в активной игре и скорость разряда во сне S3 в `%/ч`. Расчеты сна исключают перезагрузки, циклы зарядки и офлайн-игры.
- **Защита от сбитых часов.** Платы без батарейки RTC часто загружаются с неверным временем до синхронизации по NTP. `muos-observer` обнаруживает расхождение в обе стороны относительно `max_clock_skew` и переходит на монотонный `uptime`, чтобы работающая консоль не вызывала ложных тревог.
- **Обработка пауз во время сна.** Когда консоль спит, эндпоинт `/metrics` опускает изменчивые метрики, а Zabbix отбрасывает значения `null`. На графиках видны разрывы вместо ложных падений до 0% или 0 °C.
- **Низкая кардинальность метрик.** Названия игр, имена хостов, IP-адреса и Wi-Fi SSID никогда не попадают в лейблы Prometheus, потоки Loki или ключи обнаружения Zabbix.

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
4. Запустите контейнер. Образ distroless работает от UID `65532`, поэтому примонтированный каталог состояния должен быть открыт на запись для UID `65532`:
   ```bash
   docker run -d --name muos-observer \
     -p 127.0.0.1:9477:9477 \
     -v /etc/muos-observer/config.yaml:/etc/muos-observer/config.yaml:ro \
     -v muos_state:/var/lib/muos-observer \
     ghcr.io/websanya/muos-observer:latest
   ```

## Проверенное оборудование

Мы проверили работу `muos-observer` на Anbernic RG40XX H с прошивкой muOS `2606.0_ANDROMEDA` в конфигурациях с одной и двумя картами SD, включая установку `.muxzip` через Archive Manager. Любая портативная консоль на muOS Andromeda с включенным Web Dashboard использует тот же API `/state/*.json`.

## Репорты о новых версиях muOS и других моделях

Если будущая сборка muOS изменит формат `/state/*.json`, соберите обезличенные файлы-примеры одной командой и прикрепите их к issue:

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

- [docs/ARCHITECTURE.ru.md](docs/ARCHITECTURE.ru.md) описывает потоки данных, конечный автомат состояний и схему muOS Andromeda.
- [docs/HTTPS-PUSH.ru.md](docs/HTTPS-PUSH.ru.md) описывает настройку HTTPS-пуша за Nginx и Caddy, а также выгрузку `wrapped_path` для изолированной Grafana.
- [dashboards/README.ru.md](dashboards/README.ru.md) описывает дашборд Grafana для Prometheus, шаблон Zabbix 7 и 8 и дашборд Zabbix и Loki.
- [CHANGELOG.ru.md](CHANGELOG.ru.md) содержит историю релизов.
- [CONTRIBUTING.ru.md](CONTRIBUTING.ru.md), [SECURITY.ru.md](SECURITY.ru.md) и [CODE_OF_CONDUCT.ru.md](CODE_OF_CONDUCT.ru.md) описывают правила участия и безопасности.

## Лицензия

[MIT](LICENSE)
