# Телеметрия из любой сети через HTTPS-пуш по `POST /api/v1/ingest/{device_id}`

[English](HTTPS-PUSH.md) | **Русский**

Когда вы берете консоль на muOS домой, в офис, в отель или подключаете к мобильной точке доступа, режим HTTPS-пуша отправляет телеметрию по порту 443 через любое интернет-соединение. Пробрасывать порты на роутере, настраивать DNAT или держать на консоли постоянный VPN или Tailscale не нужно.

## Как это работает

```text
Консоль на 2606 (/run/muos/storage/init/muos-observer-push.sh)
Консоль на 2612 (/run/muos/storage/hook/startup/muos-observer-push.sh)
  |  POST https://muos.example.com/api/v1/ingest/rg40xxh
  |  Authorization: Bearer <64-hex-token>
  |  Content-Encoding: gzip, около 1 КБ за тик
  v
Обратный прокси (Nginx или Caddy, TLS на порту 443, только POST и лимит частоты)
  |  proxy_pass на http://127.0.0.1:9478
  v
muos-observer (127.0.0.1:9478 прием, 127.0.0.1:9477 UI и API)
  |- Проверяет Bearer-токен устройства через SHA-256 за постоянное время
  |- Ограничивает сжатый и распакованный размер тела запроса
  |- Сверяет серийный номер и MAC устройства через detail.json
  `- Обновляет снимок Zabbix, события Loki/JSONL и базу SQLite Wrapped
