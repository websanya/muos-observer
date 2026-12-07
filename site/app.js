/* ==========================================================================
   muos-observer GitHub Pages Interactive Client
   Zero dependencies, pure static JS
   ========================================================================== */

(function () {
  "use strict";

  // Centralized links (synced with https://websanya.github.io/muos-neoretro/).
  const ECOSYSTEM_LINKS = {
    neoretroUrl: "https://websanya.github.io/muos-neoretro/",
    repoUrl: "https://github.com/websanya/muos-observer",
    releaseUrl: "https://github.com/websanya/muos-observer/releases/tag/v1.2.1",
    docsArchUrl: "https://github.com/websanya/muos-observer/blob/main/docs/ARCHITECTURE.md",
    docsPushUrl: "https://github.com/websanya/muos-observer/blob/main/docs/HTTPS-PUSH.md",
    docsDashboardsUrl: "https://github.com/websanya/muos-observer/blob/main/dashboards/README.md",
    licenseUrl: "https://github.com/websanya/muos-observer/blob/main/LICENSE"
  };

  const LOCALIZED_DOC_LINKS = {
    en: {
      docsArchUrl: "https://github.com/websanya/muos-observer/blob/main/docs/ARCHITECTURE.md",
      docsPushUrl: "https://github.com/websanya/muos-observer/blob/main/docs/HTTPS-PUSH.md",
      docsDashboardsUrl: "https://github.com/websanya/muos-observer/blob/main/dashboards/README.md"
    },
    ru: {
      docsArchUrl: "https://github.com/websanya/muos-observer/blob/main/docs/ARCHITECTURE.ru.md",
      docsPushUrl: "https://github.com/websanya/muos-observer/blob/main/docs/HTTPS-PUSH.ru.md",
      docsDashboardsUrl: "https://github.com/websanya/muos-observer/blob/main/dashboards/README.ru.md"
    }
  };

  // Exact SVG card palettes matching internal/sink/httpserver/web.go in muos-observer v1.2.1.
  const CARD_PALETTES = {
    daylight: {
      bg0: "#f4ede0", bg1: "#efe6d6", bg2: "#e9dfd0",
      hasHardShadow: true, hardShadowFill: "#272038",
      cardFill: "#fffdf7", cardOpacity: "1",
      cardStroke: "#272038", cardStrokeW: "4", cardRx: 28,
      bar0: "#e64d56", bar1: "#2d68d8", bar2: "#28a89a",
      brandAccent: "#e64d56",
      periodFill: "#272038", periodStroke: "#272038", periodInk: "#fff7e8",
      deviceInk: "#6a607a", heroInk: "#1f1930", mutedInk: "#6a607a",
      tileFill: "#ede3d1", tileOpacity: "1", tileStroke: "#272038", tileStrokeW: "2.5",
      longestInk: "#1f8a7d",
      topFill: "#fdf1ee", topOpacity: "1", topStroke: "#272038", topStrokeW: "3",
      topLabelInk: "#e64d56", topMetaInk: "#4f4661",
      trackFill: "#e9dfd0",
      sysNameInk: "#1f1930", sysHrsInk: "#272038",
      sysBarColors: ["#e64d56", "#2d68d8", "#28a89a"],
      stripFill: "#ede3d1", stripOpacity: "1",
      drainInk: "#9a6200", suspendsInk: "#2d68d8", siteInk: "#1f8a7d",
      raFill: "#ede3d1", raStroke: "#272038", raInk: "#1f1930", raLabelInk: "#e64d56",
      footerInk: "#6a607a"
    },
    midnight: {
      bg0: "#141122", bg1: "#120f1f", bg2: "#0f0d1b",
      hasHardShadow: false, hardShadowFill: "",
      cardFill: "#201b36", cardOpacity: "0.96",
      cardStroke: "#41386b", cardStrokeW: "2.5", cardRx: 28,
      bar0: "#ff5c82", bar1: "#4de2d8", bar2: "#ffd24d",
      brandAccent: "#ff5c82",
      periodFill: "#0c0918", periodStroke: "#41386b", periodInk: "#f6f1e6",
      deviceInk: "#a49bc4", heroInk: "#f6f1e6", mutedInk: "#a49bc4",
      tileFill: "#2a2447", tileOpacity: "0.95", tileStroke: "#41386b", tileStrokeW: "1.5",
      longestInk: "#4de2d8",
      topFill: "#2a2447", topOpacity: "0.98", topStroke: "#ff5c82", topStrokeW: "2",
      topLabelInk: "#ff5c82", topMetaInk: "#d5cee8",
      trackFill: "#141122",
      sysNameInk: "#f6f1e6", sysHrsInk: "#d5cee8",
      sysBarColors: ["#ff5c82", "#4de2d8", "#ffd24d"],
      stripFill: "#2a2447", stripOpacity: "0.95",
      drainInk: "#ffd24d", suspendsInk: "#ff5c82", siteInk: "#4de2d8",
      raFill: "#2a2447", raStroke: "#4de2d8", raInk: "#f6f1e6", raLabelInk: "#ffd24d",
      footerInk: "#a49bc4"
    },
    default: {
      bg0: "#0b1020", bg1: "#111827", bg2: "#1a1230",
      hasHardShadow: false, hardShadowFill: "",
      cardFill: "#0f172a", cardOpacity: "0.72",
      cardStroke: "#334155", cardStrokeW: "2", cardRx: 36,
      bar0: "#38bdf8", bar1: "#4ade80", bar2: "#c084fc",
      brandAccent: "#38bdf8",
      periodFill: "#1e293b", periodStroke: "#475569", periodInk: "#e2e8f0",
      deviceInk: "#94a3b8", heroInk: "#f8fafc", mutedInk: "#94a3b8",
      tileFill: "#1e293b", tileOpacity: "0.8", tileStroke: "none", tileStrokeW: "0",
      longestInk: "#4ade80",
      topFill: "#172554", topOpacity: "0.65", topStroke: "#38bdf8", topStrokeW: "1.5",
      topLabelInk: "#38bdf8", topMetaInk: "#cbd5e1",
      trackFill: "#1e293b",
      sysNameInk: "#e2e8f0", sysHrsInk: "#cbd5e1",
      sysBarColors: ["#58a6ff", "#3fb950", "#d2a8ff"],
      stripFill: "#1e293b", stripOpacity: "0.72",
      drainInk: "#fb923c", suspendsInk: "#c084fc", siteInk: "#38bdf8",
      raFill: "#1e293b", raStroke: "#38bdf8", raInk: "#f8fafc", raLabelInk: "#fbbf24",
      footerInk: "#64748b"
    }
  };

  // Literal canonical system strings match muOS Andromeda tracker.json and cmd/muos-observer/demo.go.
  const WRAPPED_DATA = {
    rg40xxh: {
      all: {
        deviceLabel: "Anbernic RG40XX H",
        periodLabel: "ALL TIME",
        totalHours: "38.6h",
        totalTitles: 6,
        totalRuns: 50,
        runsLabel: "LAUNCHES",
        longestLabel: "1h 42m",
        raProgress: "123 / 212",
        raSubline: "1 mastered  |  2 beaten",
        topGameName: "Metroid Fusion",
        topGameFontSize: 36,
        topGameMeta: "Nintendo Game Boy Advance  |  18h 0m  |  18 runs",
        topGameRALabel: "BEATEN 48/56 RA",
        topGameArt: { shell: "#2d68d8", bg: "#172554", stripe: "#4de2d8", badge: "GBA" },
        systems: [
          { rank: 1, name: "Nintendo Game Boy Advance", hours: "18h 0m", barW: 860 },
          { rank: 2, name: "Nintendo SNES - SFC", hours: "13h 0m", barW: 621 },
          { rank: 3, name: "Sony PlayStation", hours: "7h 0m", barW: 334 }
        ],
        sleepDrain: "0.41%/h",
        suspends: 12,
        favoriteSite: "home",
        sessionHistoryOnly: false
      },
      year: {
        deviceLabel: "Anbernic RG40XX H",
        periodLabel: "2026",
        totalHours: "29.4h",
        totalTitles: 5,
        totalRuns: 38,
        runsLabel: "SESSIONS",
        longestLabel: "1h 42m",
        raProgress: "105 / 184",
        raSubline: "1 mastered  |  2 beaten",
        topGameName: "Metroid Fusion",
        topGameFontSize: 36,
        topGameMeta: "Nintendo Game Boy Advance  |  14h 10m  |  14 runs",
        topGameRALabel: "BEATEN 48/56 RA",
        topGameArt: { shell: "#2d68d8", bg: "#172554", stripe: "#4de2d8", badge: "GBA" },
        systems: [
          { rank: 1, name: "Nintendo Game Boy Advance", hours: "14h 10m", barW: 860 },
          { rank: 2, name: "Nintendo SNES - SFC", hours: "9h 50m", barW: 597 },
          { rank: 3, name: "Sony PlayStation", hours: "5h 0m", barW: 304 }
        ],
        sleepDrain: "0.41%/h",
        suspends: 9,
        favoriteSite: "home",
        sessionHistoryOnly: true
      },
      "30d": {
        deviceLabel: "Anbernic RG40XX H",
        periodLabel: "LAST 30 DAYS",
        totalHours: "11.5h",
        totalTitles: 4,
        totalRuns: 16,
        runsLabel: "SESSIONS",
        longestLabel: "1h 30m",
        raProgress: "86 / 146",
        raSubline: "1 mastered  |  1 beaten",
        topGameName: "Chrono Trigger",
        topGameFontSize: 36,
        topGameMeta: "Nintendo SNES - SFC  |  5h 20m  |  6 runs",
        topGameRALabel: "RA 38/62",
        topGameArt: { shell: "#7c3aed", bg: "#2e1065", stripe: "#ffd24d", badge: "SFC" },
        systems: [
          { rank: 1, name: "Nintendo SNES - SFC", hours: "5h 20m", barW: 860 },
          { rank: 2, name: "Nintendo Game Boy Advance", hours: "4h 10m", barW: 672 },
          { rank: 3, name: "Sony PlayStation", hours: "2h 0m", barW: 323 }
        ],
        sleepDrain: "0.39%/h",
        suspends: 5,
        favoriteSite: "home",
        sessionHistoryOnly: true
      }
    },
    rg35xxsp: {
      all: {
        deviceLabel: "Anbernic RG35XX SP",
        periodLabel: "ALL TIME",
        totalHours: "24.4h",
        totalTitles: 7,
        totalRuns: 44,
        runsLabel: "LAUNCHES",
        longestLabel: "1h 12m",
        raProgress: "74 / 138",
        raSubline: "1 mastered  |  1 beaten",
        topGameName: "Battletoads",
        topGameFontSize: 36,
        topGameMeta: "Nintendo NES - Famicom  |  9h 20m  |  19 runs",
        topGameRALabel: "MASTERED 32/32",
        topGameArt: { shell: "#e64d56", bg: "#450a0a", stripe: "#ffd24d", badge: "NES" },
        systems: [
          { rank: 1, name: "Nintendo NES - Famicom", hours: "9h 20m", barW: 860 },
          { rank: 2, name: "Nintendo SNES - SFC", hours: "8h 40m", barW: 798 },
          { rank: 3, name: "Nintendo Game Boy Advance", hours: "6h 24m", barW: 590 }
        ],
        sleepDrain: "0.34%/h",
        suspends: 28,
        favoriteSite: "roaming",
        sessionHistoryOnly: false
      },
      year: {
        deviceLabel: "Anbernic RG35XX SP",
        periodLabel: "2026",
        totalHours: "18.2h",
        totalTitles: 6,
        totalRuns: 31,
        runsLabel: "SESSIONS",
        longestLabel: "1h 12m",
        raProgress: "62 / 118",
        raSubline: "1 mastered  |  1 beaten",
        topGameName: "Battletoads",
        topGameFontSize: 36,
        topGameMeta: "Nintendo NES - Famicom  |  7h 30m  |  15 runs",
        topGameRALabel: "MASTERED 32/32",
        topGameArt: { shell: "#e64d56", bg: "#450a0a", stripe: "#ffd24d", badge: "NES" },
        systems: [
          { rank: 1, name: "Nintendo NES - Famicom", hours: "7h 30m", barW: 860 },
          { rank: 2, name: "Nintendo SNES - SFC", hours: "6h 12m", barW: 711 },
          { rank: 3, name: "Nintendo Game Boy Advance", hours: "4h 30m", barW: 516 }
        ],
        sleepDrain: "0.34%/h",
        suspends: 21,
        favoriteSite: "roaming",
        sessionHistoryOnly: true
      },
      "30d": {
        deviceLabel: "Anbernic RG35XX SP",
        periodLabel: "LAST 30 DAYS",
        totalHours: "7.8h",
        totalTitles: 4,
        totalRuns: 14,
        runsLabel: "SESSIONS",
        longestLabel: "54m",
        raProgress: "45 / 88",
        raSubline: "1 mastered  |  0 beaten",
        topGameName: "Battletoads",
        topGameFontSize: 36,
        topGameMeta: "Nintendo NES - Famicom  |  3h 40m  |  8 runs",
        topGameRALabel: "MASTERED 32/32",
        topGameArt: { shell: "#e64d56", bg: "#450a0a", stripe: "#ffd24d", badge: "NES" },
        systems: [
          { rank: 1, name: "Nintendo NES - Famicom", hours: "3h 40m", barW: 860 },
          { rank: 2, name: "Nintendo Game Boy Advance", hours: "2h 30m", barW: 586 },
          { rank: 3, name: "Nintendo SNES - SFC", hours: "1h 38m", barW: 383 }
        ],
        sleepDrain: "0.32%/h",
        suspends: 11,
        favoriteSite: "roaming",
        sessionHistoryOnly: true
      }
    },
    all: {
      all: {
        deviceLabel: "ALL HANDHELDS",
        periodLabel: "ALL TIME",
        totalHours: "63.0h",
        totalTitles: 13,
        totalRuns: 94,
        runsLabel: "LAUNCHES",
        longestLabel: "1h 42m",
        raProgress: "197 / 350",
        raSubline: "2 mastered  |  3 beaten",
        topGameName: "Metroid Fusion",
        topGameFontSize: 36,
        topGameMeta: "Nintendo Game Boy Advance  |  18h 0m  |  18 runs",
        topGameRALabel: "BEATEN 48/56 RA",
        topGameArt: { shell: "#2d68d8", bg: "#172554", stripe: "#4de2d8", badge: "GBA" },
        systems: [
          { rank: 1, name: "Nintendo Game Boy Advance", hours: "24h 24m", barW: 860 },
          { rank: 2, name: "Nintendo SNES - SFC", hours: "21h 40m", barW: 764 },
          { rank: 3, name: "Nintendo NES - Famicom", hours: "9h 56m", barW: 350 }
        ],
        sleepDrain: "0.37%/h",
        suspends: 40,
        favoriteSite: "home",
        sessionHistoryOnly: false
      },
      year: {
        deviceLabel: "ALL HANDHELDS",
        periodLabel: "2026",
        totalHours: "47.6h",
        totalTitles: 11,
        totalRuns: 69,
        runsLabel: "SESSIONS",
        longestLabel: "1h 42m",
        raProgress: "167 / 302",
        raSubline: "2 mastered  |  3 beaten",
        topGameName: "Metroid Fusion",
        topGameFontSize: 36,
        topGameMeta: "Nintendo Game Boy Advance  |  14h 10m  |  14 runs",
        topGameRALabel: "BEATEN 48/56 RA",
        topGameArt: { shell: "#2d68d8", bg: "#172554", stripe: "#4de2d8", badge: "GBA" },
        systems: [
          { rank: 1, name: "Nintendo Game Boy Advance", hours: "18h 40m", barW: 860 },
          { rank: 2, name: "Nintendo SNES - SFC", hours: "16h 2m", barW: 739 },
          { rank: 3, name: "Nintendo NES - Famicom", hours: "7h 54m", barW: 364 }
        ],
        sleepDrain: "0.37%/h",
        suspends: 30,
        favoriteSite: "home",
        sessionHistoryOnly: true
      },
      "30d": {
        deviceLabel: "ALL HANDHELDS",
        periodLabel: "LAST 30 DAYS",
        totalHours: "19.3h",
        totalTitles: 8,
        totalRuns: 30,
        runsLabel: "SESSIONS",
        longestLabel: "1h 30m",
        raProgress: "131 / 234",
        raSubline: "2 mastered  |  1 beaten",
        topGameName: "Chrono Trigger",
        topGameFontSize: 36,
        topGameMeta: "Nintendo SNES - SFC  |  5h 20m  |  6 runs",
        topGameRALabel: "RA 38/62",
        topGameArt: { shell: "#7c3aed", bg: "#2e1065", stripe: "#ffd24d", badge: "SFC" },
        systems: [
          { rank: 1, name: "Nintendo SNES - SFC", hours: "6h 58m", barW: 860 },
          { rank: 2, name: "Nintendo Game Boy Advance", hours: "6h 40m", barW: 823 },
          { rank: 3, name: "Nintendo NES - Famicom", hours: "3h 40m", barW: 453 }
        ],
        sleepDrain: "0.35%/h",
        suspends: 16,
        favoriteSite: "home",
        sessionHistoryOnly: true
      }
    }
  };

  const PROMETHEUS_SAMPLES = {
    awake: [
      { text: "muos_observer_up 1", cls: "" },
      { text: 'muos_observer_info{version="1.2.1"} 1', cls: "" },
      { text: 'muos_device_online{device="rg40xxh",model="rg40xx-h"} 1', cls: "" },
      { text: 'muos_device_valid{device="rg40xxh",model="rg40xx-h"} 1', cls: "" },
      { text: 'muos_device_source_clock_valid{device="rg40xxh",model="rg40xx-h"} 1', cls: "" },
      { text: 'muos_device_last_seen_timestamp_seconds{device="rg40xxh"} 1796376786', cls: "" },
      { text: 'muos_device_site_info{device="rg40xxh",site="home"} 1', cls: "" },
      { text: 'muos_device_playing{device="rg40xxh"} 1', cls: "prom-volatile" },
      { text: 'muos_battery_percent{device="rg40xxh"} 84', cls: "prom-volatile" },
      { text: 'muos_battery_charging{device="rg40xxh"} 0', cls: "prom-volatile" },
      { text: 'muos_runtime_cpu_temp_celsius{device="rg40xxh"} 49.8', cls: "prom-volatile" },
      { text: 'muos_network_wifi_signal_dbm{device="rg40xxh"} -42', cls: "prom-volatile" },
      { text: 'muos_analytics_sleep_drain_rate_pct_per_hour{device="rg40xxh"} 0.41', cls: "prom-volatile" }
    ],
    sleeping: [
      { text: "muos_observer_up 1", cls: "" },
      { text: 'muos_observer_info{version="1.2.1"} 1', cls: "" },
      { text: 'muos_device_online{device="rg40xxh",model="rg40xx-h"} 0', cls: "" },
      { text: 'muos_device_valid{device="rg40xxh",model="rg40xx-h"} 0', cls: "" },
      { text: 'muos_device_source_clock_valid{device="rg40xxh",model="rg40xx-h"} 1', cls: "" },
      { text: 'muos_device_last_seen_timestamp_seconds{device="rg40xxh"} 1796376786', cls: "" },
      { text: 'muos_device_site_info{device="rg40xxh",site="home"} 1', cls: "" },
      { text: 'muos_device_error_info{device="rg40xxh",error_class="offline_timeout"} 1', cls: "prom-error" }
    ]
  };

  const CODE_SNIPPETS = {
    heroDemo: "docker run --rm -p 9477:9477 ghcr.io/websanya/muos-observer:latest demo",
    packMuxzip:
      "muos-observer pack-muxzip \\\n" +
      "  -config /etc/muos-observer/config.yaml \\\n" +
      "  -device rg40xxh \\\n" +
      "  -base-url https://muos.example.com \\\n" +
      "  -out muos-observer-rg40xxh.muxzip",
    probeDump: "muos-observer probe -url http://192.168.1.50 -dump-sanitized ./muos-fixtures",
    stackWebui:
      "docker run -d --name muos-observer \\\n" +
      "  -p 127.0.0.1:9477:9477 \\\n" +
      "  -v /etc/muos-observer/config.yaml:/etc/muos-observer/config.yaml:ro \\\n" +
      "  -v muos_state:/var/lib/muos-observer \\\n" +
      "  ghcr.io/websanya/muos-observer:latest",
    stackPrometheus:
      "sinks:\n" +
      "  http:\n" +
      "    enabled: true\n" +
      "    listen: 0.0.0.0:9477\n" +
      "    api:\n" +
      "      enabled: true\n" +
      "    metrics:\n" +
      "      enabled: true\n\n" +
      "# Start full Compose stack:\n" +
      "docker compose -f presets/grafana-prometheus-docker/docker-compose.yml up -d",
    stackZabbix:
      "sinks:\n" +
      "  file_snapshot:\n" +
      "    enabled: true\n" +
      "    path: /var/lib/zabbix-fleet/muos.json\n" +
      '    mode: "0644"\n' +
      "  jsonl_events:\n" +
      "    enabled: true\n" +
      "    path: /var/log/muos-observer/events.jsonl\n" +
      '    mode: "0640"',
    stackPushLoki:
      "devices:\n" +
      "  - id: rg40xxh\n" +
      "    push:\n" +
      "      enabled: true\n" +
      "      token_file: /etc/muos-observer/rg40xxh.token\n" +
      "      site_by_gateway:\n" +
      '        "192.168.1.1": home\n' +
      "sinks:\n" +
      "  http:\n" +
      "    enabled: true\n" +
      "    ingest:\n" +
      "      enabled: true\n" +
      "  loki_http:\n" +
      "    enabled: true\n" +
      "    url: http://127.0.0.1:3100/loki/api/v1/push"
  };

  const STACK_SNIPPET_MAP = {
    webui: "stackWebui",
    prometheus: "stackPrometheus",
    zabbix: "stackZabbix",
    pushloki: "stackPushLoki"
  };

  const VOLATILE_SLEEP_FIELDS = new Set(["battery", "socTemp", "wifi", "uptime"]);

  const COPY = {
    en: {
      meta: {
        title: "muos-observer | Self-hosted Gaming Wrapped and battery telemetry for muOS Andromeda",
        description: "Self-hosted playtime tracker, 1080x1350 Gaming Wrapped card generator, and S3 sleep battery telemetry for retro handhelds running muOS Andromeda."
      },
      ecosystemStrip: {
        label: "Companion theme",
        linkText: "NeoRetro Theme for muOS",
        releaseBadge: "v1.2.1",
        licenseBadge: "MIT License",
        privacyBadge: "Zero cloud"
      },
      nav: {
        links: {
          wrapped: "Wrapped Demo",
          sleep: "Sleep Telemetry",
          stacks: "Stacks",
          compare: "Compare"
        },
        themeLabel: "Theme",
        themeOptions: {
          system: "System",
          light: "Light",
          dark: "Dark"
        },
        langOptions: {
          en: "EN",
          ru: "RU"
        },
        githubLabel: "GitHub"
      },
      hero: {
        kicker: "muOS Andromeda 2606.0+, static Go binary",
        headline: "Track every hour you play and every percent your battery loses in S3 sleep.",
        subhead: "muos-observer collects playtime, S3 sleep drain, and device telemetry from your muOS handheld into local SQLite, then builds 1080x1350 Gaming Wrapped cards. Your data stays on your hardware with zero writes to the handheld microSD.",
        facts: [
          "12 MB static Go binary",
          "Zero microSD writes",
          "5 KB BusyBox push script"
        ],
        ctaPrimary: "Run the Docker demo",
        ctaSecondary: "Install without SSH",
        ctaRepo: "View on GitHub",
        demoLabel: "Start the built-in demo with sample handheld data (no config file needed)",
        copyButton: "Copy",
        copiedButton: "Copied",
        demoEndpoints: "Opens the live dashboard on /, Gaming Wrapped on /wrapped, and Prometheus metrics on /metrics."
      },
      wrappedPlayground: {
        eyebrow: "Interactive preview",
        title: "Gaming Wrapped cards built from your own database",
        subhead: "Switch handhelds, periods, and card styles to preview the 1080x1350 vector card with cover art and RetroAchievements progress.",
        deviceLabel: "Handheld",
        periodLabel: "Period",
        styleLabel: "Card style",
        devices: {
          rg40xxh: "Anbernic RG40XX H",
          rg35xxsp: "Anbernic RG35XX SP",
          all: "All handhelds"
        },
        periods: {
          all: "All time",
          year: "2026",
          "30d": "Last 30 days"
        },
        styles: {
          midnight: "NeoRetro Midnight",
          daylight: "NeoRetro Daylight",
          default: "Classic Dark"
        },
        downloadSvg: "Download SVG",
        downloadPng: "Download PNG, 1080x1350",
        syntheticNote: "Sample data matching muos-observer v1.2.1 output.",
        periodHistoryNote: "Period view counts dated sessions only. Legacy totals without session history are excluded."
      },
      sleepPlayground: {
        eyebrow: "S3 sleep telemetry",
        title: "Built for handhelds that spend most of the day asleep",
        subhead: "Retro handhelds drop Wi-Fi every time you press the power button. Toggle sleep mode to see how muos-observer avoids false alerts and zero-drop charts.",
        points: [
          {
            title: "Clean chart gaps instead of zero drops",
            body: "When a handheld enters S3 sleep, Prometheus omits volatile gauges and Zabbix discards null fields. Graphs pause cleanly instead of dropping to 0% battery or 0°C."
          },
          {
            title: "Guarded sleep drain math",
            body: "When a device comes back online, muos-observer checks discharging state, continuous uptime, and tracker deltas across a 30-minute to 72-hour window before recording %/h sleep drain."
          },
          {
            title: "Clock-skew safety without an RTC",
            body: "Boards without a clock battery often boot with stale timestamps before NTP syncs. A 60-second symmetric clock-skew guard falls back to monotonic uptime so live devices stay valid."
          }
        ],
        widget: {
          title: "Live handheld state",
          deviceMeta: "rg40xxh, Anbernic RG40XX H, muOS 2606.0_ANDROMEDA",
          toggleToSleep: "Simulate sleep",
          toggleToWake: "Wake up",
          statusOnline: "Online",
          statusSleeping: "Sleeping",
          fields: {
            site: "Site",
            battery: "Battery",
            socTemp: "SoC temp",
            wifi: "Wi-Fi",
            uptime: "Uptime",
            lastSeen: "Last seen",
            nowPlaying: "Now playing",
            sqliteHistory: "SQLite history",
            sleepDrain: "Last S3 sleep drain"
          },
          awakeValues: {
            site: "home",
            battery: "84%, discharging",
            socTemp: "49.8°C",
            wifi: "-42 dBm",
            uptime: "1h 24m",
            lastSeen: "just now",
            nowPlaying: "Metroid Fusion on mgba",
            sqliteHistory: "38.6h kept",
            sleepDrain: "0.41%/h"
          },
          sleepingValues: {
            site: "home",
            battery: "omitted, last 84%",
            socTemp: "omitted",
            wifi: "omitted",
            uptime: "omitted",
            lastSeen: "14m ago",
            nowPlaying: "Idle, session closed",
            sqliteHistory: "38.6h kept",
            sleepDrain: "0.41%/h"
          },
          sparklineTitle: "Battery percentage over 12 hours",
          sparklineAwakeBadge: "84%",
          sparklineSleepBadge: "omitted",
          sparklineAwakeCaption: "Active telemetry at 84%. Polled every 20 seconds.",
          sparklineSleepCaption: "Volatile gauge omitted during S3 sleep; no false drop to 0%.",
          sparklineGapLabel: "S3 SLEEP GAP",
          sparklineNeverZero: "0% never emitted",
          sparklineNowLabel: "now",
          metricsTitle: "GET /metrics output",
          metricsAwakeCount: "13 series",
          metricsSleepCount: "8 series",
          metricsAwakeAnnotation: "Handheld reachable and valid. All hardware gauges exported.",
          metricsSleepingAnnotation: "Volatile gauges omitted while sleeping. Presence, last seen timestamp, and offline class remain."
        }
      },
      transport: {
        eyebrow: "Transport and handheld install",
        title: "Pull on your LAN or push from any Wi-Fi without touching the microSD card",
        subhead: "Use zero-install HTTP polling at home, send compressed HTTPS pushes on the road, or combine both modes.",
        modes: [
          {
            badge: "Zero install",
            title: "Multi-site LAN pull",
            summary: "muos-observer polls the built-in muOS Andromeda Web Dashboard endpoints on your local network or VPN. Nothing is installed on the handheld.",
            bullets: [
              "Polls status.json, detail.json, and tracker.json over HTTP.",
              "Follows your handheld across home, office, and VPN subnets in priority order.",
              "Disables persistent HTTP connections so S3 suspends never leave hung sockets."
            ]
          },
          {
            badge: "5 KB BusyBox script",
            title: "Anywhere HTTPS push",
            summary: "A POSIX shell script in MUOS/init reads state from RAM and posts 1 KB gzip payloads over HTTPS port 443 from hotels or mobile hotspots.",
            bullets: [
              "Buffers payloads in /tmp tmpfs for zero microSD card writes.",
              "Skips immediately when Wi-Fi is off and sends tracker.json only on hash changes.",
              "Verifies per-device SHA-256 Bearer tokens, 1 MiB compressed / 4 MiB unpacked payload limits, and hardware identity."
            ]
          }
        ],
        muxzip: {
          title: "Install on your handheld without SSH",
          subhead: "Generate a device-specific .muxzip archive on your server with the ingest URL and Bearer token baked in.",
          commandLabel: "Build the archive on your server",
          steps: [
            {
              step: "01",
              title: "Generate the .muxzip",
              body: "Run pack-muxzip on your server to bundle muos-observer-push.sh and your private muos-observer.env inside one archive."
            },
            {
              step: "02",
              title: "Install via Archive Manager",
              body: "Copy the file to /ARCHIVE on your SD card. Open Applications, select Archive Manager on the handheld, and install the archive."
            },
            {
              step: "03",
              title: "Enable services and reboot",
              body: "Turn on Web Dashboard and User Init Scripts in Configuration, then reboot. Verified on single-SD and dual-SD setups."
            }
          ],
          securityNote: "muos-observer writes the .muxzip file with mode 0600 because the archive holds your device Bearer token. Keep the file private."
        }
      },
      stacks: {
        eyebrow: "Choose your stack",
        title: "Start with one container or hook into your monitoring stack",
        subhead: "One static Go binary handles every output mode. Enable only the sinks you run.",
        tabs: [
          {
            id: "webui",
            label: "Web UI only",
            audience: "Single container",
            title: "Built-in Web UI and Gaming Wrapped",
            summary: "Run one container on port 9477 for NeoRetro Daylight and Midnight views, cached cover art, optional RetroAchievements badges, and shareable Gaming Wrapped cards.",
            bullets: [
              "No external database, agent, or Grafana setup required.",
              "Stores games, sessions, sleep drain, and RetroAchievements in pure-Go SQLite.",
              "Serves /, /wrapped, /wrapped/card.svg, /api/v1/artwork/{id}, and JSON APIs."
            ],
            snippetLabel: "Docker quickstart",
            presetNote: "Built-in HTTP API sink on port 9477"
          },
          {
            id: "prometheus",
            label: "Prometheus and Grafana",
            audience: "Homelab preset",
            title: "Prometheus /metrics and standalone Grafana dashboard",
            summary: "Scrape hardware, battery, storage, and playtime gauges from /metrics while Grafana Infinity reads /api/v1/wrapped for game leaderboards.",
            bullets: [
              "Ships a three-container Compose stack with Prometheus, Grafana OSS, and Infinity.",
              "Includes grafana-prometheus-only.json ready for direct import.",
              "Keeps game titles, IPs, hostnames, and SSIDs out of Prometheus labels."
            ],
            snippetLabel: "Preset config and Compose stack",
            presetNote: "presets/grafana-prometheus-docker/"
          },
          {
            id: "zabbix",
            label: "Zabbix and Loki",
            audience: "Full monitoring",
            title: "Zabbix Agent 2 discovery and Alloy event shipping",
            summary: "Export atomic muos.json fleet snapshots for Zabbix 7 and 8 alongside logrotate-safe JSONL events tailed by Grafana Alloy into Loki.",
            bullets: [
              "Includes zabbix-template-muos-observer.yaml with null value discard rules.",
              "Writes structured events for online, offline, site changes, game runs, and sleep drain.",
              "Includes grafana-muos-observer.json that queries Zabbix, Loki, and Infinity."
            ],
            snippetLabel: "Systemd and file sinks",
            presetNote: "presets/zabbix-alloy-systemd/"
          },
          {
            id: "pushloki",
            label: "Direct Loki and HTTPS push",
            audience: "Roaming and Docker",
            title: "Direct loki_http push behind Nginx or Caddy",
            summary: "Send gzipped JSON events directly to Loki without Alloy while roaming handhelds push telemetry over HTTPS port 443 through your reverse proxy.",
            bullets: [
              "Exposes only POST /api/v1/ingest/{device_id} through Nginx or Caddy.",
              "Tags home, office, or hotspot locations automatically via site_by_gateway.",
              "Supports optional wrapped_path static export for isolated Grafana networks."
            ],
            snippetLabel: "Push device and loki_http config",
            presetNote: "presets/zabbix-loki-docker/ and docs/HTTPS-PUSH.md"
          }
        ]
      },
      engineering: {
        eyebrow: "Engineering details",
        title: "Built for the quirks of embedded handheld hardware",
        subhead: "Pocket Linux handhelds don't behave like always-on servers, so the collector handles Wi-Fi drops, missing RTC clocks, and duplicate polls explicitly.",
        cards: [
          {
            tag: "SQLite",
            title: "Idempotent tracker ingestion",
            body: "Sessions from tracker.json insert by the natural key (device_id, game_key, start_at). Repeated pulls and pushes never double-count your playtime."
          },
          {
            tag: "Normalization",
            title: "Unified legacy folder names",
            body: "Pre-Andromeda folder prefixes such as FC and SFC map automatically to full Andromeda system names. Custom system_aliases override any mapping."
          },
          {
            tag: "150s grace",
            title: "Presence hysteresis for Wi-Fi drops",
            body: "Short access point drops flip the live valid state to 0 right away while holding open sessions in SQLite for 150 seconds. Brief disconnects don't split active runs."
          },
          {
            tag: "Anti-poisoning",
            title: "Hardware identity checks",
            body: "Every startup, site switch, and restart confirms serial, MAC, hostname, or device fields from detail.json. Another host on a reused DHCP address can't overwrite device state."
          },
          {
            tag: "Low cardinality",
            title: "Bounded time-series labels",
            body: "Game titles, hostnames, LAN IPs, and Wi-Fi SSIDs never enter Prometheus metric labels, Loki stream labels, or Zabbix discovery keys. Detailed history stays in SQLite."
          },
          {
            tag: "Troubleshooting",
            title: "Redacted fixture dumps",
            body: "Run probe with -dump-sanitized to save status.json, detail.json, and tracker.json with serials, MACs, SSIDs, IPs, and ROM titles scrubbed before opening an issue."
          }
        ]
      },
      comparison: {
        eyebrow: "Comparison",
        title: "How muos-observer compares",
        subhead: "Storage, telemetry depth, and integrations across three ways to track muOS play.",
        columns: {
          criterion: "Capability",
          observer: {
            name: "muos-observer",
            badge: "Self-hosted"
          },
          retroshelf: {
            name: "RetroShelf",
            badge: "Cloud"
          },
          builtin: {
            name: "muOS Activity Tracker",
            badge: "Built-in"
          }
        },
        rows: [
          {
            label: "Data storage",
            observer: "Local SQLite on your server",
            retroshelf: "Hosted cloud server",
            builtin: "JSON files on handheld microSD"
          },
          {
            label: "Account required",
            observer: "None",
            retroshelf: "Cloud account",
            builtin: "None"
          },
          {
            label: "Gaming Wrapped export",
            observer: "1080x1350 SVG and PNG, cover art, 3 themes",
            retroshelf: "Web shelf and year in review",
            builtin: "None"
          },
          {
            label: "S3 sleep and play drain",
            observer: "Measured in %/h with reboot and state guards",
            retroshelf: "Not tracked",
            builtin: "Not tracked"
          },
          {
            label: "SoC temp, RAM, Wi-Fi, storage",
            observer: "Live metrics and history",
            retroshelf: "Not tracked",
            builtin: "Live Web Dashboard only"
          },
          {
            label: "Handheld microSD writes",
            observer: "None; reads RAM and buffers in /tmp",
            retroshelf: "Depends on client sync",
            builtin: "Writes tracker files to SD card"
          },
          {
            label: "Multi-device rollup",
            observer: "Unified SQLite fleet and Wrapped",
            retroshelf: "Shared cloud profile",
            builtin: "Separate per handheld"
          },
          {
            label: "Session retention",
            observer: "Unlimited local SQLite rows",
            retroshelf: "Cloud retention",
            builtin: "Last 50 sessions per game"
          },
          {
            label: "Observability stacks",
            observer: "Prometheus, Grafana, Zabbix 7 and 8, Loki",
            retroshelf: "None",
            builtin: "Raw local JSON endpoints"
          },
          {
            label: "Supported firmware",
            observer: "muOS Andromeda 2606.0+",
            retroshelf: "muOS, OnionOS, Knulli, Spruce, ROCKNIX, NextUI, Android",
            builtin: "Stock muOS"
          }
        ]
      },
      hardwareAndFaq: {
        hardwareTitle: "Tested hardware and compatibility",
        hardwareVerified: "Verified on Anbernic RG40XX H running muOS 2606.0_ANDROMEDA across single-SD, dual-SD, and .muxzip Archive Manager installs.",
        hardwareSupported: "Any handheld running muOS Andromeda 2606.0 or newer with Web Dashboard enabled exposes the same /state/status.json, /state/detail.json, and /state/tracker.json API.",
        probeTitle: "Capture redacted sample files for new firmware",
        probeNote: "Review the output files before posting publicly in case a newer muOS build introduces extra private fields.",
        faqTitle: "Common questions",
        faqItems: [
          {
            q: "Does muos-observer wear down my handheld microSD card?",
            a: "No. LAN pull installs nothing on the handheld. HTTPS push reads /run/muos/state in RAM and writes temporary gzip payloads only in /tmp tmpfs."
          },
          {
            q: "Do I need SSH access on the handheld to set up HTTPS push?",
            a: "No. Run muos-observer pack-muxzip on your server, copy the generated .muxzip to /ARCHIVE on your SD card, and install the archive from Archive Manager."
          },
          {
            q: "Can muos-observer track sessions while I travel without a VPN on the handheld?",
            a: "Yes. HTTPS push sends 1 KB gzip payloads over port 443 to Nginx or Caddy. Offline play syncs up to 50 recent sessions per game from tracker.json on your next Wi-Fi connection."
          },
          {
            q: "Does muos-observer work with Home Assistant MQTT or Zabbix Trapper today?",
            a: "Not in v1.2.1. Both sinks.mqtt and sinks.zabbix_trapper are planned options that return a clear validation error until implemented."
          },
          {
            q: "What permissions does the Docker container need?",
            a: "The distroless image runs as UID 65532. Make sure any mounted state directory for SQLite is writable by UID 65532."
          }
        ]
      },
      footer: {
        ecosystemCard: {
          kicker: "Companion project",
          title: "NeoRetro Theme for muOS",
          body: "Match your handheld screen to this page with Daylight paper and Midnight plum themes.",
          cta: "Open NeoRetro for muOS"
        },
        repoTitle: "muos-observer v1.2.1",
        repoBody: "Open source under the MIT License. Written in Go with pure-Go SQLite and zero runtime CGO dependencies.",
        links: {
          github: "GitHub repository",
          release: "Release v1.2.1",
          architecture: "Architecture docs",
          httpsPush: "HTTPS push guide",
          dashboards: "Dashboards and templates",
          license: "MIT license"
        },
        bottomNote: "muos-observer for muOS Andromeda 2606.0+. Zero cloud accounts."
      }
    },
    ru: {
      meta: {
        title: "muos-observer | Локальный Gaming Wrapped и телеметрия батареи для muOS Andromeda",
        description: "Локальный трекер игровых сессий, карточки Gaming Wrapped 1080x1350 и телеметрия разряда батареи в режиме сна S3 для консолей на muOS Andromeda."
      },
      ecosystemStrip: {
        label: "Парный проект",
        linkText: "Тема NeoRetro для muOS",
        releaseBadge: "v1.2.1",
        licenseBadge: "Лицензия MIT",
        privacyBadge: "Без облака"
      },
      nav: {
        links: {
          wrapped: "Демо Wrapped",
          sleep: "Сон и батарея",
          stacks: "Стеки",
          compare: "Сравнение"
        },
        themeLabel: "Тема",
        themeOptions: {
          system: "Система",
          light: "Светлая",
          dark: "Темная"
        },
        langOptions: {
          en: "EN",
          ru: "RU"
        },
        githubLabel: "GitHub"
      },
      hero: {
        kicker: "muOS Andromeda 2606.0+, статический бинарник на Go",
        headline: "Считает каждый час в\u00a0играх и\u00a0фиксирует разряд батареи в\u00a0режиме сна S3.",
        subhead: "muos-observer собирает с\u00a0консоли игровые сессии и\u00a0телеметрию батареи в\u00a0локальную базу SQLite, а\u00a0затем строит карточки Gaming Wrapped 1080x1350. Данные остаются на вашем сервере: без облака и\u00a0без записи на microSD консоли.",
        facts: [
          "Один бинарник на Go, 12 МБ",
          "Без записи на microSD",
          "Push-скрипт BusyBox, 5 КБ"
        ],
        ctaPrimary: "Запустить демо в Docker",
        ctaSecondary: "Установить без SSH",
        ctaRepo: "Открыть на GitHub",
        demoLabel: "Запустите встроенное демо на тестовых данных (конфиг не нужен)",
        copyButton: "Копировать",
        copiedButton: "Скопировано",
        demoEndpoints: "Откроются дашборд на /, Gaming Wrapped на /wrapped и\u00a0метрики Prometheus на /metrics."
      },
      wrappedPlayground: {
        eyebrow: "Интерактивное превью",
        title: "Карточки Gaming Wrapped из вашей базы",
        subhead: "Переключайте консоли, периоды и\u00a0оформление, чтобы посмотреть векторную карточку 1080x1350 с\u00a0обложкой и\u00a0прогрессом RetroAchievements.",
        deviceLabel: "Устройство",
        periodLabel: "Период",
        styleLabel: "Стиль карточки",
        devices: {
          rg40xxh: "Anbernic RG40XX H",
          rg35xxsp: "Anbernic RG35XX SP",
          all: "Все консоли"
        },
        periods: {
          all: "Все время",
          year: "2026",
          "30d": "30 дней"
        },
        styles: {
          midnight: "NeoRetro Midnight",
          daylight: "NeoRetro Daylight",
          default: "Classic Dark"
        },
        downloadSvg: "Скачать SVG",
        downloadPng: "Скачать PNG, 1080x1350",
        syntheticNote: "Тестовые данные в\u00a0формате muos-observer v1.2.1.",
        periodHistoryNote: "За выбранный период считаются только сессии с\u00a0датой. Старая суммарная статистика без истории сюда не попадает."
      },
      sleepPlayground: {
        eyebrow: "Режим сна S3",
        title: "Рассчитан на консоли, которые большую часть времени спят",
        subhead: "Консоль отключает Wi-Fi при каждом нажатии кнопки питания. Переключите режим сна, чтобы увидеть, как muos-observer обходится без ложных тревог и\u00a0провалов на графиках.",
        points: [
          {
            title: "Паузы на графиках вместо провалов в\u00a0ноль",
            body: "В\u00a0режиме сна S3 Prometheus не отдает текущие метрики, а\u00a0Zabbix отбрасывает поля с\u00a0null. На графике остается разрыв вместо падения до 0% заряда и\u00a00°C."
          },
          {
            title: "Расчет разряда с\u00a0проверкой условий",
            body: "После выхода консоли из сна muos-observer проверяет статус разряда, непрерывный uptime и\u00a0прирост счетчиков трекера на интервале от 30 минут до 72 часов. Если условия выполнены, в\u00a0базу записывается расход в\u00a0%/ч."
          },
          {
            title: "Защита от сбитых часов без RTC",
            body: "Платы без батарейки часов часто загружаются со старым временем до синхронизации NTP. Допуск расхождения в\u00a060 секунд переключает проверку на монотонный uptime, чтобы живая консоль оставалась в\u00a0статусе valid."
          }
        ],
        widget: {
          title: "Состояние консоли",
          deviceMeta: "rg40xxh, Anbernic RG40XX H, muOS 2606.0_ANDROMEDA",
          toggleToSleep: "Перевести в сон",
          toggleToWake: "Разбудить",
          statusOnline: "В сети",
          statusSleeping: "Спит",
          fields: {
            site: "Локация",
            battery: "Батарея",
            socTemp: "Температура SoC",
            wifi: "Сигнал Wi-Fi",
            uptime: "Uptime",
            lastSeen: "Последний отклик",
            nowPlaying: "Сейчас запущено",
            sqliteHistory: "История SQLite",
            sleepDrain: "Разряд в\u00a0режиме сна S3"
          },
          awakeValues: {
            site: "home",
            battery: "84%, разряд",
            socTemp: "49.8°C",
            wifi: "-42 дБм",
            uptime: "1ч 24м",
            lastSeen: "только что",
            nowPlaying: "Metroid Fusion, эмулятор mgba",
            sqliteHistory: "38.6 ч сохранено",
            sleepDrain: "0.41%/ч"
          },
          sleepingValues: {
            site: "home",
            battery: "скрыто, было 84%",
            socTemp: "скрыто",
            wifi: "скрыто",
            uptime: "скрыто",
            lastSeen: "14 мин назад",
            nowPlaying: "Ожидание, сессия закрыта",
            sqliteHistory: "38.6 ч сохранено",
            sleepDrain: "0.41%/ч"
          },
          sparklineTitle: "Уровень батареи за 12 часов",
          sparklineAwakeBadge: "84%",
          sparklineSleepBadge: "скрыто",
          sparklineAwakeCaption: "Активная телеметрия: заряд 84%, опрос каждые 20 секунд.",
          sparklineSleepCaption: "В\u00a0режиме сна S3 текущие метрики не отдаются, поэтому на графике нет падения до 0%.",
          sparklineGapLabel: "ПАУЗА СНА S3",
          sparklineNeverZero: "0% не отдается",
          sparklineNowLabel: "сейчас",
          metricsTitle: "Вывод GET /metrics",
          metricsAwakeCount: "13 серий",
          metricsSleepCount: "8 серий",
          metricsAwakeAnnotation: "Консоль в\u00a0сети, данные актуальны. Экспортируются все метрики железа.",
          metricsSleepingAnnotation: "В\u00a0режиме сна текущие метрики не выводятся. Остаются статус присутствия, время последнего отклика и\u00a0код причины."
        }
      },
      transport: {
        eyebrow: "Доставка данных и\u00a0установка",
        title: "Опрос по локальной сети или HTTPS-пуш с\u00a0любого Wi-Fi без записи на microSD",
        subhead: "Опрашивайте консоль в\u00a0локальной сети без установки скриптов на устройство, шлите сжатые пакеты по HTTPS в\u00a0поездках или совмещайте оба режима.",
        modes: [
          {
            badge: "Без установки",
            title: "Опрос по нескольким точкам",
            summary: "muos-observer сам опрашивает встроенный Web Dashboard в\u00a0muOS Andromeda по домашней сети или VPN. На саму консоль ничего ставить не нужно.",
            bullets: [
              "Читает status.json, detail.json и\u00a0tracker.json по HTTP.",
              "Находит консоль дома, в\u00a0офисе или по VPN в\u00a0заданном порядке приоритета.",
              "Отключает постоянные соединения HTTP, чтобы при уходе в\u00a0сон S3 не висели открытые сокеты."
            ]
          },
          {
            badge: "Скрипт BusyBox 5 КБ",
            title: "HTTPS-пуш из любой сети",
            summary: "POSIX-скрипт в\u00a0MUOS/init читает JSON из оперативной памяти и\u00a0шлет пакеты gzip около 1 КБ по HTTPS (порт 443) даже через мобильную точку доступа.",
            bullets: [
              "Хранит временные буферы только в\u00a0tmpfs (/tmp), без единой записи на microSD.",
              "Сразу пропускает отправку без Wi-Fi и\u00a0шлет tracker.json только при изменении хеша.",
              "Проверяет Bearer-токен через SHA-256, лимиты 1 МиБ в\u00a0сжатом / 4 МиБ в\u00a0распакованном виде и\u00a0идентификатор железа."
            ]
          }
        ],
        muxzip: {
          title: "Установка на консоль без SSH",
          subhead: "Соберите на сервере готовый архив .muxzip со вшитым URL приема и\u00a0токеном устройства.",
          commandLabel: "Сборка архива на сервере",
          steps: [
            {
              step: "01",
              title: "Соберите .muxzip",
              body: "Команда pack-muxzip упакует скрипт muos-observer-push.sh и\u00a0приватный файл muos-observer.env в\u00a0один архив."
            },
            {
              step: "02",
              title: "Установите через Archive Manager",
              body: "Скопируйте файл в\u00a0/ARCHIVE на карте памяти. Затем откройте Applications, выберите Archive Manager на консоли и\u00a0установите архив."
            },
            {
              step: "03",
              title: "Включите службы и\u00a0перезагрузите",
              body: "Включите Web Dashboard и\u00a0User Init Scripts в\u00a0настройках muOS, затем перезагрузите консоль. Проверено на одной и\u00a0двух SD-картах."
            }
          ],
          securityNote: "Архив .muxzip создается с\u00a0правами 0600, потому что внутри лежит токен устройства. Не передавайте этот файл посторонним."
        }
      },
      stacks: {
        eyebrow: "Выбор стека",
        title: "Один контейнер для старта или готовые пресеты для мониторинга",
        subhead: "Один бинарник на Go закрывает все режимы вывода. Включайте только те приемники, которыми пользуетесь.",
        tabs: [
          {
            id: "webui",
            label: "Только Web UI",
            audience: "Один контейнер",
            title: "Встроенный интерфейс и\u00a0Gaming Wrapped",
            summary: "Один контейнер на порту 9477 дает интерфейс в\u00a0стилях NeoRetro Daylight и\u00a0Midnight, кеш обложек, бейджи RetroAchievements и\u00a0экспорт карточек Wrapped.",
            bullets: [
              "Отдельная база данных, агенты и\u00a0Grafana не нужны.",
              "Хранит игры, сессии, замеры сна и\u00a0прогресс RetroAchievements в\u00a0SQLite на чистом Go.",
              "Отдает /, /wrapped, /wrapped/card.svg, /api/v1/artwork/{id} и\u00a0JSON API."
            ],
            snippetLabel: "Запуск в Docker",
            presetNote: "Встроенный HTTP API на порту 9477"
          },
          {
            id: "prometheus",
            label: "Prometheus и Grafana",
            audience: "Домашняя лаборатория",
            title: "Метрики Prometheus на /metrics и\u00a0дашборд Grafana",
            summary: "Prometheus собирает метрики батареи, температуры, накопителей и\u00a0времени в\u00a0играх, а\u00a0плагин Infinity берет топ игр из /api/v1/wrapped.",
            bullets: [
              "Стек Docker Compose из трех контейнеров: Prometheus, Grafana OSS и\u00a0плагин Infinity.",
              "Шаблон grafana-prometheus-only.json импортируется без доработок.",
              "Названия игр, IP-адреса, имена хостов и\u00a0Wi-Fi SSID не попадают в\u00a0лейблы метрик."
            ],
            snippetLabel: "Конфиг и стек Docker Compose",
            presetNote: "presets/grafana-prometheus-docker/"
          },
          {
            id: "zabbix",
            label: "Zabbix и Loki",
            audience: "Полный мониторинг",
            title: "Обнаружение устройств в\u00a0Zabbix Agent 2 и\u00a0отправка событий через Alloy",
            summary: "Атомарный снимок muos.json для Zabbix 7 и\u00a08 работает в\u00a0паре с\u00a0журналом JSONL (права 0640, с\u00a0поддержкой logrotate), который Grafana Alloy передает в\u00a0Loki.",
            bullets: [
              "Шаблон zabbix-template-muos-observer.yaml содержит правила отбрасывания пустых значений.",
              "Фиксирует события выхода в\u00a0сеть, сна, смены локации, запуска игр и\u00a0разряда в\u00a0режиме сна.",
              "Дашборд grafana-muos-observer.json объединяет данные из Zabbix, Loki и\u00a0Infinity."
            ],
            snippetLabel: "Systemd и файловые приемники",
            presetNote: "presets/zabbix-alloy-systemd/"
          },
          {
            id: "pushloki",
            label: "Прямой Loki и HTTPS-пуш",
            audience: "Поездки и Docker",
            title: "Прямая отправка loki_http и\u00a0прием HTTPS за Nginx или Caddy",
            summary: "Демон отправляет сжатые события прямо в\u00a0Loki без Alloy, а\u00a0консоли в\u00a0поездках шлют данные по HTTPS на порт 443 через обратный прокси.",
            bullets: [
              "Наружу открывается только маршрут POST /api/v1/ingest/{device_id}.",
              "Определяет домашнюю сеть или мобильную точку доступа по шлюзу site_by_gateway.",
              "Опция wrapped_path выгружает статический JSON для изолированных сетей Grafana."
            ],
            snippetLabel: "Настройка push и loki_http",
            presetNote: "presets/zabbix-loki-docker/ и docs/HTTPS-PUSH.md"
          }
        ]
      },
      engineering: {
        eyebrow: "Инженерные решения",
        title: "Учтены особенности карманного железа",
        subhead: "Карманный Linux ведет себя не так, как сервер в\u00a0стойке: консоли постоянно уходят в\u00a0сон, теряют Wi-Fi и\u00a0живут без батарейки RTC.",
        cards: [
          {
            tag: "SQLite",
            title: "Идемпотентный импорт tracker.json",
            body: "Сессии сохраняются по естественному ключу (device_id, game_key, start_at). Повторные опросы и\u00a0пуши не дублируют время в\u00a0играх."
          },
          {
            tag: "Системы",
            title: "Приведение старых имен папок",
            body: "Устаревшие префиксы папок вроде FC и\u00a0SFC автоматически приводятся к\u00a0полным названиям систем Andromeda. При необходимости названия переопределяются через system_aliases."
          },
          {
            tag: "Буфер 150с",
            title: "Удержание сессии при сбое Wi-Fi",
            body: "При потере сигнала флаг valid сразу падает в\u00a00, но открытая сессия держится в\u00a0SQLite 150 секунд. Короткий обрыв связи не делит одну сессию на две."
          },
          {
            tag: "Защита данных",
            title: "Проверка железа по detail.json",
            body: "При каждом запуске, перезапуске и\u00a0смене локации сверяются поля serial, mac, hostname или device из detail.json. Другая консоль на том же DHCP-адресе не перезапишет состояние."
          },
          {
            tag: "Кардинальность",
            title: "Ограниченный набор лейблов",
            body: "Названия игр, SSID, IP-адреса и\u00a0имена хостов не попадают в\u00a0лейблы Prometheus, потоки Loki и\u00a0ключи Zabbix. Подробная история лежит только в\u00a0SQLite."
          },
          {
            tag: "Отладка",
            title: "Обезличенный дамп для багрепортов",
            body: "Команда probe с\u00a0флагом -dump-sanitized сохраняет status.json, detail.json и\u00a0tracker.json, предварительно очищая серийники, MAC-адреса, SSID, IP и\u00a0названия ROM."
          }
        ]
      },
      comparison: {
        eyebrow: "Сравнение",
        title: "Чем muos-observer отличается от аналогов",
        subhead: "Где хранятся данные, какие метрики железа собираются и\u00a0какие стеки мониторинга поддерживаются.",
        columns: {
          criterion: "Параметр",
          observer: {
            name: "muos-observer",
            badge: "На своем сервере"
          },
          retroshelf: {
            name: "RetroShelf",
            badge: "Облако"
          },
          builtin: {
            name: "muOS Activity Tracker",
            badge: "В прошивке"
          }
        },
        rows: [
          {
            label: "Где хранятся данные",
            observer: "Локальная база SQLite на вашем сервере",
            retroshelf: "Облачный сервер сервиса",
            builtin: "JSON-файлы на microSD консоли"
          },
          {
            label: "Нужен ли аккаунт",
            observer: "Нет",
            retroshelf: "Аккаунт в\u00a0облаке",
            builtin: "Нет"
          },
          {
            label: "Карточка Gaming Wrapped",
            observer: "SVG и\u00a0PNG 1080x1350, обложки, 3 темы",
            retroshelf: "Веб-полка и\u00a0итоги года",
            builtin: "Нет"
          },
          {
            label: "Разряд в\u00a0режиме сна S3 и\u00a0в\u00a0игре",
            observer: "Замер в\u00a0%/ч с\u00a0фильтрами перезагрузок",
            retroshelf: "Не отслеживается",
            builtin: "Не отслеживается"
          },
          {
            label: "Температура SoC, RAM, Wi-Fi и\u00a0накопители",
            observer: "Живые метрики и\u00a0история",
            retroshelf: "Не отслеживается",
            builtin: "Только текущий экран Web Dashboard"
          },
          {
            label: "Запись на microSD консоли",
            observer: "Нет: чтение из RAM и\u00a0буфер в\u00a0/tmp",
            retroshelf: "Зависит от клиента синхронизации",
            builtin: "Пишет файлы сессий на карту SD"
          },
          {
            label: "Общая статистика по нескольким консолям",
            observer: "Единая база SQLite и общий Wrapped",
            retroshelf: "Общий профиль в облаке",
            builtin: "Отдельно на каждом устройстве"
          },
          {
            label: "Глубина истории сессий",
            observer: "Без ограничений в SQLite",
            retroshelf: "Хранение в облаке",
            builtin: "До 50 последних сессий на игру"
          },
          {
            label: "Интеграции с мониторингом",
            observer: "Prometheus, Grafana, Zabbix 7 и 8, Loki",
            retroshelf: "Нет",
            builtin: "Сырой JSON в локальной сети"
          },
          {
            label: "Поддерживаемые прошивки",
            observer: "muOS Andromeda 2606.0+",
            retroshelf: "muOS, OnionOS, Knulli, Spruce, ROCKNIX, NextUI, Android",
            builtin: "Штатный трекер muOS"
          }
        ]
      },
      hardwareAndFaq: {
        hardwareTitle: "Проверенное железо и совместимость",
        hardwareVerified: "Работа подтверждена на Anbernic RG40XX H с\u00a0прошивкой muOS 2606.0_ANDROMEDA на одной и\u00a0двух SD-картах, включая установку .muxzip через Archive Manager.",
        hardwareSupported: "Подойдет любая консоль на muOS Andromeda 2606.0+ с\u00a0включенным Web Dashboard: все такие устройства отдают единый API /state/status.json, /state/detail.json и\u00a0/state/tracker.json.",
        probeTitle: "Сбор обезличенных файлов для новых прошивок",
        probeNote: "Проверьте созданные файлы перед публикацией: в\u00a0свежей версии muOS могут появиться новые приватные поля.",
        faqTitle: "Частые вопросы",
        faqItems: [
          {
            q: "Не изнашивает ли трекер карту памяти microSD?",
            a: "Нет. В\u00a0режиме опроса по локальной сети на консоль ничего не ставится. Скрипт HTTPS-пуша читает /run/muos/state из оперативной памяти и\u00a0держит временные буферы только в\u00a0/tmp (tmpfs)."
          },
          {
            q: "Нужно ли подключаться к\u00a0консоли по SSH для настройки пуша?",
            a: "Нет. Запустите muos-observer pack-muxzip на сервере, скопируйте готовый файл .muxzip в\u00a0папку /ARCHIVE на карте памяти и\u00a0установите архив через Archive Manager."
          },
          {
            q: "Будут ли приходить данные в\u00a0поездках без VPN на консоли?",
            a: "Да. HTTPS-пуш отправляет сжатые запросы по 1 КБ на порт 443 через Nginx или Caddy. Офлайн-сессии (до 50 на игру) подтянутся из tracker.json при следующем подключении к\u00a0Wi-Fi."
          },
          {
            q: "Работают ли уже Home Assistant MQTT и\u00a0Zabbix Trapper?",
            a: "В\u00a0v1.2.1 их еще нет. Опции sinks.mqtt и\u00a0sinks.zabbix_trapper зарезервированы в\u00a0конфиге: пока поддержка не добавлена, валидатор возвращает ошибку."
          },
          {
            q: "Какие права нужны Docker-контейнеру на папку с\u00a0базой?",
            a: "Образ distroless запускается от пользователя с\u00a0UID 65532. Примонтированный каталог для файла SQLite должен иметь права на запись для UID 65532."
          }
        ]
      },
      footer: {
        ecosystemCard: {
          kicker: "Парный проект",
          title: "Тема NeoRetro для muOS",
          body: "Оформите интерфейс консоли в\u00a0тех же палитрах Daylight и\u00a0Midnight, что и\u00a0на этой странице.",
          cta: "Открыть NeoRetro для muOS"
        },
        repoTitle: "muos-observer v1.2.1",
        repoBody: "Открытый код под лицензией MIT. Написан на Go со встроенным SQLite и\u00a0без зависимостей CGO в\u00a0рантайме.",
        links: {
          github: "Репозиторий GitHub",
          release: "Релиз v1.2.1",
          architecture: "Документация по архитектуре",
          httpsPush: "Настройка HTTPS-пуша",
          dashboards: "Дашборды и шаблоны",
          license: "Лицензия MIT"
        },
        bottomNote: "muos-observer для muOS Andromeda 2606.0+. Без облачных аккаунтов."
      }
    }
  };

  const state = {
    lang: "en",
    themePref: "system",
    wrappedDevice: "rg40xxh",
    wrappedPeriod: "all",
    wrappedTheme: "midnight",
    sleepMode: "awake",
    activeStack: "webui"
  };

  function getNested(obj, path) {
    return path.split(".").reduce(function (acc, key) {
      if (acc === null || acc === undefined) return undefined;
      return acc[key];
    }, obj);
  }

  function escXml(str) {
    return String(str)
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;")
      .replace(/'/g, "&#39;");
  }

  function readStorage(key) {
    try {
      return localStorage.getItem(key);
    } catch (e) {
      return null;
    }
  }

  function writeStorage(key, value) {
    try {
      localStorage.setItem(key, value);
    } catch (e) {
      // Ignore storage failures in restricted contexts.
    }
  }

  function clearUrlParam(name) {
    try {
      const url = new URL(window.location.href);
      if (url.searchParams.has(name)) {
        url.searchParams.delete(name);
        window.history.replaceState({}, "", url.pathname + (url.search ? url.search : "") + url.hash);
      }
    } catch (e) {
      // Ignore history API errors.
    }
  }

  function applyEcosystemLinks() {
    const localized = LOCALIZED_DOC_LINKS[state.lang] || LOCALIZED_DOC_LINKS.en;
    document.querySelectorAll("[data-eco-link]").forEach(function (el) {
      const key = el.getAttribute("data-eco-link");
      if (!key) return;
      if (localized[key]) {
        el.setAttribute("href", localized[key]);
      } else if (ECOSYSTEM_LINKS[key]) {
        el.setAttribute("href", ECOSYSTEM_LINKS[key]);
      }
    });
  }

  function resolveTheme(pref) {
    if (pref === "dark") return "dark";
    if (pref === "light") return "light";
    const mql = window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)");
    return mql && mql.matches ? "dark" : "light";
  }

  function applyTheme(pref, persist) {
    state.themePref = pref;
    const resolved = resolveTheme(pref);
    document.documentElement.setAttribute("data-theme", resolved);
    document.documentElement.setAttribute("data-theme-pref", pref);
    const meta = document.getElementById("meta-theme-color");
    if (meta) {
      meta.setAttribute("content", resolved === "dark" ? "#141122" : "#f4ede0");
    }
    if (persist) {
      writeStorage("muos-observer-theme", pref);
      clearUrlParam("theme");
    }
    document.querySelectorAll("[data-theme-btn]").forEach(function (btn) {
      btn.setAttribute("aria-pressed", btn.getAttribute("data-theme-btn") === pref ? "true" : "false");
    });
    renderSparkline();
  }

  function renderCartridgeArtSVG(art, borderStroke) {
    if (!art) return "";
    return (
      '  <g clip-path="url(#wrapped-art-clip)">\n' +
      '    <rect x="100" y="594" width="104" height="104" fill="' + escXml(art.bg) + '"/>\n' +
      '    <rect x="114" y="606" width="76" height="80" rx="8" fill="' + escXml(art.shell) + '"/>\n' +
      '    <rect x="122" y="612" width="60" height="6" rx="2" fill="rgba(255,255,255,0.22)"/>\n' +
      '    <rect x="122" y="622" width="60" height="44" rx="4" fill="#fffdf7"/>\n' +
      '    <rect x="122" y="622" width="60" height="14" rx="3" fill="' + escXml(art.stripe) + '"/>\n' +
      '    <text x="152" y="656" text-anchor="middle" fill="#1f1930" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="18" font-weight="800">' + escXml(art.badge) + "</text>\n" +
      '    <rect x="132" y="672" width="40" height="5" rx="2" fill="rgba(0,0,0,0.28)"/>\n' +
      "  </g>\n" +
      '  <rect x="100" y="594" width="104" height="104" rx="14" fill="none" stroke="' + escXml(borderStroke) + '" stroke-width="2"/>\n'
    );
  }

  function renderWrappedCardSVG(card, theme) {
    const pal = CARD_PALETTES[theme] || CARD_PALETTES.midnight;
    const hasArt = Boolean(card.topGameArt);
    const topGameTextX = hasArt ? 228 : 112;

    const systemRows = card.systems.map(function (sys, idx) {
      const y = 790 + idx * 92;
      const barCol = pal.sysBarColors[idx] || pal.sysBarColors[0];
      return (
        '  <text x="80" y="' + y + '" fill="' + pal.sysNameInk + '" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="26" font-weight="600">#' +
        sys.rank + "  " + escXml(sys.name) + "</text>\n" +
        '  <text x="1000" y="' + y + '" text-anchor="end" fill="' + pal.sysHrsInk + '" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="24" font-weight="700">' +
        escXml(sys.hours) + "</text>\n" +
        '  <rect x="80" y="' + y + '" transform="translate(0, 14)" width="920" height="18" rx="9" fill="' + pal.trackFill + '"/>\n' +
        '  <rect x="80" y="' + y + '" transform="translate(0, 14)" width="' + sys.barW + '" height="18" rx="9" fill="' + barCol + '"/>'
      );
    }).join("\n");

    const hardShadow = pal.hasHardShadow
      ? '  <rect x="48" y="48" width="1000" height="1270" rx="' + pal.cardRx + '" fill="' + pal.hardShadowFill + '"/>\n'
      : "";

    const raBlock = card.raProgress
      ? '  <rect x="680" y="256" width="320" height="124" rx="18" fill="' + pal.raFill + '" stroke="' + pal.raStroke + '" stroke-width="2"/>\n' +
        '  <text x="706" y="290" fill="' + pal.raLabelInk + '" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="16" font-weight="700" letter-spacing="2">RETROACHIEVEMENTS</text>\n' +
        '  <text x="706" y="336" fill="' + pal.raInk + '" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="36" font-weight="800">' + escXml(card.raProgress) + "</text>\n" +
        '  <text x="706" y="366" fill="' + pal.mutedInk + '" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="15">' + escXml(card.raSubline) + "</text>\n"
      : "";

    const topGameRABadge = card.topGameRALabel
      ? '  <rect x="756" y="593" width="220" height="32" rx="8" fill="' + pal.raFill + '" stroke="' + pal.raStroke + '" stroke-width="1.5"/>\n' +
        '  <text x="866" y="614" text-anchor="middle" fill="' + pal.raLabelInk + '" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="15" font-weight="700">' + escXml(card.topGameRALabel) + "</text>\n"
      : "";

    const historyLine = card.sessionHistoryOnly
      ? '  <text x="80" y="1232" fill="' + pal.footerInk + '" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="17">Period view counts dated sessions only. Legacy totals excluded.</text>\n'
      : "";

    return (
      '<svg xmlns="http://www.w3.org/2000/svg" width="1080" height="1350" viewBox="0 0 1080 1350" role="img" aria-label="muOS Gaming Wrapped">\n' +
      "  <defs>\n" +
      '    <linearGradient id="wrapped-bg" x1="0" y1="0" x2="1" y2="1">\n' +
      '      <stop offset="0%" stop-color="' + pal.bg0 + '"/>\n' +
      '      <stop offset="55%" stop-color="' + pal.bg1 + '"/>\n' +
      '      <stop offset="100%" stop-color="' + pal.bg2 + '"/>\n' +
      "    </linearGradient>\n" +
      '    <linearGradient id="wrapped-accent" x1="0" y1="0" x2="1" y2="0">\n' +
      '      <stop offset="0%" stop-color="' + pal.bar0 + '"/>\n' +
      '      <stop offset="50%" stop-color="' + pal.bar1 + '"/>\n' +
      '      <stop offset="100%" stop-color="' + pal.bar2 + '"/>\n' +
      "    </linearGradient>\n" +
      (hasArt ? '    <clipPath id="wrapped-art-clip"><rect x="100" y="594" width="104" height="104" rx="14"/></clipPath>\n' : "") +
      "  </defs>\n" +
      '  <rect width="1080" height="1350" fill="url(#wrapped-bg)"/>\n' +
      hardShadow +
      '  <rect x="40" y="40" width="1000" height="1270" rx="' + pal.cardRx + '" fill="' + pal.cardFill + '" fill-opacity="' + pal.cardOpacity + '" stroke="' + pal.cardStroke + '" stroke-width="' + pal.cardStrokeW + '"/>\n' +
      '  <rect x="80" y="88" width="920" height="6" rx="3" fill="url(#wrapped-accent)"/>\n' +
      '  <text x="80" y="156" fill="' + pal.brandAccent + '" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="26" font-weight="700" letter-spacing="4">MUOS GAMING WRAPPED</text>\n' +
      '  <rect x="740" y="122" width="260" height="46" rx="23" fill="' + pal.periodFill + '" stroke="' + pal.periodStroke + '" stroke-width="1.5"/>\n' +
      '  <text x="870" y="153" text-anchor="middle" fill="' + pal.periodInk + '" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="22" font-weight="700">' + escXml(card.periodLabel) + "</text>\n" +
      '  <text x="80" y="202" fill="' + pal.deviceInk + '" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="28" font-weight="600">' + escXml(card.deviceLabel) + "</text>\n" +
      '  <text x="80" y="346" fill="' + pal.heroInk + '" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="136" font-weight="800">' + escXml(card.totalHours) + "</text>\n" +
      '  <text x="84" y="392" fill="' + pal.mutedInk + '" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="22" letter-spacing="3">TOTAL PLAYTIME</text>\n' +
      raBlock +
      '  <rect x="80" y="430" width="290" height="118" rx="20" fill="' + pal.tileFill + '" fill-opacity="' + pal.tileOpacity + '" stroke="' + pal.tileStroke + '" stroke-width="' + pal.tileStrokeW + '"/>\n' +
      '  <text x="110" y="476" fill="' + pal.mutedInk + '" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="18" letter-spacing="2">TITLES</text>\n' +
      '  <text x="110" y="526" fill="' + pal.heroInk + '" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="44" font-weight="700">' + card.totalTitles + "</text>\n" +
      '  <rect x="395" y="430" width="290" height="118" rx="20" fill="' + pal.tileFill + '" fill-opacity="' + pal.tileOpacity + '" stroke="' + pal.tileStroke + '" stroke-width="' + pal.tileStrokeW + '"/>\n' +
      '  <text x="425" y="476" fill="' + pal.mutedInk + '" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="18" letter-spacing="2">' + escXml(card.runsLabel) + "</text>\n" +
      '  <text x="425" y="526" fill="' + pal.heroInk + '" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="44" font-weight="700">' + card.totalRuns + "</text>\n" +
      '  <rect x="710" y="430" width="290" height="118" rx="20" fill="' + pal.tileFill + '" fill-opacity="' + pal.tileOpacity + '" stroke="' + pal.tileStroke + '" stroke-width="' + pal.tileStrokeW + '"/>\n' +
      '  <text x="740" y="476" fill="' + pal.mutedInk + '" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="18" letter-spacing="2">LONGEST RUN</text>\n' +
      '  <text x="740" y="526" fill="' + pal.longestInk + '" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="40" font-weight="700">' + escXml(card.longestLabel) + "</text>\n" +
      '  <rect x="80" y="578" width="920" height="136" rx="22" fill="' + pal.topFill + '" fill-opacity="' + pal.topOpacity + '" stroke="' + pal.topStroke + '" stroke-width="' + pal.topStrokeW + '"/>\n' +
      renderCartridgeArtSVG(card.topGameArt, pal.topStroke) +
      '  <text x="' + topGameTextX + '" y="618" fill="' + pal.topLabelInk + '" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="18" font-weight="700" letter-spacing="3">#1 MOST PLAYED GAME</text>\n' +
      topGameRABadge +
      '  <text x="' + topGameTextX + '" y="664" fill="' + pal.heroInk + '" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="' + card.topGameFontSize + '" font-weight="800">' + escXml(card.topGameName) + "</text>\n" +
      '  <text x="' + topGameTextX + '" y="698" fill="' + pal.topMetaInk + '" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="20">' + escXml(card.topGameMeta) + "</text>\n" +
      '  <text x="80" y="760" fill="' + pal.mutedInk + '" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="20" font-weight="700" letter-spacing="3">TOP SYSTEMS</text>\n' +
      systemRows + "\n" +
      '  <rect x="80" y="1080" width="920" height="114" rx="20" fill="' + pal.stripFill + '" fill-opacity="' + pal.stripOpacity + '" stroke="' + pal.tileStroke + '" stroke-width="' + pal.tileStrokeW + '"/>\n' +
      '  <text x="116" y="1120" fill="' + pal.mutedInk + '" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="17" letter-spacing="2">S3 SLEEP DRAIN</text>\n' +
      '  <text x="116" y="1166" fill="' + pal.drainInk + '" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="34" font-weight="700">' + escXml(card.sleepDrain) + "</text>\n" +
      '  <text x="436" y="1120" fill="' + pal.mutedInk + '" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="17" letter-spacing="2">SUSPENDS</text>\n' +
      '  <text x="436" y="1166" fill="' + pal.suspendsInk + '" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="34" font-weight="700">' + card.suspends + "</text>\n" +
      '  <text x="720" y="1120" fill="' + pal.mutedInk + '" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="17" letter-spacing="2">TOP SITE</text>\n' +
      '  <text x="720" y="1166" fill="' + pal.siteInk + '" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="34" font-weight="700">' + escXml(card.favoriteSite) + "</text>\n" +
      historyLine +
      '  <text x="80" y="1276" fill="' + pal.footerInk + '" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="19">self-hosted via github.com/websanya/muos-observer</text>\n' +
      "</svg>"
    );
  }

  function currentWrappedCard() {
    const byDevice = WRAPPED_DATA[state.wrappedDevice] || WRAPPED_DATA.rg40xxh;
    return byDevice[state.wrappedPeriod] || byDevice.all;
  }

  function replaceWithSvgMarkup(target, markup) {
    if (!target) return;
    const parser = new DOMParser();
    const doc = parser.parseFromString(markup, "image/svg+xml");
    const svg = doc.documentElement;
    if (svg && svg.nodeName.toLowerCase() === "svg") {
      target.replaceChildren(document.importNode(svg, true));
    }
  }

  function renderWrappedPlayground() {
    const card = currentWrappedCard();
    const stage = document.getElementById("wrapped-svg-stage");
    if (stage) {
      replaceWithSvgMarkup(stage, renderWrappedCardSVG(card, state.wrappedTheme));
    }
    const note = document.getElementById("wrapped-period-note");
    if (note) {
      note.hidden = !card.sessionHistoryOnly;
    }
    document.querySelectorAll("[data-wrapped-device]").forEach(function (btn) {
      btn.setAttribute("aria-pressed", btn.getAttribute("data-wrapped-device") === state.wrappedDevice ? "true" : "false");
    });
    document.querySelectorAll("[data-wrapped-period]").forEach(function (btn) {
      btn.setAttribute("aria-pressed", btn.getAttribute("data-wrapped-period") === state.wrappedPeriod ? "true" : "false");
    });
    document.querySelectorAll("[data-wrapped-theme]").forEach(function (btn) {
      btn.setAttribute("aria-pressed", btn.getAttribute("data-wrapped-theme") === state.wrappedTheme ? "true" : "false");
    });
  }

  function triggerBlobDownload(blob, filename) {
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = filename;
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
    setTimeout(function () {
      URL.revokeObjectURL(url);
    }, 1500);
  }

  function downloadWrappedSvg() {
    const card = currentWrappedCard();
    const xml = '<?xml version="1.0" encoding="UTF-8"?>\n' + renderWrappedCardSVG(card, state.wrappedTheme);
    const blob = new Blob([xml], { type: "image/svg+xml;charset=utf-8" });
    triggerBlobDownload(blob, "muos-wrapped-" + state.wrappedDevice + "-" + state.wrappedPeriod + "-" + state.wrappedTheme + ".svg");
  }

  function downloadWrappedPng() {
    const card = currentWrappedCard();
    const xml = '<?xml version="1.0" encoding="UTF-8"?>\n' + renderWrappedCardSVG(card, state.wrappedTheme);
    const svgBlob = new Blob([xml], { type: "image/svg+xml;charset=utf-8" });
    const url = URL.createObjectURL(svgBlob);
    const img = new Image();
    img.onload = function () {
      const canvas = document.createElement("canvas");
      canvas.width = 1080;
      canvas.height = 1350;
      const ctx = canvas.getContext("2d");
      if (ctx) {
        ctx.drawImage(img, 0, 0, 1080, 1350);
        canvas.toBlob(function (pngBlob) {
          URL.revokeObjectURL(url);
          if (pngBlob) {
            triggerBlobDownload(pngBlob, "muos-wrapped-" + state.wrappedDevice + "-" + state.wrappedPeriod + "-" + state.wrappedTheme + ".png");
          }
        }, "image/png");
      } else {
        URL.revokeObjectURL(url);
      }
    };
    img.onerror = function () {
      URL.revokeObjectURL(url);
    };
    img.src = url;
  }

  function renderSparkline() {
    const container = document.getElementById("sparkline-container");
    if (!container) return;
    const wCopy = COPY[state.lang].sleepPlayground.widget;
    const isSleeping = state.sleepMode === "sleeping";
    const isDark = document.documentElement.getAttribute("data-theme") === "dark";

    const gridCol = isDark ? "rgba(164,155,196,0.2)" : "rgba(39,32,56,0.16)";
    const textCol = isDark ? "#a49bc4" : "#6a607a";
    const lineCol = isDark ? "#4de2d8" : "#1f8f82";
    const sleepCol = isDark ? "#ffd24d" : "#9a6200";
    const sleepFill = isDark ? "rgba(255,210,77,0.12)" : "rgba(212,141,17,0.13)";
    const zeroCol = isDark ? "rgba(255,92,130,0.68)" : "rgba(186,44,54,0.78)";

    // Plot area: x 46..504, y 14 (100%) .. 104 (0%)
    // 94% -> y=19.4, 91% -> y=22.1, 89% -> y=23.9, 86% -> y=26.6, 84% -> y=28.4
    const basePoints = "46,19.4 118,22.1 190,23.9 266,26.6 346,28.4";
    const awakeSegment =
      '<polyline points="346,28.4 426,28.4 498,28.4" fill="none" stroke="' + lineCol + '" stroke-width="3" stroke-linecap="square"/>' +
      '<rect x="493" y="23.4" width="10" height="10" fill="' + lineCol + '"/>';

    const sleepSegment =
      '<rect x="346" y="14" width="158" height="90" fill="' + sleepFill + '"/>' +
      '<line x1="346" y1="14" x2="346" y2="104" stroke="' + sleepCol + '" stroke-width="1.5" stroke-dasharray="4 4"/>' +
      '<line x1="346" y1="28.4" x2="500" y2="28.4" stroke="' + sleepCol + '" stroke-width="2" stroke-dasharray="6 5"/>' +
      '<text x="425" y="64" text-anchor="middle" fill="' + sleepCol + '" font-family="JetBrains Mono, ui-monospace, monospace" font-size="11" font-weight="700">' + escXml(wCopy.sparklineGapLabel) + "</text>" +
      '<text x="425" y="96" text-anchor="middle" fill="' + zeroCol + '" font-family="JetBrains Mono, ui-monospace, monospace" font-size="10">' + escXml(wCopy.sparklineNeverZero) + "</text>";

    replaceWithSvgMarkup(
      container,
      '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 520 128" role="img" aria-label="' + escXml(wCopy.sparklineTitle) + '">\n' +
      '  <line x1="46" y1="14" x2="504" y2="14" stroke="' + gridCol + '" stroke-dasharray="3 3"/>\n' +
      '  <line x1="46" y1="59" x2="504" y2="59" stroke="' + gridCol + '" stroke-dasharray="3 3"/>\n' +
      '  <line x1="46" y1="104" x2="504" y2="104" stroke="' + gridCol + '"/>\n' +
      '  <text x="38" y="18" text-anchor="end" fill="' + textCol + '" font-family="JetBrains Mono, ui-monospace, monospace" font-size="10">100%</text>\n' +
      '  <text x="38" y="63" text-anchor="end" fill="' + textCol + '" font-family="JetBrains Mono, ui-monospace, monospace" font-size="10">50%</text>\n' +
      '  <text x="38" y="108" text-anchor="end" fill="' + textCol + '" font-family="JetBrains Mono, ui-monospace, monospace" font-size="10">0%</text>\n' +
      '  <polyline points="' + basePoints + '" fill="none" stroke="' + lineCol + '" stroke-width="3" stroke-linejoin="miter"/>\n' +
      '  <rect x="342" y="24.4" width="8" height="8" fill="' + lineCol + '"/>\n' +
      (isSleeping ? sleepSegment : awakeSegment) + "\n" +
      '  <text x="46" y="122" fill="' + textCol + '" font-family="JetBrains Mono, ui-monospace, monospace" font-size="10">-12h</text>\n' +
      '  <text x="190" y="122" text-anchor="middle" fill="' + textCol + '" font-family="JetBrains Mono, ui-monospace, monospace" font-size="10">-8h</text>\n' +
      '  <text x="346" y="122" text-anchor="middle" fill="' + textCol + '" font-family="JetBrains Mono, ui-monospace, monospace" font-size="10">-3h</text>\n' +
      '  <text x="504" y="122" text-anchor="end" fill="' + textCol + '" font-family="JetBrains Mono, ui-monospace, monospace" font-size="10">' + escXml(wCopy.sparklineNowLabel) + "</text>\n" +
      "</svg>"
    );
  }

  function renderSleepWidget() {
    const widget = document.getElementById("sleep-widget");
    if (!widget) return;
    const isSleeping = state.sleepMode === "sleeping";
    const wCopy = COPY[state.lang].sleepPlayground.widget;
    widget.setAttribute("data-state", state.sleepMode);

    const statusPill = document.getElementById("sleep-status-pill");
    if (statusPill) {
      statusPill.textContent = isSleeping ? wCopy.statusSleeping : wCopy.statusOnline;
    }

    const toggleBtn = document.getElementById("btn-toggle-sleep");
    const toggleLabel = document.getElementById("sleep-btn-label");
    if (toggleBtn && toggleLabel) {
      toggleBtn.setAttribute("aria-pressed", isSleeping ? "true" : "false");
      toggleLabel.textContent = isSleeping ? wCopy.toggleToWake : wCopy.toggleToSleep;
    }

    const values = isSleeping ? wCopy.sleepingValues : wCopy.awakeValues;
    widget.querySelectorAll("[data-sleep-field]").forEach(function (dd) {
      const key = dd.getAttribute("data-sleep-field");
      if (key && values[key] !== undefined) {
        dd.textContent = values[key];
      }
      if (VOLATILE_SLEEP_FIELDS.has(key)) {
        dd.setAttribute("data-volatile", "true");
      }
    });

    const badge = document.getElementById("sparkline-badge");
    if (badge) {
      badge.textContent = isSleeping ? wCopy.sparklineSleepBadge : wCopy.sparklineAwakeBadge;
    }
    const sparkCaption = document.getElementById("sparkline-caption");
    if (sparkCaption) {
      sparkCaption.textContent = isSleeping ? wCopy.sparklineSleepCaption : wCopy.sparklineAwakeCaption;
    }

    const countTag = document.getElementById("metrics-count-tag");
    if (countTag) {
      countTag.textContent = isSleeping ? wCopy.metricsSleepCount : wCopy.metricsAwakeCount;
    }
    const metricsAnnotation = document.getElementById("metrics-annotation");
    if (metricsAnnotation) {
      metricsAnnotation.textContent = isSleeping ? wCopy.metricsSleepingAnnotation : wCopy.metricsAwakeAnnotation;
    }

    const metricsOut = document.getElementById("metrics-output");
    if (metricsOut) {
      const lines = isSleeping ? PROMETHEUS_SAMPLES.sleeping : PROMETHEUS_SAMPLES.awake;
      const frag = document.createDocumentFragment();
      lines.forEach(function (line) {
        const span = document.createElement("span");
        span.className = line.cls ? "prom-line " + line.cls : "prom-line";
        span.textContent = line.text;
        frag.appendChild(span);
      });
      metricsOut.replaceChildren(frag);
    }

    renderSparkline();
  }

  function renderStackPanel() {
    const tabs = COPY[state.lang].stacks.tabs;
    const active = tabs.find(function (t) { return t.id === state.activeStack; }) || tabs[0];
    const snippetKey = STACK_SNIPPET_MAP[active.id] || "stackWebui";

    document.querySelectorAll("[data-stack-tab]").forEach(function (btn) {
      const selected = btn.getAttribute("data-stack-tab") === active.id;
      btn.setAttribute("aria-selected", selected ? "true" : "false");
      btn.setAttribute("tabindex", selected ? "0" : "-1");
    });

    const panel = document.getElementById("stack-panel");
    if (panel) {
      panel.setAttribute("aria-labelledby", "tab-" + active.id);
    }

    const setEl = function (id, txt) {
      const el = document.getElementById(id);
      if (el) el.textContent = txt;
    };

    setEl("stack-audience", active.audience);
    setEl("stack-preset-note", active.presetNote);
    setEl("stack-title", active.title);
    setEl("stack-summary", active.summary);
    setEl("stack-snippet-label", active.snippetLabel);
    setEl("stack-code", CODE_SNIPPETS[snippetKey] || "");

    const bulletsEl = document.getElementById("stack-bullets");
    if (bulletsEl) {
      bulletsEl.innerHTML = "";
      active.bullets.forEach(function (text) {
        const li = document.createElement("li");
        li.textContent = text;
        bulletsEl.appendChild(li);
      });
    }

    const copyBtn = document.getElementById("stack-copy-btn");
    if (copyBtn) {
      copyBtn.setAttribute("data-copy-key", snippetKey);
      const lbl = copyBtn.querySelector(".copy-label");
      if (lbl) lbl.textContent = COPY[state.lang].hero.copyButton;
      copyBtn.classList.remove("copied");
    }
  }

  function renderComparisonTable() {
    const tbody = document.getElementById("compare-tbody");
    if (!tbody) return;
    const rows = COPY[state.lang].comparison.rows;
    tbody.innerHTML = "";
    rows.forEach(function (row) {
      const tr = document.createElement("tr");

      const th = document.createElement("th");
      th.setAttribute("scope", "row");
      th.textContent = row.label;
      tr.appendChild(th);

      const tdObs = document.createElement("td");
      tdObs.className = "col-observer";
      tdObs.textContent = row.observer;
      tr.appendChild(tdObs);

      const tdRetro = document.createElement("td");
      tdRetro.textContent = row.retroshelf;
      tr.appendChild(tdRetro);

      const tdBuilt = document.createElement("td");
      tdBuilt.textContent = row.builtin;
      tr.appendChild(tdBuilt);

      tbody.appendChild(tr);
    });
  }

  function renderFaqList() {
    const list = document.getElementById("faq-list");
    if (!list) return;
    const openIndices = new Set();
    list.querySelectorAll("details").forEach(function (d, idx) {
      if (d.open) openIndices.add(idx);
    });
    if (list.children.length === 0) {
      openIndices.add(0);
    }

    const items = COPY[state.lang].hardwareAndFaq.faqItems;
    list.innerHTML = "";
    items.forEach(function (item, idx) {
      const details = document.createElement("details");
      details.className = "faq-item";
      if (openIndices.has(idx)) {
        details.open = true;
      }

      const summary = document.createElement("summary");
      const qSpan = document.createElement("span");
      qSpan.textContent = item.q;
      const icon = document.createElement("span");
      icon.className = "faq-toggle-icon";
      icon.setAttribute("aria-hidden", "true");
      summary.appendChild(qSpan);
      summary.appendChild(icon);

      const p = document.createElement("p");
      p.className = "faq-answer";
      p.textContent = item.a;

      details.appendChild(summary);
      details.appendChild(p);
      list.appendChild(details);
    });
  }

  function applyLanguage(lang, persist) {
    state.lang = lang === "ru" ? "ru" : "en";
    const dict = COPY[state.lang];
    document.documentElement.lang = state.lang;
    document.title = dict.meta.title;

    const metaDesc = document.querySelector('meta[name="description"]');
    if (metaDesc) {
      metaDesc.setAttribute("content", dict.meta.description);
    }

    document.querySelectorAll("[data-i18n]").forEach(function (el) {
      const key = el.getAttribute("data-i18n");
      const val = getNested(dict, key);
      if (typeof val === "string") {
        el.textContent = val;
      }
    });

    document.querySelectorAll("[data-lang-btn]").forEach(function (btn) {
      btn.setAttribute("aria-pressed", btn.getAttribute("data-lang-btn") === state.lang ? "true" : "false");
    });

    if (persist) {
      writeStorage("muos-observer-lang", state.lang);
      clearUrlParam("lang");
    }

    applyEcosystemLinks();
    renderWrappedPlayground();
    renderSleepWidget();
    renderStackPanel();
    renderComparisonTable();
    renderFaqList();
  }

  function copySnippet(key, btn) {
    const text = CODE_SNIPPETS[key];
    if (!text) return;

    const finish = function () {
      const label = btn.querySelector(".copy-label");
      if (label) {
        label.textContent = COPY[state.lang].hero.copiedButton;
      }
      btn.classList.add("copied");
      clearTimeout(btn._copyTimer);
      btn._copyTimer = setTimeout(function () {
        if (label) {
          label.textContent = COPY[state.lang].hero.copyButton;
        }
        btn.classList.remove("copied");
      }, 2000);
    };

    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(text).then(finish, function () {
        fallbackCopy(text);
        finish();
      });
    } else {
      fallbackCopy(text);
      finish();
    }
  }

  function fallbackCopy(text) {
    const ta = document.createElement("textarea");
    ta.value = text;
    ta.setAttribute("readonly", "");
    ta.style.position = "fixed";
    ta.style.opacity = "0";
    document.body.appendChild(ta);
    ta.select();
    try {
      document.execCommand("copy");
    } catch (e) {
      // Clipboard unsupported.
    }
    document.body.removeChild(ta);
  }

  function bindEvents() {
    document.querySelectorAll("[data-lang-btn]").forEach(function (btn) {
      btn.addEventListener("click", function () {
        applyLanguage(btn.getAttribute("data-lang-btn"), true);
      });
    });

    document.querySelectorAll("[data-theme-btn]").forEach(function (btn) {
      btn.addEventListener("click", function () {
        applyTheme(btn.getAttribute("data-theme-btn"), true);
      });
    });

    if (window.matchMedia) {
      const mql = window.matchMedia("(prefers-color-scheme: dark)");
      const onSchemeChange = function () {
        if (state.themePref === "system") {
          applyTheme("system", false);
        }
      };
      if (mql.addEventListener) {
        mql.addEventListener("change", onSchemeChange);
      } else if (mql.addListener) {
        mql.addListener(onSchemeChange);
      }
    }

    document.querySelectorAll("[data-wrapped-device]").forEach(function (btn) {
      btn.addEventListener("click", function () {
        state.wrappedDevice = btn.getAttribute("data-wrapped-device");
        renderWrappedPlayground();
      });
    });

    document.querySelectorAll("[data-wrapped-period]").forEach(function (btn) {
      btn.addEventListener("click", function () {
        state.wrappedPeriod = btn.getAttribute("data-wrapped-period");
        renderWrappedPlayground();
      });
    });

    document.querySelectorAll("[data-wrapped-theme]").forEach(function (btn) {
      btn.addEventListener("click", function () {
        state.wrappedTheme = btn.getAttribute("data-wrapped-theme");
        renderWrappedPlayground();
      });
    });

    const svgBtn = document.getElementById("btn-download-svg");
    if (svgBtn) svgBtn.addEventListener("click", downloadWrappedSvg);

    const pngBtn = document.getElementById("btn-download-png");
    if (pngBtn) pngBtn.addEventListener("click", downloadWrappedPng);

    const sleepBtn = document.getElementById("btn-toggle-sleep");
    if (sleepBtn) {
      sleepBtn.addEventListener("click", function () {
        state.sleepMode = state.sleepMode === "awake" ? "sleeping" : "awake";
        renderSleepWidget();
      });
    }

    const tabButtons = Array.prototype.slice.call(document.querySelectorAll("[data-stack-tab]"));
    tabButtons.forEach(function (btn, idx) {
      btn.addEventListener("click", function () {
        state.activeStack = btn.getAttribute("data-stack-tab");
        renderStackPanel();
      });
      btn.addEventListener("keydown", function (ev) {
        let nextIdx = -1;
        if (ev.key === "ArrowRight") nextIdx = (idx + 1) % tabButtons.length;
        if (ev.key === "ArrowLeft") nextIdx = (idx - 1 + tabButtons.length) % tabButtons.length;
        if (ev.key === "Home") nextIdx = 0;
        if (ev.key === "End") nextIdx = tabButtons.length - 1;
        if (nextIdx >= 0) {
          ev.preventDefault();
          const target = tabButtons[nextIdx];
          state.activeStack = target.getAttribute("data-stack-tab");
          renderStackPanel();
          target.focus();
        }
      });
    });

    document.querySelectorAll(".btn-copy").forEach(function (btn) {
      btn.addEventListener("click", function () {
        const key = btn.getAttribute("data-copy-key");
        copySnippet(key, btn);
      });
    });

    const heroDemoCta = document.getElementById("hero-demo-cta");
    if (heroDemoCta) {
      heroDemoCta.addEventListener("click", function () {
        const copyBtn = document.querySelector('#demo-box [data-copy-key="heroDemo"]');
        if (copyBtn) {
          copySnippet("heroDemo", copyBtn);
        }
      });
    }
  }

  function init() {
    applyEcosystemLinks();

    const params = new URLSearchParams(window.location.search);
    const urlTheme = params.get("theme");
    const storedTheme = readStorage("muos-observer-theme");
    const initialTheme = (urlTheme === "light" || urlTheme === "dark" || urlTheme === "system")
      ? urlTheme
      : (storedTheme === "light" || storedTheme === "dark" || storedTheme === "system" ? storedTheme : "system");

    const urlLang = params.get("lang");
    const storedLang = readStorage("muos-observer-lang");
    let initialLang = "en";
    if (urlLang === "en" || urlLang === "ru") {
      initialLang = urlLang;
    } else if (storedLang === "en" || storedLang === "ru") {
      initialLang = storedLang;
    } else if (navigator.language && navigator.language.toLowerCase().indexOf("ru") === 0) {
      initialLang = "ru";
    }

    const codeDemo = document.getElementById("code-heroDemo");
    if (codeDemo) codeDemo.textContent = CODE_SNIPPETS.heroDemo;
    const codeMuxzip = document.getElementById("code-packMuxzip");
    if (codeMuxzip) codeMuxzip.textContent = CODE_SNIPPETS.packMuxzip;
    const codeProbe = document.getElementById("code-probeDump");
    if (codeProbe) codeProbe.textContent = CODE_SNIPPETS.probeDump;

    bindEvents();
    applyTheme(initialTheme, false);
    applyLanguage(initialLang, false);
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", init);
  } else {
    init();
  }
})();
