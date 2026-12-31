# Anywhere telemetry via HTTPS push on `POST /api/v1/ingest/{device_id}`

**English** | [Русский](HTTPS-PUSH.ru.md)

When your muOS handheld travels between home, office, hotels, or mobile hotspots, HTTPS push mode sends telemetry over port 443 from any internet connection without router port forwarding, DNAT rules, or an always-on VPN or Tailscale tunnel on the handheld.

## How it works

```text
Handheld on 2606 (/run/muos/storage/init/muos-observer-push.sh)
Handheld on 2612 (/run/muos/storage/hook/startup/muos-observer-push.sh)
  |  POST https://muos.example.com/api/v1/ingest/rg40xxh
  |  Authorization: Bearer <64-hex-token>
  |  Content-Encoding: gzip, about 1 KB per tick
  v
Reverse proxy (Nginx or Caddy, TLS on port 443, POST only, rate limit)
  |  proxy_pass to http://127.0.0.1:9478
  v
muos-observer (127.0.0.1:9478 ingest, 127.0.0.1:9477 UI/API)
  |- Verifies per-device Bearer token via constant-time SHA-256
  |- Enforces compressed and uncompressed payload caps
  |- Verifies handheld serial or MAC via detail.json
  `- Writes Zabbix snapshot, Loki/JSONL events, and SQLite Wrapped
