# muos-observer. Track your playtime and overnight battery drain on muOS

> Self-hosted service for your PC, Raspberry Pi, or NAS. Play history stays in local SQLite, and at home nothing is installed on your muOS handheld. Battery Lab separates confirmed sleep from unknown Wi-Fi gaps. The service also syncs RetroAchievements, exports 1080x1350 cards, and publishes Home Assistant sensors.

For muOS Andromeda 2606 and Supernova 2612 handhelds.

- Canonical page https://websanya.github.io/muos-observer/
- GitHub https://github.com/websanya/muos-observer
- Release `v1.5.1` (2026-12-29) https://github.com/websanya/muos-observer/releases/tag/v1.5.1
- `llms.txt` https://websanya.github.io/muos-observer/llms.txt
- Markdown mirror (RU) https://websanya.github.io/muos-observer/ru/index.md

## Highlights

- Confirmed sleep vs unknown gaps (Battery Lab). On Supernova, Battery Lab uses kernel sleep records to measure duration and battery drain. Wi-Fi gaps without evidence of sleep appear under excluded intervals.
- Native MQTT auto-discovery (Home Assistant). Point sinks.mqtt at your broker and sensors appear automatically. Live metrics mark unavailable while asleep, and your last sleep drain stays retained.
- Summary cards and RetroAchievements (Cards + RA). Builds 1080x1350 SVG and PNG summary cards with game covers and unlocked, beaten, and mastered counts from RetroAchievements Web API v1.

## Overnight battery drain without false 0% drops

Retro handhelds drop Wi-Fi the moment you press power. Switch between active play, offline gap, and wake-up to see how Battery Lab classifies the window.

- No 0% cliffs when Wi-Fi drops. While the handheld is unreachable, muos-observer omits live battery and temperature gauges in Prometheus and marks live MQTT sensors unavailable.
- Verdict happens after wake, not on timeout. A missing Wi-Fi ping alone never proves sleep. After reconnect, Battery Lab checks uptime, clock, charging, and offline play before recording %/h with quantization bounds.
- Works on boards without a hardware clock. When the handheld clock resets before NTP syncs, Battery Lab falls back to monotonic uptime and flags low-confidence windows.

## Start with a demo or connect your handheld

Try the throwaway Docker demo without a handheld, or set up your real device in order with init, doctor, and run.

### 1. Prepare config and start muos-observer

#### Docker (recommended)
Creates ./config and ./state, generates config.yaml from your handheld, runs live diagnostics with doctor, and starts the container on http://127.0.0.1:9477/.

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

On the same machine open http://127.0.0.1:9477/ (Web UI, /wrapped cards, /api/v1/battery-lab sleep diagnostics). For a headless Raspberry Pi or NAS, publish -p SERVER_LAN_IP:9477:9477 or tunnel with ssh -L 9477:127.0.0.1:9477 user@server. The Web UI has no login screen, so never expose port 9477 to the internet.

#### Static binary (Linux / macOS)
Download the ~7 MB archive for Linux (amd64/arm64) or macOS (arm64) from GitHub Releases. Uses the same ./config/config.yaml path in every step.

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

Binds 127.0.0.1:9477 by default. Stop any running demo container on port 9477 before starting your real instance.

#### Try demo (no handheld)
Starts a temporary in-memory server with sample handheld data, procedural cover art, Battery Lab history, and RetroAchievements. Stop it with Ctrl+C when done.

```bash
docker run --rm -p 127.0.0.1:9477:9477 \
  ghcr.io/websanya/muos-observer:1.5.1 demo
```

Visit http://127.0.0.1:9477/ (Web UI), /wrapped (summary cards), and /metrics (Prometheus).

### 2. Choose how your handheld connects

#### Home Wi-Fi (nothing on handheld)
At home, muos-observer polls the built-in muOS Web Dashboard over your local network. You install nothing on the handheld and nothing writes to its microSD card.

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

