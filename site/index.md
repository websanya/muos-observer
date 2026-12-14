# muos-observer: self-hosted playtime stats, summary cards, and battery tracking for muOS.

> A 12 MB Go binary or Docker container with local SQLite for muOS (MustardOS) 2606.0 Andromeda+ handhelds. Tracks unlimited playtime, syncs RetroAchievements, builds 1080x1350 Wrapped-style summary cards, and measures overnight sleep drain (%/h) with zero microSD writes.

- Canonical page: https://websanya.github.io/muos-observer/
- GitHub: https://github.com/websanya/muos-observer
- Release `v1.3.0`: https://github.com/websanya/muos-observer/releases/tag/v1.3.0
- `llms.txt`: https://websanya.github.io/muos-observer/llms.txt

## Highlights

- Summary cards, box art, and RetroAchievements (Cards + RA): Builds 1080x1350 shareable playtime cards (Wrapped style) with game covers and unlocked, beaten, and mastered progress from RetroAchievements Web API v1.
- Honest battery drain graphs (Sleep mode): Measures overnight sleep drain in %/h with reboot and charging guards. Graphs pause cleanly while the handheld sleeps instead of plunging to 0%.
- One binary, zero microSD wear (Local first): Runs as a 12 MB static Go binary or Docker container with embedded SQLite. Reads handheld state from RAM only and never writes to the SD card.

## Built for handhelds that spend most of the day asleep

Retro handhelds drop Wi-Fi every time you press power. Toggle sleep mode to see how muos-observer avoids false alerts and zero-drop charts.

- Clean chart gaps instead of 0% drops: Volatile gauges are omitted in Prometheus and discarded in Zabbix while sleeping.
- Guarded sleep drain math: Excludes reboots, charging cycles, and offline play before recording %/h sleep drain.
- Safe on boards without an RTC: Falls back to monotonic uptime when the handheld clock lags before NTP syncs.

## Start in two steps

### 1. Run muos-observer on your PC, Raspberry Pi, or NAS
Starts a temporary in-memory server with sample handheld data, procedural cover art, and RetroAchievements. No config file and no handheld needed; stop it with Ctrl+C when done.

```bash
docker run --rm -p 127.0.0.1:9477:9477 ghcr.io/websanya/muos-observer:1.3.0 demo
```

### 2. Connect your muOS handheld
At home, muos-observer polls the built-in muOS Web Dashboard over your local network. You install nothing on the handheld.

```bash
muos-observer init -url http://192.168.1.50 -out ./config/config.yaml
```

## How muos-observer compares

| Capability | muos-observer | RetroShelf | muOS Activity Tracker |
|---|---|---|---|
| Storage and account | Local SQLite on your server, no account | Hosted cloud server, account required | JSON files on handheld microSD |
| Summary cards and covers | 1080x1350 SVG/PNG, cover art, 3 themes | Web shelf and year in review | None |
| RetroAchievements | Built-in Web API v1 sync (unlocked, beaten, mastered) | Not integrated | Not tracked |
| Sleep and active battery drain | Measured in %/h with reboot and charging guards | Not tracked | Not tracked |
| Hardware telemetry (SoC, RAM, Wi-Fi) | Live metrics and history | Not tracked | Live Web Dashboard only |
| Handheld microSD writes | None; reads RAM and buffers in /tmp | Depends on client sync | Writes tracker files to SD card |
| History and multi-device rollup | Unlimited SQLite rows across all handhelds | Cloud retention, shared profile | Last 50 sessions per game, per handheld |
| Monitoring stacks and firmware | Prometheus, Grafana, Zabbix, Loki (muOS 2606.0+) | Web only (muOS, OnionOS, Knulli, ROCKNIX, Android) | Raw local JSON (stock muOS) |

## Tested hardware and compatibility

Verified live so far on Anbernic RG 40XX H running muOS 2606.0_ANDROMEDA across single-SD, dual-SD, and .muxzip Archive Manager installs.

Other muOS Andromeda 2606.0+ handhelds with Web Dashboard enabled expose the same /state/status.json, /state/detail.json, and /state/tracker.json API, though they have not been verified on live hardware yet.

## Common questions

### How is muos-observer different from RetroShelf and the built-in muOS Activity Tracker?
RetroShelf requires a hosted cloud account and focuses on game shelves without hardware telemetry, while the built-in muOS Activity Tracker keeps up to 50 sessions per game in JSON on your microSD card. muos-observer stores unlimited multi-handheld history in local SQLite, adds RetroAchievements Web API v1 sync and 1080x1350 shareable summary cards, and measures overnight sleep drain (%/h), SoC temperature, and Wi-Fi metrics via Prometheus, Grafana, Zabbix, and Loki.

### Which muOS handhelds and firmware versions are supported?
Verified live so far on an Anbernic RG 40XX H running muOS 2606.0_ANDROMEDA across single-SD, dual-SD, and .muxzip Archive Manager installs. Other muOS Andromeda 2606.0+ handhelds with Web Dashboard enabled expose the same /state/status.json, /state/detail.json, and /state/tracker.json API, though they have not been verified on live hardware yet.

### Why do standard battery charts drop to 0% during sleep, and how does muos-observer measure sleep drain?
Handhelds drop Wi-Fi while asleep, which makes standard pollers log 0% or offline alerts. muos-observer omits volatile Prometheus gauges (and discards them in Zabbix) while asleep, filters out reboots, charging cycles, and offline play, falls back to monotonic uptime on boards without an RTC, and computes true overnight drain in %/h.

### How does RetroAchievements sync work?
Add your username and Web API key under integrations.retroachievements in config.yaml. muos-observer matches played games on the server, caches unlocked, beaten, and mastered counts in SQLite, and shows them in both the Web UI and summary cards with zero extra load on the handheld.

### Does muos-observer wear down my handheld microSD card?
No. LAN pull installs nothing on the handheld. HTTPS push reads /run/muos/state in RAM and writes temporary gzip payloads only in /tmp tmpfs.

### Do I need SSH access on the handheld to set up HTTPS push?
No. Run muos-observer pack-muxzip on your server (binary from GitHub Releases or docker run --rm ghcr.io/websanya/muos-observer:1.3.0 pack-muxzip), copy the generated .muxzip to SD1/ARCHIVE/ or SD2/ARCHIVE/ on your SD card, and install the archive from Archive Manager.

### Can muos-observer track sessions while I travel without a VPN on the handheld?
Yes. HTTPS push sends 1 KB gzip payloads over port 443 to Nginx or Caddy. Offline play syncs up to 50 recent sessions per game from tracker.json on your next Wi-Fi connection.

### What permissions does the Docker container need?
Pass --user "$(id -u):$(id -g)" with a local ./state bind mount and mount the full ./config directory read-only (-v "$PWD/config:/etc/muos-observer:ro"). Keep SQLite state.db on local storage (never NFS/SMB), and pin by @sha256 digest from IMAGE_DIGEST.txt for reproducible updates.

## NeoRetro Theme for muOS

Match your handheld screen to this page with Daylight paper and Midnight plum themes.
- https://websanya.github.io/muos-neoretro/
- Author: Alexander Goncharov (`websanya`), https://websanya.ru/