```

Наружу через обратный прокси открывается только `POST /api/v1/ingest/{device_id}`. Маршруты только для чтения (`/healthz`, `/`, `/wrapped`, `/wrapped/card.svg`, `/metrics` и `/api/v1/*`) остаются привязанными к `127.0.0.1:9477`.

## Шаг 1. Создайте Bearer-токен устройства на сервере

```bash
sudo install -d -m 0755 /etc/muos-observer
sudo sh -c 'umask 027 && openssl rand -hex 32 > /etc/muos-observer/rg40xxh.token'
sudo chown root:muos-observer /etc/muos-observer/rg40xxh.token
sudo chmod 0640 /etc/muos-observer/rg40xxh.token
```

## Шаг 2. Включите `push` и `sinks.http.ingest` в `config.yaml`

```yaml
devices:
  - id: rg40xxh
    name: "Anbernic RG40XX H"
    model: rg40xx-h
    identity:
      # Выполните один раз `muos-observer probe -url http://<lan-ip-консоли>` для получения этих полей:
      serial: "0000000000000000001"
      mac: "02:00:00:00:00:01"
    web_dashboard:
      enabled: false
    push:
      enabled: true
      token_file: /etc/muos-observer/rg40xxh.token
      default_site: roaming
      freshness_limit: 180s
      # Опционально: автоопределение локации по IP шлюза из detail.json
      site_by_gateway:
        "192.168.1.1": home
        "172.20.10.1": mobile-hotspot

sinks:
  http:
    enabled: true
    listen: 127.0.0.1:9477
    api:
      enabled: true
    ingest:
      enabled: true
      # Рекомендуется: вынести POST /api/v1/ingest/* на отдельный loopback-порт,
      # чтобы обратный прокси физически не имел доступа к / и /api/v1/*.
      # 127.0.0.1:9478 подходит для запуска прямо на хосте. В Docker укажите
      # 0.0.0.0:9478 и опубликуйте порт флагом -p 127.0.0.1:9478:9478, чтобы
      # обратный прокси на хосте достал 9478, а публичные интерфейсы остались закрыты.
      listen: 127.0.0.1:9478
```

Проверьте конфигурацию:

```bash
./muos-observer validate -config /etc/muos-observer/config.yaml
```

Бинарники из распакованного релиза не лежат в `PATH`, поэтому запускайте `./muos-observer` из каталога распаковки. Если бинарник лежит в `PATH`, та же команда сработает и без `./`.

## Шаг 3. Откройте только `POST /api/v1/ingest/*` за HTTPS

### Вариант A. Nginx

В блоке `http {}`:

```nginx
limit_req_zone $binary_remote_addr zone=muos_ingest:5m rate=10r/m;
```

Внутри HTTPS-блока `server {}` для домена `muos.example.com`:

```nginx
location ~ ^/api/v1/ingest/[a-zA-Z0-9_-]+$ {
    limit_except POST { deny all; }
    limit_req zone=muos_ingest burst=10 nodelay;
    client_max_body_size 1m;

    proxy_pass http://127.0.0.1:9478;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_read_timeout 10s;
    proxy_send_timeout 10s;
}
```

### Вариант B. Caddy

```caddyfile
muos.example.com {
    @ingest {
        method POST
        path_regexp ^/api/v1/ingest/[a-zA-Z0-9_-]+$
    }
    handle @ingest {
        request_body {
            max_size 1MB
        }
        reverse_proxy 127.0.0.1:9478
    }
    handle {
        respond 403
    }
}
```

Оба прокси выше указывают на отдельный слушатель приема из Шага 2. Если прием не вынесен на отдельный порт, укажите в прокси `127.0.0.1:9477`. Если Nginx или Caddy тоже запущен в Docker в той же пользовательской сети, проксируйте на `muos-observer:9478` вместо `127.0.0.1:9478`.

## Шаг 4. Установите скрипт пуша на muOS

На портативной консоли включите две настройки:

1. Откройте **Configuration**, выберите **Connectivity**, затем **Web Services** и включите **Web Dashboard**.
2. Откройте **Configuration**, выберите **General Settings**, затем **Advanced** и включите **User Init Scripts** на 2606 или **User Hook Scripts** на 2612.

На 2612 чтение состояния Web Dashboard доступно при включенной **Authentication**. Отключать ее не нужно.

### Вариант A. Установка через `.muxzip` без SSH

Это рекомендуемый способ установки.

> **Риск перезаписи на Supernova 2612.** Не устанавливайте архив `init/` на 2612. Штатный обработчик переносит все содержимое старого каталога и может заменить посторонние файлы автозапуска. Перед переустановкой сохраните приватную копию `muos-observer.env`, поскольку архив заменяет одноименный файл.

Соберите архив для Supernova 2612.

```bash
./muos-observer pack-muxzip \
  -target supernova \
  -config /etc/muos-observer/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out muos-observer-supernova-rg40xxh.muxzip
```

Соберите архив для Andromeda 2606.

```bash
./muos-observer pack-muxzip \
  -target andromeda \
  -config /etc/muos-observer/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out muos-observer-andromeda-rg40xxh.muxzip
```

Архив 2612 содержит `hook/startup/`. Архив Andromeda использует обычный `init/`.

На Supernova файл настроек находится в `MUOS/hook/startup/muos-observer.env`, на Andromeda в `MUOS/init/muos-observer.env`. После установки перенесите свои настройки из копии. Если токен менялся, сохраните новый. Если на 2612 уже установлен старый архив, проверьте содержимое `hook/startup/` и восстановите отсутствующие скрипты из резервной копии.

При переходе с 2606 сохраните прежний `muos-observer.env` в приватном месте, затем удалите из `/run/muos/storage/init/` только `muos-observer-push.sh` и `muos-observer.env`. Иначе установка другого старого архива позже может перенести их поверх версии в `hook/startup/`. Проверьте конфигурацию нового архива перед установкой.

Скопируйте `muos-observer-supernova-rg40xxh.muxzip` или `muos-observer-andromeda-rg40xxh.muxzip` в каталог `/ARCHIVE` на карте памяти, затем откройте **Applications**, запустите **Archive Manager** на консоли, установите архив и перезагрузите устройство.

> **Предупреждение о безопасности.** Архив `.muxzip` содержит персональный Bearer-токен устройства. Файловые системы FAT32 и exFAT на SD-картах не поддерживают права `0600`. **Удалите копию `.muxzip` из `ARCHIVE/` сразу после установки**, не сохраняйте ее в облачные резервные копии SD-карты и **никогда не прикладывайте к багрепортам**.
>
> **Замена токена при утечке без переустановки сервера.** Запишите новый 64-символьный hex-токен (`openssl rand -hex 32`) в `token_file`, перезапустите `muos-observer`, соберите новый `.muxzip` командой `pack-muxzip` с нужным `-target`, установите его через Archive Manager и удалите файл из `ARCHIVE/`.

На конфигурациях muOS Andromeda с двумя картами SD приложение Archive Manager распаковывает `init/` в каталог `/run/muos/storage/init/` на SD2, а `muos-observer-push.sh` сначала ищет `muos-observer.env` в каталоге самого скрипта, затем в `/run/muos/storage/init/` и `/mnt/mmc/MUOS/init/`.

### Вариант B. Ручная установка по SSH

На Andromeda 2606 скопируйте [scripts/muos-push.sh](../scripts/muos-push.sh) в `/run/muos/storage/init/muos-observer-push.sh` с правами `chmod +x`. Создайте `/run/muos/storage/init/muos-observer.env` с правами `chmod 600` на основе [scripts/muos-observer.env.example](../scripts/muos-observer.env.example) и запустите `/run/muos/storage/init/muos-observer-push.sh`. Размещение файлов в `/run/muos/storage/init/` работает без дополнительных настроек в конфигурациях с одной и двумя картами SD.

Скрипт запускается в фоне, чтобы не задерживать загрузку консоли, хранит временные буферы в `/tmp` без записей на карту microSD, сразу пропускает тик при отсутствии Wi-Fi и отправляет `tracker.json` только при изменении хеша.

На 2612 положите оба файла в `/run/muos/storage/hook/startup/` и запустите скрипт из этого каталога. Supernova обновляет данные панели по запросу. Клиент подает сигнал через `/run/muos/landing/active` и ждет свежий файл состояния до восьми секунд. Если файл не обновился, клиент пропускает отправку.

После перезагрузки или пробуждения убедитесь, что от одной отправки к другой растут `epoch` и `uptime`. Код HTTP 202 подтверждает прием пакета. Если после смены прошивки сервер отвечает `403 identity_mismatch`, сначала убедитесь, что это та же консоль. Исправьте только изменившиеся поля в `identity`. Сохраните проверки и прежний идентификатор устройства, к которому привязана история.

## Опционально. Отправка трассировки пробуждений (`wake.trace`)

Начиная с `v1.4.0` скрипт пуша может также читать `/opt/muos/log/wake.trace` и прикреплять массив `wake_trace` к `POST /api/v1/ingest/{device_id}`. Переменная `WAKE_TRACE_PATH` в `muos-observer.env` позволяет указать другой файл; по умолчанию используется `/opt/muos/log/wake.trace`.

Фрагмент ограничен 32 КиБ, хранится только в `/tmp`, экранируется для JSON командой `tail -n 60 | LC_ALL=C awk` и мягко валидируется на сервере: `parseWakeTrace` принимает `[]string` или `string`. Если JSON запроса корректен, но поле `wake_trace` отсутствует или некорректно, сервер игнорирует его и отвечает `202`. Если весь запрос отклонен с `400` или `413`, скрипт продвигает хеш трассировки, чтобы не отправлять тот же фрагмент повторно; при `422` он сбрасывает этот хеш.

## Опционально. Раздача Wrapped JSON изолированному контейнеру Grafana

Если Grafana запущена во внутренней сети Docker без доступа к `127.0.0.1:9477` хоста, включите статический атомарный экспорт в `sinks.file_snapshot`:

```yaml
sinks:
  file_snapshot:
    enabled: true
    path: /var/lib/zabbix-fleet/muos/muos.json
    wrapped_path: /var/lib/zabbix-fleet/muos/wrapped.json
    mode: "0644"
```

Примонтируйте `/var/lib/zabbix-fleet/muos` в режиме только для чтения во внутренний контейнер Nginx (например, рядом с прокси для Loki) и отдавайте `wrapped.json` плагину Grafana Infinity, не открывая порты хоста в файрволе.

## Альтернатива. Исходящий обратный SSH-туннель

Если вы не хотите открывать HTTPS-эндпоинт вообще, оставьте `web_dashboard.enabled: true` с `url: http://127.0.0.1:18080` и поднимите ограниченный обратный SSH-туннель с консоли на сервер командой `ssh -N -R 127.0.0.1:18080:127.0.0.1:80`.