No SSH and no background scripts on the handheld. Works across single-SD and dual-SD setups.

#### Travel HTTPS push (.muxzip)
On trips and hotel Wi-Fi without VPN, your handheld pushes small 1 KB gzip payloads over HTTPS port 443 through Nginx or Caddy. Install once via muOS Archive Manager.

The .muxzip archive contains your handheld Bearer token, and FAT/exFAT SD cards do not enforce Unix 0600 permissions. Delete the archive from ARCHIVE/ right after installing and never attach it to bug reports. If it leaks, rotate token_file, restart muos-observer, and install a new archive.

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

Replace https://muos.example.com with your own server URL. Each .muxzip contains your Bearer token, so delete the copy from ARCHIVE/ before rebooting.

## Home Assistant, Prometheus, Grafana, Zabbix, or Loki

Copy ready-to-use YAML snippets and Compose presets. The built-in Web UI works on its own without any of these.

### Home Assistant (MQTT)
If you already run an MQTT broker, enable sinks.mqtt. With MQTT discovery on, Home Assistant adds battery, sleep drain, online status, and temperature sensors automatically.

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

### Prometheus and Grafana
Scrape hardware, battery, storage, and playtime gauges from /metrics while the Grafana Infinity plugin reads /api/v1/wrapped for game leaderboards.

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

### Zabbix and Loki
Export atomic muos.json fleet snapshots for Zabbix 7 and 8 alongside logrotate-safe JSONL events tailed by Grafana Alloy into Loki.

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

### Split ingest and Direct Loki
Bind sinks.http.ingest.listen to a separate port behind Nginx or Caddy so only POST /api/v1/ingest/{device_id} is reachable externally while your dashboard stays LAN-only.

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

## How muos-observer compares

| Capability | muos-observer | RetroShelf | muOS built-in tracker alone |
|---|---|---|---|
| Storage and account | Local SQLite on your server, no account | Hosted cloud server, account required | JSON files on handheld microSD |
| Summary cards and covers | 1080x1350 SVG/PNG, cover art, 3 themes | Web shelf and year in review | None |
| RetroAchievements | Optional Web API v1 sync (unlocked, beaten, mastered) | Not integrated | Not tracked |
| Sleep and active battery drain | Battery Lab sleep classes + bounds, active play %/h | Not tracked | Not tracked |
| Hardware telemetry (SoC, RAM, Wi-Fi) | Live metrics and SQLite history | Not tracked | Live Web Dashboard only |
| Handheld microSD writes | LAN polling adds no SD writes; HTTPS push buffers in /tmp | Depends on client sync | Writes tracker files to SD card |
| History and multi-device rollup | Unlimited SQLite rows across all handhelds | Cloud retention, shared profile | Recent sessions per game, per handheld |
| Integrations and firmware | Home Assistant (MQTT), Prometheus, Grafana, Zabbix, Loki (muOS 2606 and 2612) | Web only (muOS, OnionOS, Knulli, ROCKNIX, Android) | Raw local JSON (stock muOS) |

## Tested hardware and scope

Verified on Anbernic RG40XX H with Andromeda 2606 (1 or 2 SD cards) and Supernova 2612 (2 SD cards, HTTPS push via hook/startup/).

Enable Web Dashboard on the handheld. Other muOS 2606 and 2612 handhelds are expected to work but have not been tested on hardware yet.

### What muos-observer doesn't do
It isn't a cloud service, doesn't sync saves or ROMs, and doesn't ship built-in user login for the web UI (keep port 9477 on loopback or your private LAN, and isolate public push on sinks.http.ingest.listen).

## Under the hood, how handheld edge cases are handled