```

Only `POST /api/v1/ingest/{device_id}` is exposed through your reverse proxy. Read-only routes such as `/healthz`, `/`, `/wrapped`, `/wrapped/card.svg`, `/metrics`, and `/api/v1/*` stay bound to `127.0.0.1:9477`.

## Step 1. Generate a per-device Bearer token on your server

```bash
sudo install -d -m 0755 /etc/muos-observer
sudo sh -c 'umask 027 && openssl rand -hex 32 > /etc/muos-observer/rg40xxh.token'
sudo chown root:muos-observer /etc/muos-observer/rg40xxh.token
sudo chmod 0640 /etc/muos-observer/rg40xxh.token
```

## Step 2. Enable `push` and `sinks.http.ingest` in `config.yaml`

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
      # Recommended: isolate POST /api/v1/ingest/* on its own loopback listener
      # so your reverse proxy can never accidentally reach / or /api/v1/*.
      # 127.0.0.1:9478 fits a native host run. In Docker, set this to 0.0.0.0:9478
      # and publish -p 127.0.0.1:9478:9478 on the container so the host reverse
      # proxy can reach port 9478 while public interfaces stay closed.
      listen: 127.0.0.1:9478
```

Validate your configuration:

```bash
./muos-observer validate -config /etc/muos-observer/config.yaml
```

Extracted release binaries are not on your `PATH`, so run `./muos-observer` from the directory you extracted. If you place the binary on your `PATH`, the same command works without `./`.

## Step 3. Expose only `POST /api/v1/ingest/*` behind HTTPS

### Option A. Nginx

In `http {}`:

```nginx
limit_req_zone $binary_remote_addr zone=muos_ingest:5m rate=10r/m;
```

Inside your HTTPS `server {}` block for `muos.example.com`:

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

### Option B. Caddy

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

Both proxies above target the split ingest listener from Step 2. If you skip split ingest and run a single listener, point the proxy at `127.0.0.1:9477` instead. If Nginx or Caddy also runs in Docker on the same user-defined network, proxy to `muos-observer:9478` instead of `127.0.0.1:9478`.

## Step 4. Install the push script on muOS

On your handheld, enable both settings:

1. Open **Configuration**, select **Connectivity**, then **Web Services**, and enable **Web Dashboard**.
2. Open **Configuration**, select **General Settings**, then **Advanced**, and enable **User Init Scripts** on 2606 or **User Hook Scripts** on 2612.

On 2612, read-only Web Dashboard state remains accessible with **Authentication** enabled.

### Option A. Install with a `.muxzip` archive without SSH

> **Supernova 2612 overwrite risk.** Do not install an `init/` archive on 2612. The legacy handler moves the entire old directory and can replace unrelated startup files. Save a private copy of any existing `muos-observer.env` before reinstalling, as the archive replaces it.

Build the archive for Supernova 2612.

```bash
./muos-observer pack-muxzip \
  -target supernova \
  -config /etc/muos-observer/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out muos-observer-supernova-rg40xxh.muxzip
```

Build the archive for Andromeda 2606.

```bash
./muos-observer pack-muxzip \
  -target andromeda \
  -config /etc/muos-observer/config.yaml \
  -device rg40xxh \
  -base-url https://muos.example.com \
  -out muos-observer-andromeda-rg40xxh.muxzip
```

The 2612 archive uses `hook/startup/`. The Andromeda archive keeps the default `init/`.

On Supernova, settings live in `MUOS/hook/startup/muos-observer.env`. On Andromeda, use `MUOS/init/muos-observer.env`. After installation, reapply your settings from the backup. Keep the new token if you rotated it. If you already installed the old archive on 2612, check `hook/startup/` and restore any missing scripts from your backup.

When upgrading from 2606, save the old `muos-observer.env` privately, then remove only `muos-observer-push.sh` and `muos-observer.env` from `/run/muos/storage/init/`. Otherwise a later installation of another legacy archive can move them over the `hook/startup/` version. Check the new archive configuration before installation.

Copy `muos-observer-supernova-rg40xxh.muxzip` or `muos-observer-andromeda-rg40xxh.muxzip` into `/ARCHIVE` on your SD card, open **Applications**, run **Archive Manager** on the handheld, and reboot.

> **Security warning.** This `.muxzip` archive contains a per-device Bearer token. FAT32 and exFAT SD cards do not enforce Unix `0600` permissions. **Delete the `.muxzip` copy from `ARCHIVE/` immediately after installation**, exclude it from cloud SD backups, and **never attach it to bug reports**.
>
> **Rotating a leaked token without reinstalling the server.** Write a new 64-hex token (`openssl rand -hex 32`) into `token_file`, restart `muos-observer`, build a fresh `.muxzip` with `pack-muxzip` and the matching `-target`, install it via Archive Manager, and delete the archive from `ARCHIVE/`.

On dual-SD muOS Andromeda setups, Archive Manager extracts `init/` to `/run/muos/storage/init/` on SD2, and `muos-observer-push.sh` resolves `muos-observer.env` relative to the script's directory before falling back to `/run/muos/storage/init/` and `/mnt/mmc/MUOS/init/`.

### Option B. Manual SSH installation

On Andromeda 2606, copy [scripts/muos-push.sh](../scripts/muos-push.sh) to `/run/muos/storage/init/muos-observer-push.sh` with `chmod +x`. Create `/run/muos/storage/init/muos-observer.env` with `chmod 600` based on [scripts/muos-observer.env.example](../scripts/muos-observer.env.example), then run `/run/muos/storage/init/muos-observer-push.sh`. Placing both files in `/run/muos/storage/init/` works automatically on single-SD and dual-SD muOS setups.

The script runs as a background daemon so boot never stalls, stores temporary buffers in `/tmp` with zero microSD writes, skips ticks immediately when Wi-Fi is off, and sends `tracker.json` only when its hash changes.

On 2612, place both files in `/run/muos/storage/hook/startup/` and run the script from there. Supernova refreshes its dashboard on demand. The client signals `/run/muos/landing/active` and waits up to eight seconds for a fresh status file. If the file stays unchanged, the client skips that upload.

After a reboot or resume, check that `epoch` and `uptime` advance between uploads. HTTP 202 confirms receipt. If you see `403 identity_mismatch` after a firmware change, verify the physical handheld before correcting any changed fields under `identity`. Keep the device ID and identity checks in place to preserve the history and its association with the handheld.

## Optional. Wake trace push (kernel residency)

Starting with `v1.4.0`, the push script can also read `/opt/muos/log/wake.trace` and attach a `wake_trace` array to `POST /api/v1/ingest/{device_id}`. Set `WAKE_TRACE_PATH` in `muos-observer.env` to point at a different file; the default is `/opt/muos/log/wake.trace`.

The fragment is capped at 32 KiB, kept only under `/tmp`, JSON-escaped with `tail -n 60 | LC_ALL=C awk`, and soft-validated on the server: `parseWakeTrace` accepts `[]string` or `string`. If the request JSON is valid but `wake_trace` is missing or malformed, the server ignores the field and answers `202`. If the whole request is rejected with `400` or `413`, the script advances the wake trace hash so the same fragment is not resent; on `422` it resets that hash.

## Optional. Serve Wrapped JSON to an isolated Grafana container

If your Grafana runs inside an internal Docker network without host-bridge access to `127.0.0.1:9477`, enable static atomic export in `sinks.file_snapshot`:

```yaml
sinks:
  file_snapshot:
    enabled: true
    path: /var/lib/zabbix-fleet/muos/muos.json
    wrapped_path: /var/lib/zabbix-fleet/muos/wrapped.json
    mode: "0644"
```

Mount `/var/lib/zabbix-fleet/muos` read-only into an internal Nginx container, for example alongside a Loki query proxy, and serve `wrapped.json` to Grafana Infinity without opening any host firewall ports.

## Alternative. Outbound SSH reverse tunnel

If you prefer not to expose an HTTPS endpoint at all, leave `web_dashboard.enabled: true` with `url: http://127.0.0.1:18080` and run a restricted outbound SSH reverse tunnel using `ssh -N -R 127.0.0.1:18080:127.0.0.1:80` from the handheld to your server.
