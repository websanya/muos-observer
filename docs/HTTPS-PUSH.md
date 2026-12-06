# Anywhere Telemetry via HTTPS Push (`POST /api/v1/ingest/{device_id}`)

**English** | [Русский](HTTPS-PUSH.ru.md)

If your muOS handheld travels across home, office, hotels, or mobile hotspots, **HTTPS Push mode** lets it send telemetry from **any internet connection over port 443** without opening LAN ports, configuring router DNAT, or running 24/7 VPN/Tailscale on the handheld.

## How It Works

```text
Handheld (MUOS/init/muos-observer-push.sh)
  │  POST https://muos.example.com/api/v1/ingest/rg40xxh
  │  Authorization: Bearer <64-hex-token>
  │  Content-Encoding: gzip (~1 KB/tick)
  ▼
Reverse Proxy (Nginx / Caddy, TLS :443, POST-only + rate limit)
  │  proxy_pass → http://127.0.0.1:9477
  ▼
muos-observer (127.0.0.1:9477)
  ├─ Verifies per-device Bearer token (constant-time SHA-256)
  ├─ Enforces compressed + uncompressed size caps (anti gzip-bomb)
  ├─ Verifies device identity (serial / MAC via detail.json)
  └─ Writes Zabbix snapshot, Loki/JSONL events, and SQLite Wrapped
```

Only `POST /api/v1/ingest/{device_id}` is exposed through your reverse proxy. Read-only endpoints (`/healthz`, `/api/v1/status`, `/api/v1/wrapped`) remain strictly private on `127.0.0.1:9477`.

---

## Step 1: Generate a Per-Device Bearer Token (on your server)

```bash
sudo install -d -m 0755 /etc/muos-observer
sudo sh -c 'umask 027 && openssl rand -hex 32 > /etc/muos-observer/rg40xxh.token'
sudo chown root:muos-observer /etc/muos-observer/rg40xxh.token
sudo chmod 0640 /etc/muos-observer/rg40xxh.token
```

## Step 2: Enable `push` and `sinks.http.ingest` in `config.yaml`

```yaml
devices:
  - id: rg40xxh
    name: "Anbernic RG40XX H"
    model: rg40xx-h
    identity:
      # Run `muos-observer probe -url http://<handheld-lan-ip>` once to get these:
      serial: "0000000000000000001"
      mac: "02:00:00:00:00:01"
    web_dashboard:
      enabled: false
    push:
      enabled: true
      token_file: /etc/muos-observer/rg40xxh.token
      default_site: roaming
      freshness_limit: 180s
      # Optional: auto-label known networks by gateway IP from detail.json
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

Validate your config:

```bash
muos-observer validate -config /etc/muos-observer/config.yaml
```

## Step 3: Expose Only `POST /api/v1/ingest/*` Behind HTTPS

### Option A: Nginx

In `http {}`:

```nginx
limit_req_zone $binary_remote_addr zone=muos_ingest:5m rate=10r/m;
```

Inside your HTTPS `server {}` block (`muos.example.com`):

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

### Option B: Caddy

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

## Step 4: Install the Lightweight Push Script on muOS Andromeda

1. On your handheld, enable:
   - **Configuration -> Connectivity -> Web Services -> Web Dashboard**
   - **Configuration -> General Settings -> Advanced -> User Init Scripts**
2. **Option A (Recommended, no SSH): install via `.muxzip`**
   Generate a personalized archive on your server:
   ```bash
   muos-observer pack-muxzip \
     -config /etc/muos-observer/config.yaml \
     -device rg40xxh \
     -base-url https://muos.example.com \
     -out muos-observer-rg40xxh.muxzip
   ```
   Copy `muos-observer-rg40xxh.muxzip` into `/ARCHIVE` on your SD card, then run **Applications -> Archive Manager** on the handheld and reboot. Keep this `.muxzip` private because it contains your Bearer token.
3. **Option B (Manual SSH install):**
   Copy [`scripts/muos-push.sh`](../scripts/muos-push.sh) to `/run/muos/storage/init/muos-observer-push.sh` (`chmod +x`), create `/run/muos/storage/init/muos-observer.env` (`chmod 600`) based on [`scripts/muos-observer.env.example`](../scripts/muos-observer.env.example), and run `/run/muos/storage/init/muos-observer-push.sh`. (Using `/run/muos/storage/init/` works automatically on both single-SD and dual-SD muOS setups.)

The script self-daemonizes so boot is never delayed, stores temporary buffers strictly in `/tmp` (zero microSD writes), skips immediately when Wi-Fi is off, and sends `tracker.json` only when its hash changes.

## Optional: Serving Wrapped JSON to an Isolated Grafana Container

If your Grafana runs inside an internal Docker network without host-bridge access to `127.0.0.1:9477`, enable static atomic export in `sinks.file_snapshot`:

```yaml
sinks:
  file_snapshot:
    enabled: true
    path: /var/lib/zabbix-fleet/muos/muos.json
    wrapped_path: /var/lib/zabbix-fleet/muos/wrapped.json
    mode: "0644"
```

Mount `/var/lib/zabbix-fleet/muos` read-only into an internal nginx container (e.g., alongside Loki query proxy) and serve `wrapped.json` to Grafana Infinity without opening any host firewall ports.

## Alternative: Outbound SSH Reverse Tunnel

If you prefer not to expose an HTTPS endpoint at all, you can keep `web_dashboard.enabled: true` with `url: http://127.0.0.1:18080` and run a restricted outbound SSH reverse tunnel (`ssh -N -R 127.0.0.1:18080:127.0.0.1:80`) from the handheld to your server.