- Each session counts once (SQLite). Sessions from tracker.json insert by (device_id, game_key, start_at). Repeated pulls and travel pushes never double-count your playtime.
- Legacy system folders stay merged (Folders). Pre-Andromeda prefixes like FC and SFC map to full Andromeda system names automatically. Custom system_aliases override any rule.
- Short Wi-Fi drops don't split runs (150s grace). When signal drops, live status flips off right away while the active session stays open in SQLite for 150 seconds.
- Reused DHCP IPs can't poison state (Identity). Every startup, restart, and site switch verifies serial, MAC, hostname, or device fields from detail.json. Foreign hosts on a reused DHCP IP are rejected before writing telemetry.
- Bounded metric cardinality (Labels). Game titles, hostnames, LAN IPs, and Wi-Fi SSIDs stay in SQLite and never enter Prometheus, Loki, or Zabbix labels.
- Strict allowlist fixture dumps (Bug reports). probe -dump-sanitized writes status.json, detail.json, and tracker.json through a strict allowlist that keeps only safe telemetry fields and scrubs serials, MACs, IPs, SSIDs, and ROM titles.

## Common questions

### How is muos-observer different from RetroShelf and the built-in muOS Activity Tracker?
RetroShelf is a hosted cloud service with an account and no hardware telemetry, while the built-in muOS Activity Tracker stores recent sessions per game in JSON on your microSD card. muos-observer keeps unlimited multi-handheld history in local SQLite, adds Battery Lab overnight sleep diagnostics, RetroAchievements sync, 1080x1350 summary cards, and native Home Assistant (MQTT), Prometheus, Grafana, Zabbix, and Loki outputs.

### Which muOS handhelds and firmware versions work?
Tested on Anbernic RG40XX H with Andromeda 2606 (1 or 2 SD cards) and Supernova 2612 (2 SD cards, HTTPS push from hook/startup/). Other muOS 2606 and 2612 handhelds with Web Dashboard enabled are expected to work, though they are untested on hardware so far.

### How does Battery Lab tell real sleep apart from a Wi-Fi drop or reboot?
While the handheld is unreachable, muos-observer omits live battery gauges so charts never drop to 0%, and it doesn't call the gap sleep until the handheld reconnects. On wake, Battery Lab checks monotonic uptime, clock sanity, charging events, and offline play sessions, then tags the gap as confirmed_sleep, probable_sleep, offline_unknown, reboot, charging_interrupted, or insufficient_data with quantization bounds.

### Does it work with Home Assistant without Prometheus or Grafana?
Yes. Enable sinks.mqtt in config.yaml and point it at your MQTT broker. With MQTT discovery enabled, Home Assistant creates battery, sleep drain, temperature, and online sensors automatically, with no extra exporter or database required.

### How does RetroAchievements sync work?
Add your username and Web API key under integrations.retroachievements in config.yaml. muos-observer matches played games on your server, caches unlocked, beaten, and mastered counts in SQLite, and displays them in the Web UI and summary cards without adding load to the handheld.

### Does muos-observer wear down my handheld microSD card?
LAN polling installs nothing on the handheld and doesn't write to the SD card. Travel HTTPS push installs one small script once via Archive Manager, reads /run/muos/state in RAM, and buffers temporary payloads only in /tmp (tmpfs).

### Do I need SSH access on the handheld to set up travel HTTPS push?
No. Run pack-muxzip on your server and pass -target supernova on 2612, because the default init/ archives can overwrite other startup files on Supernova. Enable Web Dashboard and Configuration -> General Settings -> Advanced -> User Hook Scripts on 2612 (User Init Scripts on 2606), install via Archive Manager, and delete the archive right away because it contains your token.

### What permissions does the Docker container need?
Create ./config and ./state first, pass --user "$(id -u):$(id -g)", mount ./state read-write on local storage (never NFS or SMB), and mount ./config read-only at /etc/muos-observer:ro. Pin releases by @sha256 digest from IMAGE_DIGEST.txt for reproducible updates.

## NeoRetro Theme for muOS

Dark and light themes for all 5 muOS resolutions that share the same Daylight paper and Midnight plum palettes as this dashboard.
- https://websanya.github.io/muos-neoretro/
- Author Alexander Goncharov (`websanya`), https://websanya.ru/
