# Телеметрия из любой сети через HTTPS-пуш (`POST /api/v1/ingest/{device_id}`)

[English](HTTPS-PUSH.md) | **Русский**

Если ваша портативная консоль на muOS бывает дома, в офисе, в отелях или на мобильной точке доступа, **режим HTTPS-пуша** позволяет отправлять телеметрию через **любой интернет по порту 443** без проброса портов на роутере, настройки DNAT и постоянного VPN или Tailscale на консоли.

## Как это работает

```text
Консоль (MUOS/init/muos-observer-push.sh)
  |  POST https://muos.example.com/api/v1/ingest/rg40xxh
  |  Authorization: Bearer <64-hex-token>
  |  Content-Encoding: gzip (~1 КБ/тик)
  v
Обратный прокси (Nginx / Caddy, TLS :443, только POST + лимит частоты)
  |  proxy_pass на http://127.0.0.1:9477
  v
muos-observer (127.0.0.1:9477)
  |- Проверяет Bearer-токен устройства (SHA-256 за постоянное время)
  |- Ограничивает сжатый и распакованный размер (защита от gzip-бомб)
  |- Сверяет аппаратный ID устройства (serial / MAC из detail.json)
  `- Обновляет снимок Zabbix, события Loki/JSONL и базу SQLite Wrapped
```

Наружу через обратный прокси открывается только `POST /api/v1/ingest/{device_id}`. Все маршруты чтения (`/healthz`, `/`, `/wrapped`, `/metrics`, `/api/v1/status`, `/api/v1/wrapped`) остаются строго локальными на `127.0.0.1:9477`.

---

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
```

Проверьте конфигурацию:

```bash
muos-observer validate -config /etc/muos-observer/config.yaml
```

## Шаг 3. Откройте только `POST /api/v1/ingest/*` за HTTPS

### Вариант A. Nginx

В блоке `http {}`:

```nginx
limit_req_zone $binary_remote_addr zone=muos_ingest:5m rate=10r/m;
```

Внутри HTTPS-блока `server {}` (`muos.example.com`):

```nginx
location ~ ^/api/v1/ingest/[a-zA-Z0-9_-]+$ {
    limit_except POST { deny all; }
    limit_req zone=muos_ingest burst=10 nodelay;
    client_max_body_size 1m;

    proxy_pass http://127.0.0.1:9477;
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
        reverse_proxy 127.0.0.1:9477
    }
    handle {
        respond 403
    }
}
```

## Шаг 4. Установите легкий скрипт пуша на muOS Andromeda

1. На портативной консоли включите две опции:
   - **Configuration > Connectivity > Web Services > Web Dashboard**
   - **Configuration > General Settings > Advanced > User Init Scripts**
2. **Вариант A (рекомендуемый, без SSH): установка через `.muxzip`.**
   Соберите персональный архив на сервере:
   ```bash
   muos-observer pack-muxzip \
     -config /etc/muos-observer/config.yaml \
     -device rg40xxh \
     -base-url https://muos.example.com \
     -out muos-observer-rg40xxh.muxzip
   ```
   Скопируйте `muos-observer-rg40xxh.muxzip` в каталог `/ARCHIVE` на карте памяти, затем откройте **Applications > Archive Manager** на консоли, установите архив и перезагрузите устройство. Не публикуйте этот `.muxzip`, так как внутри хранится Bearer-токен.
3. **Вариант B (ручная установка по SSH).**
   Скопируйте [`scripts/muos-push.sh`](../scripts/muos-push.sh) в `/run/muos/storage/init/muos-observer-push.sh` (`chmod +x`), создайте `/run/muos/storage/init/muos-observer.env` (`chmod 600`) на основе [`scripts/muos-observer.env.example`](../scripts/muos-observer.env.example) и запустите `/run/muos/storage/init/muos-observer-push.sh`. Путь `/run/muos/storage/init/` автоматически работает в конфигурациях с одной и двумя картами SD.

Скрипт сам уходит в фон, чтобы не задерживать загрузку консоли, хранит временные буферы строго в `/tmp` (ноль записей на microSD), сразу пропускает тик без Wi-Fi и отправляет `tracker.json` только при изменении хеша.

## Опционально: отдача Wrapped JSON в изолированный контейнер Grafana

Если Grafana запущена во внутренней сети Docker без доступа к `127.0.0.1:9477` хоста, включите статический атомарный экспорт в `sinks.file_snapshot`:

```yaml
sinks:
  file_snapshot:
    enabled: true
    path: /var/lib/zabbix-fleet/muos/muos.json
    wrapped_path: /var/lib/zabbix-fleet/muos/wrapped.json
    mode: "0644"
```

Примонтируйте `/var/lib/zabbix-fleet/muos` в режиме только для чтения во внутренний контейнер nginx (например, рядом с прокси запросов Loki) и отдавайте `wrapped.json` плагину Grafana Infinity без открытия портов хоста в файрволе.

## Альтернатива: исходящий обратный SSH-туннель

Если вы не хотите открывать HTTPS-эндпоинт вообще, оставьте `web_dashboard.enabled: true` с адресом `url: http://127.0.0.1:18080` и поднимайте ограниченный исходящий обратный SSH-туннель (`ssh -N -R 127.0.0.1:18080:127.0.0.1:80`) с консоли на ваш сервер.
