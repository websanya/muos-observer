/* ==========================================================================
   muos-observer GitHub Pages Interactive Client
   Zero dependencies, pure static JS
   ========================================================================== */

(function () {
  "use strict";

  /* __SITE_DATA_START__ */
  // Centralized links (synced with https://websanya.github.io/muos-neoretro/).
  const ECOSYSTEM_LINKS = {
    neoretroUrl: "https://websanya.github.io/muos-neoretro/",
    repoUrl: "https://github.com/websanya/muos-observer",
    releaseUrl: "https://github.com/websanya/muos-observer/releases/tag/v1.3.0",
    docsArchUrl: "https://github.com/websanya/muos-observer/blob/main/docs/ARCHITECTURE.md",
    docsPushUrl: "https://github.com/websanya/muos-observer/blob/main/docs/HTTPS-PUSH.md",
    docsDashboardsUrl: "https://github.com/websanya/muos-observer/blob/main/dashboards/README.md",
    licenseUrl: "https://github.com/websanya/muos-observer/blob/main/LICENSE"
  };

  const LOCALIZED_DOC_LINKS = {
    en: {
      neoretroUrl: "https://websanya.github.io/muos-neoretro/",
      docsArchUrl: "https://github.com/websanya/muos-observer/blob/main/docs/ARCHITECTURE.md",
      docsPushUrl: "https://github.com/websanya/muos-observer/blob/main/docs/HTTPS-PUSH.md",
      docsDashboardsUrl: "https://github.com/websanya/muos-observer/blob/main/dashboards/README.md"
    },
    ru: {
      neoretroUrl: "https://websanya.github.io/muos-neoretro/ru/",
      docsArchUrl: "https://github.com/websanya/muos-observer/blob/main/docs/ARCHITECTURE.ru.md",
      docsPushUrl: "https://github.com/websanya/muos-observer/blob/main/docs/HTTPS-PUSH.ru.md",
      docsDashboardsUrl: "https://github.com/websanya/muos-observer/blob/main/dashboards/README.ru.md"
    }
  };

  // Exact SVG card palettes matching internal/sink/httpserver/web.go in muos-observer v1.3.0.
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
      { text: 'muos_observer_info{version="1.3.0"} 1', cls: "" },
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
      { text: 'muos_observer_info{version="1.3.0"} 1', cls: "" },
      { text: 'muos_device_online{device="rg40xxh",model="rg40xx-h"} 0', cls: "" },
      { text: 'muos_device_valid{device="rg40xxh",model="rg40xx-h"} 0', cls: "" },
      { text: 'muos_device_source_clock_valid{device="rg40xxh",model="rg40xx-h"} 1', cls: "" },
      { text: 'muos_device_last_seen_timestamp_seconds{device="rg40xxh"} 1796376786', cls: "" },
      { text: 'muos_device_site_info{device="rg40xxh",site="home"} 1', cls: "" },
      { text: 'muos_device_error_info{device="rg40xxh",error_class="offline_timeout"} 1', cls: "prom-error" }
    ]
  };

  const CODE_SNIPPETS = {
    heroDemo: "docker run --rm -p 127.0.0.1:9477:9477 ghcr.io/websanya/muos-observer:1.3.0 demo",
    lanProbe: "muos-observer init -url http://192.168.1.50 -out ./config/config.yaml",
    packMuxzip:
      "muos-observer pack-muxzip \\\n" +
      "  -config ./config/config.yaml \\\n" +
      "  -device rg40xxh \\\n" +
      "  -base-url https://muos.example.com \\\n" +
      "  -out muos-observer-rg40xxh.muxzip",
    probeDump: "muos-observer probe -url http://192.168.1.50 -dump-sanitized ./muos-fixtures",
    stackWebui:
      "mkdir -p ./config ./state\n" +
      "docker run -d --name muos-observer \\\n" +
      "  --user \"$(id -u):$(id -g)\" \\\n" +
      "  -p 127.0.0.1:9477:9477 \\\n" +
      "  -v \"$PWD/config:/etc/muos-observer:ro\" \\\n" +
      "  -v \"$PWD/state:/var/lib/muos-observer\" \\\n" +
      "  ghcr.io/websanya/muos-observer:1.3.0",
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
    prometheus: "stackPrometheus",
    zabbix: "stackZabbix",
    pushloki: "stackPushLoki"
  };

  const VOLATILE_SLEEP_FIELDS = new Set(["battery", "socTemp", "wifi", "uptime"]);

  const COPY = {
    en: {
      meta: {
        title: "muos-observer | Playtime, Summary Cards & Sleep Stats for muOS",
        description: "Self-hosted playtime tracker for muOS Andromeda: 1080x1350 shareable summary cards (Wrapped style), RetroAchievements, sleep drain telemetry, and Prometheus/Grafana export."
      },
      ecosystemStrip: {
        label: "Companion theme",
        linkText: "NeoRetro Theme for muOS",
        releaseBadge: "v1.3.0",
        licenseBadge: "MIT License",
        privacyBadge: "Zero cloud"
      },
      nav: {
        links: {
          wrapped: "Preview",
          sleep: "Sleep",
          start: "Start",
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
        kicker: "muOS Andromeda 2606.0+, self-hosted",
        headline: "muos-observer: self-hosted playtime stats, summary cards, and battery tracking for muOS.",
        subhead: "A 12 MB Go binary or Docker container with local SQLite for muOS (MustardOS) 2606.0 Andromeda+ handhelds. Tracks unlimited playtime, syncs RetroAchievements, builds 1080x1350 Wrapped-style summary cards, and measures overnight sleep drain (%/h) with zero microSD writes.",
        facts: [
          "Cover art + RetroAchievements",
          "Zero microSD writes",
          "12 MB Go binary or Docker"
        ],
        ctaPrimary: "How to run it",
        ctaRepo: "View on GitHub",
        demoHintPrefix: "No handheld handy?",
        demoHintLink: "Try the 1-command Docker demo below.",
        copyButton: "Copy",
        copiedButton: "Copied"
      },
      wrappedPlayground: {
        eyebrow: "Interactive summary card",
        deviceLabel: "Handheld",
        periodLabel: "Period",
        styleLabel: "Card style",
        devices: {
          rg40xxh: "RG40XX H",
          rg35xxsp: "RG35XX SP",
          all: "All"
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
        downloadSvg: "SVG",
        downloadPng: "Download PNG, 1080x1350",
        syntheticNote: "Sample data matching muos-observer v1.3.0 output.",
        periodHistoryNote: "Period view counts dated sessions only. Legacy totals without session history are excluded."
      },
      highlights: [
        {
          tag: "Cards + RA",
          title: "Summary cards, box art, and RetroAchievements",
          body: "Builds 1080x1350 shareable playtime cards (Wrapped style) with game covers and unlocked, beaten, and mastered progress from RetroAchievements Web API v1."
        },
        {
          tag: "Sleep mode",
          title: "Honest battery drain graphs",
          body: "Measures overnight sleep drain in %/h with reboot and charging guards. Graphs pause cleanly while the handheld sleeps instead of plunging to 0%."
        },
        {
          tag: "Local first",
          title: "One binary, zero microSD wear",
          body: "Runs as a 12 MB static Go binary or Docker container with embedded SQLite. Reads handheld state from RAM only and never writes to the SD card."
        }
      ],
      sleepPlayground: {
        eyebrow: "Sleep battery telemetry",
        title: "Built for handhelds that spend most of the day asleep",
        subhead: "Retro handhelds drop Wi-Fi every time you press power. Toggle sleep mode to see how muos-observer avoids false alerts and zero-drop charts.",
        points: [
          {
            title: "Clean chart gaps instead of 0% drops",
            body: "Volatile gauges are omitted in Prometheus and discarded in Zabbix while sleeping."
          },
          {
            title: "Guarded sleep drain math",
            body: "Excludes reboots, charging cycles, and offline play before recording %/h sleep drain."
          },
          {
            title: "Safe on boards without an RTC",
            body: "Falls back to monotonic uptime when the handheld clock lags before NTP syncs."
          }
        ],
        widget: {
          title: "Live handheld state",
          deviceMeta: "rg40xxh, Anbernic RG40XX H, muOS 2606.0",
          toggleToSleep: "Simulate sleep",
          toggleToWake: "Wake up",
          statusOnline: "Online",
          statusSleeping: "Sleeping",
          fields: {
            battery: "Battery",
            socTemp: "SoC temp",
            wifi: "Wi-Fi",
            sleepDrain: "Last sleep drain",
            nowPlaying: "Now playing"
          },
          awakeValues: {
            battery: "84%, discharging",
            socTemp: "49.8°C",
            wifi: "-42 dBm",
            sleepDrain: "0.41%/h",
            nowPlaying: "Metroid Fusion on mgba"
          },
          sleepingValues: {
            battery: "omitted, last 84%",
            socTemp: "omitted",
            wifi: "omitted",
            sleepDrain: "0.41%/h",
            nowPlaying: "Idle, session closed"
          },
          sparklineTitle: "Battery percentage over 12 hours",
          sparklineAwakeBadge: "84%",
          sparklineSleepBadge: "omitted",
          sparklineAwakeCaption: "Active telemetry at 84%. Polled every 20 seconds.",
          sparklineSleepCaption: "Volatile gauge omitted while sleeping; no false drop to 0%.",
          sparklineGapLabel: "SLEEP GAP",
          sparklineNeverZero: "0% never emitted",
          sparklineNowLabel: "now",
          metricsSummary: "Inspect raw GET /metrics output",
          metricsAwakeCount: "13 series",
          metricsSleepCount: "8 series",
          metricsAwakeAnnotation: "Handheld reachable and valid. All hardware gauges exported.",
          metricsSleepingAnnotation: "Volatile gauges omitted while sleeping. Presence, last seen timestamp, and offline class remain."
        }
      },
      start: {
        eyebrow: "Quick start",
        title: "Start in two steps",
        subhead: "Run a throwaway demo first to see the UI with fake data, or connect your real muOS handheld in a couple of minutes.",
        step1: {
          title: "Run muos-observer on your PC, Raspberry Pi, or NAS",
          tabs: {
            demo: {
              label: "Try demo (no handheld)",
              summary: "Starts a temporary in-memory server with sample handheld data, procedural cover art, and RetroAchievements. No config file and no handheld needed; stop it with Ctrl+C when done.",
              bullets: [
                "Runs locally on port 9477 and discards fake data on exit.",
                "Lets you click through the Web UI, summary card studio, and /metrics before editing YAML.",
                "Zero writes to your disk or handheld."
              ],
              snippetLabel: "Run the in-memory demo",
              snippetKey: "heroDemo",
              note: "Opens the live dashboard on /, summary cards on /wrapped, and Prometheus metrics on /metrics."
            },
            real: {
              label: "Run for your handheld",
              summary: "Run one container or the 12 MB static Go binary (Linux/macOS) with a minimal config.yaml. Embedded SQLite keeps your history on local storage (never NFS/SMB).",
              bullets: [
                "Mount the config directory (-v \"$PWD/config:/etc/muos-observer:ro\") so token_file/api_key_file stay accessible and editor atomic saves never break the mount.",
                "The image sets MUOS_OBSERVER_LISTEN=0.0.0.0:9477 automatically; publish -p 127.0.0.1:9477:9477 and run with --user \"$(id -u):$(id -g)\" (no chown 65532 needed).",
                "Native binary without Docker: run muos-observer init -url http://192.168.1.50 -sqlite ./state.db, then muos-observer doctor -config config.yaml and muos-observer run -config config.yaml."
              ],
              snippetLabel: "Run with persistent SQLite",
              snippetKey: "stackWebui",
              note: "Uses your host UID/GID for SQLite and artwork cache on local storage. Run live diagnostics first with docker run --rm --user \"$(id -u):$(id -g)\" -v \"$PWD/config:/etc/muos-observer:ro\" -v \"$PWD/state:/var/lib/muos-observer\" ghcr.io/websanya/muos-observer:1.3.0 doctor -config /etc/muos-observer/config.yaml."
            }
          }
        },
        step2: {
          title: "Connect your muOS handheld",
          muxzipSecurityNote: "Security warning: .muxzip embeds your per-device Bearer token (FAT/exFAT SD cards do not enforce 0600). Delete it from ARCHIVE/ right after install and never attach it to bug reports.",
          tabs: {
            lan: {
              label: "Home Wi-Fi (recommended)",
              summary: "At home, muos-observer polls the built-in muOS Web Dashboard over your local network. You install nothing on the handheld.",
              bullets: [
                "Turn on Web Dashboard in muOS Configuration.",
                "Run muos-observer init -url http://192.168.1.50 (or copy configs/quickstart.yaml) to detect serial/MAC identity and write a clean config.yaml.",
                "Verify end-to-end health, identity, clock skew, and temperature units with muos-observer doctor -config config.yaml."
              ],
              snippetLabel: "Auto-generate config.yaml from your handheld",
              snippetKey: "lanProbe",
              note: "Or run via Docker: docker run --rm --user \"$(id -u):$(id -g)\" -v \"$PWD/config:/out\" ghcr.io/websanya/muos-observer:1.3.0 init -url http://192.168.1.50 -sqlite /var/lib/muos-observer/state.db -out /out/config.yaml."
            },
            push: {
              label: "Travel HTTPS push (.muxzip)",
              summary: "For trips and hotel Wi-Fi without VPN, enable push.enabled, sinks.http.ingest.enabled, token_file, and an HTTPS reverse proxy, then build a private .muxzip and install via Archive Manager.",
              bullets: [
                "Copy the generated .muxzip to SD1/ARCHIVE/ or SD2/ARCHIVE/, install it in Archive Manager, then delete the .muxzip from ARCHIVE/.",
                "Enable Web Dashboard and User Init Scripts in muOS Configuration, then reboot.",
                "Optional: set sinks.http.ingest.listen to isolate /api/v1/ingest/* from / and /api/v1/*. Rotate a leaked token by updating token_file, restarting muos-observer, and installing a fresh .muxzip."
              ],
              snippetLabel: "Build the .muxzip archive on your server",
              snippetKey: "packMuxzip",
              note: "Use the binary from GitHub Releases or docker run --rm --user \"$(id -u):$(id -g)\" -v \"$PWD/config:/etc/muos-observer:ro\" -v \"$PWD:/out\" ghcr.io/websanya/muos-observer:1.3.0 pack-muxzip."
            }
          }
        }
      },
      stacks: {
        drawerTitle: "Already run Prometheus, Grafana, Zabbix, or Loki?",
        drawerSub: "Expand ready-to-use Compose presets, dashboards, and sink snippets.",
        tabs: [
          {
            id: "prometheus",
            label: "Prometheus and Grafana",
            audience: "Homelab preset",
            title: "Prometheus /metrics and standalone Grafana dashboard",
            summary: "Scrape hardware, battery, storage, and playtime gauges from /metrics while Grafana Infinity reads /api/v1/wrapped for game leaderboards.",
            bullets: [
              "Ships a three-container Compose stack with Prometheus, Grafana OSS 12.4, and Infinity.",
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
        drawerTitle: "Under the hood: handheld edge cases",
        drawerSub: "How muos-observer handles Wi-Fi drops, legacy folder renames, reused DHCP IPs, and low-cardinality labels.",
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
            label: "Storage and account",
            observer: "Local SQLite on your server, no account",
            retroshelf: "Hosted cloud server, account required",
            builtin: "JSON files on handheld microSD"
          },
          {
            label: "Summary cards and covers",
            observer: "1080x1350 SVG/PNG, cover art, 3 themes",
            retroshelf: "Web shelf and year in review",
            builtin: "None"
          },
          {
            label: "RetroAchievements",
            observer: "Built-in Web API v1 sync (unlocked, beaten, mastered)",
            retroshelf: "Not integrated",
            builtin: "Not tracked"
          },
          {
            label: "Sleep and active battery drain",
            observer: "Measured in %/h with reboot and charging guards",
            retroshelf: "Not tracked",
            builtin: "Not tracked"
          },
          {
            label: "Hardware telemetry (SoC, RAM, Wi-Fi)",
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
            label: "History and multi-device rollup",
            observer: "Unlimited SQLite rows across all handhelds",
            retroshelf: "Cloud retention, shared profile",
            builtin: "Last 50 sessions per game, per handheld"
          },
          {
            label: "Monitoring stacks and firmware",
            observer: "Prometheus, Grafana, Zabbix, Loki (muOS 2606.0+)",
            retroshelf: "Web only (muOS, OnionOS, Knulli, ROCKNIX, Android)",
            builtin: "Raw local JSON (stock muOS)"
          }
        ]
      },
      hardwareAndFaq: {
        hardwareTitle: "Tested hardware and compatibility",
        hardwareVerified: "Verified live so far on Anbernic RG 40XX H running muOS 2606.0_ANDROMEDA across single-SD, dual-SD, and .muxzip Archive Manager installs.",
        hardwareSupported: "Other muOS Andromeda 2606.0+ handhelds with Web Dashboard enabled expose the same /state/status.json, /state/detail.json, and /state/tracker.json API, though they have not been verified on live hardware yet.",
        probeTitle: "Capture redacted sample files for new firmware",
        probeNote: "Use the binary from GitHub Releases, or run via Docker (mkdir -p ./muos-fixtures && docker run --rm -u \"$(id -u):$(id -g)\" -v \"$PWD/muos-fixtures:/out\" ghcr.io/websanya/muos-observer:1.3.0 probe -url http://192.168.1.50 -dump-sanitized /out). Review the output files before posting publicly in case a newer muOS build introduces extra private fields.",
        faqTitle: "Common questions",
        faqItems: [
          {
            q: "How is muos-observer different from RetroShelf and the built-in muOS Activity Tracker?",
            a: "RetroShelf requires a hosted cloud account and focuses on game shelves without hardware telemetry, while the built-in muOS Activity Tracker keeps up to 50 sessions per game in JSON on your microSD card. muos-observer stores unlimited multi-handheld history in local SQLite, adds RetroAchievements Web API v1 sync and 1080x1350 shareable summary cards, and measures overnight sleep drain (%/h), SoC temperature, and Wi-Fi metrics via Prometheus, Grafana, Zabbix, and Loki."
          },
          {
            q: "Which muOS handhelds and firmware versions are supported?",
            a: "Verified live so far on an Anbernic RG 40XX H running muOS 2606.0_ANDROMEDA across single-SD, dual-SD, and .muxzip Archive Manager installs. Other muOS Andromeda 2606.0+ handhelds with Web Dashboard enabled expose the same /state/status.json, /state/detail.json, and /state/tracker.json API, though they have not been verified on live hardware yet."
          },
          {
            q: "Why do standard battery charts drop to 0% during sleep, and how does muos-observer measure sleep drain?",
            a: "Handhelds drop Wi-Fi while asleep, which makes standard pollers log 0% or offline alerts. muos-observer omits volatile Prometheus gauges (and discards them in Zabbix) while asleep, filters out reboots, charging cycles, and offline play, falls back to monotonic uptime on boards without an RTC, and computes true overnight drain in %/h."
          },
          {
            q: "How does RetroAchievements sync work?",
            a: "Add your username and Web API key under integrations.retroachievements in config.yaml. muos-observer matches played games on the server, caches unlocked, beaten, and mastered counts in SQLite, and shows them in both the Web UI and summary cards with zero extra load on the handheld."
          },
          {
            q: "Does muos-observer wear down my handheld microSD card?",
            a: "No. LAN pull installs nothing on the handheld. HTTPS push reads /run/muos/state in RAM and writes temporary gzip payloads only in /tmp tmpfs."
          },
          {
            q: "Do I need SSH access on the handheld to set up HTTPS push?",
            a: "No. Run muos-observer pack-muxzip on your server (binary from GitHub Releases or docker run --rm ghcr.io/websanya/muos-observer:1.3.0 pack-muxzip), copy the generated .muxzip to SD1/ARCHIVE/ or SD2/ARCHIVE/ on your SD card, and install the archive from Archive Manager."
          },
          {
            q: "Can muos-observer track sessions while I travel without a VPN on the handheld?",
            a: "Yes. HTTPS push sends 1 KB gzip payloads over port 443 to Nginx or Caddy. Offline play syncs up to 50 recent sessions per game from tracker.json on your next Wi-Fi connection."
          },
          {
            q: "What permissions does the Docker container need?",
            a: "Pass --user \"$(id -u):$(id -g)\" with a local ./state bind mount and mount the full ./config directory read-only (-v \"$PWD/config:/etc/muos-observer:ro\"). Keep SQLite state.db on local storage (never NFS/SMB), and pin by @sha256 digest from IMAGE_DIGEST.txt for reproducible updates."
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
        repoTitle: "muos-observer v1.3.0",
        repoBody: "Open source under the MIT License. Written in Go with pure-Go SQLite and zero runtime CGO dependencies.",
        links: {
          github: "GitHub repository",
          release: "Release v1.3.0",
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
        title: "muos-observer: статистика игр и телеметрия батареи для muOS",
        description: "Локальный трекер для muOS Andromeda без облака: итоговые карточки 1080x1350, RetroAchievements, разряд батареи во сне и экспорт в Prometheus/Grafana."
      },
      ecosystemStrip: {
        label: "Парный проект",
        linkText: "Тема NeoRetro для muOS",
        releaseBadge: "v1.3.0",
        licenseBadge: "Лицензия MIT",
        privacyBadge: "Без облака"
      },
      nav: {
        links: {
          wrapped: "Превью",
          sleep: "Сон и\u00a0батарея",
          start: "Запуск",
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
        kicker: "muOS Andromeda 2606.0+, локальный сервер",
        headline: "muos-observer: статистика игр, итоговые карточки и\u00a0контроль батареи для muOS.",
        subhead: "Локальный Go-сервис (бинарник 12 МБ или Docker) со встроенным SQLite для консолей на muOS (MustardOS) 2606.0 Andromeda+. Считает игровые сессии, подтягивает RetroAchievements, собирает итоговые карточки 1080x1350 (как Spotify Wrapped) и\u00a0измеряет разряд батареи во сне (%/ч) без записи на microSD консоли.",
        facts: [
          "Обложки + RetroAchievements",
          "Без записи на microSD",
          "Бинарник 12 МБ или Docker"
        ],
        ctaPrimary: "Как запустить",
        ctaRepo: "Открыть на GitHub",
        demoHintPrefix: "Нет консоли под рукой?",
        demoHintLink: "Попробуйте демо одной командой в\u00a0Docker.",
        copyButton: "Копировать",
        copiedButton: "Скопировано"
      },
      wrappedPlayground: {
        eyebrow: "Интерактивная карточка итогов",
        deviceLabel: "Консоль",
        periodLabel: "Период",
        styleLabel: "Стиль карточки",
        devices: {
          rg40xxh: "RG40XX H",
          rg35xxsp: "RG35XX SP",
          all: "Все"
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
        downloadSvg: "SVG",
        downloadPng: "Скачать PNG, 1080x1350",
        syntheticNote: "Тестовые данные в\u00a0формате muos-observer v1.3.0.",
        periodHistoryNote: "За выбранный период считаются только сессии с\u00a0датой. Старая суммарная статистика без истории сюда не попадает."
      },
      highlights: [
        {
          tag: "Итоги + RA",
          title: "Карточки итогов, обложки и\u00a0RetroAchievements",
          body: "Строит итоговые карточки 1080x1350 за месяц, год или все время (в\u00a0духе Spotify Wrapped), кеширует обложки игр и\u00a0подтягивает прогресс RetroAchievements через Web API v1."
        },
        {
          tag: "Режим сна",
          title: "Честные графики разряда батареи",
          body: "Считает ночной расход во сне в\u00a0%/ч с\u00a0защитой от перезагрузок и\u00a0зарядки. Пока консоль спит, график ставится на паузу вместо провала в\u00a00%."
        },
        {
          tag: "Локально",
          title: "Один бинарник, без износа microSD",
          body: "Запускается как статический бинарник на Go (12 МБ) или Docker-контейнер со встроенным SQLite. Читает состояние консоли только из RAM и\u00a0не пишет на SD-карту."
        }
      ],
      sleepPlayground: {
        eyebrow: "Режим сна и\u00a0батарея",
        title: "Рассчитан на консоли, которые большую часть времени спят",
        subhead: "Консоль отключает Wi-Fi при каждом нажатии кнопки питания. Переключите режим сна, чтобы увидеть, как muos-observer обходится без ложных тревог и\u00a0провалов на графиках.",
        points: [
          {
            title: "Паузы на графиках вместо провалов в\u00a00%",
            body: "Пока консоль спит, Prometheus не отдает текущие метрики, а\u00a0Zabbix отбрасывает пустые поля."
          },
          {
            title: "Расчет разряда с\u00a0проверкой условий",
            body: "Исключает перезагрузки, зарядку и\u00a0офлайн-игры перед записью расхода в\u00a0%/ч."
          },
          {
            title: "Защита плат без батарейки RTC",
            body: "Переходит на монотонный uptime, если часы консоли отстают до синхронизации NTP."
          }
        ],
        widget: {
          title: "Состояние консоли",
          deviceMeta: "rg40xxh, Anbernic RG40XX H, muOS 2606.0",
          toggleToSleep: "Перевести в\u00a0сон",
          toggleToWake: "Разбудить",
          statusOnline: "В\u00a0сети",
          statusSleeping: "Спит",
          fields: {
            battery: "Батарея",
            socTemp: "Температура SoC",
            wifi: "Сигнал Wi-Fi",
            sleepDrain: "Разряд во сне",
            nowPlaying: "Сейчас запущено"
          },
          awakeValues: {
            battery: "84%, разряд",
            socTemp: "49.8°C",
            wifi: "-42 дБм",
            sleepDrain: "0.41%/ч",
            nowPlaying: "Metroid Fusion, эмулятор mgba"
          },
          sleepingValues: {
            battery: "скрыто, было 84%",
            socTemp: "скрыто",
            wifi: "скрыто",
            sleepDrain: "0.41%/ч",
            nowPlaying: "Ожидание, сессия закрыта"
          },
          sparklineTitle: "Уровень батареи за 12 часов",
          sparklineAwakeBadge: "84%",
          sparklineSleepBadge: "скрыто",
          sparklineAwakeCaption: "Активная телеметрия: заряд 84%, опрос каждые 20 секунд.",
          sparklineSleepCaption: "Пока консоль спит, текущие метрики не отдаются, поэтому на графике нет падения до 0%.",
          sparklineGapLabel: "ПАУЗА ВО СНЕ",
          sparklineNeverZero: "0% не отдается",
          sparklineNowLabel: "сейчас",
          metricsSummary: "Показать сырой вывод GET /metrics",
          metricsAwakeCount: "13 серий",
          metricsSleepCount: "8 серий",
          metricsAwakeAnnotation: "Консоль в\u00a0сети, данные актуальны. Экспортируются все метрики железа.",
          metricsSleepingAnnotation: "В\u00a0режиме сна текущие метрики не выводятся. Остаются статус присутствия, время последнего отклика и\u00a0код причины."
        }
      },
      start: {
        eyebrow: "Быстрый старт",
        title: "Запуск за два шага",
        subhead: "Сначала можно открыть временное демо на тестовых данных, а\u00a0затем за пару минут подключить реальную консоль на muOS.",
        step1: {
          title: "Запустите muos-observer на ПК, Raspberry Pi или NAS",
          tabs: {
            demo: {
              label: "Демо (без консоли)",
              summary: "Поднимает временный сервер в\u00a0оперативной памяти с\u00a0тестовыми консолями, обложками и\u00a0RetroAchievements. Конфиг и\u00a0консоль не нужны, остановка по Ctrl+C.",
              bullets: [
                "Открывается локально на порту 9477 и\u00a0не сохраняет тестовые данные на диск.",
                "Можно покликать Web UI, конструктор итоговых карточек и\u00a0/metrics до настройки YAML.",
                "Никаких изменений в\u00a0системе и\u00a0на самой консоли."
              ],
              snippetLabel: "Запуск демо в\u00a0памяти",
              snippetKey: "heroDemo",
              note: "Откроются дашборд на /, итоговые карточки на /wrapped и\u00a0метрики Prometheus на /metrics."
            },
            real: {
              label: "Для своей консоли",
              summary: "Запустите один контейнер или статический бинарник на Go (12 МБ, Linux/macOS) с\u00a0минимальным config.yaml. Встроенный SQLite хранит историю на локальном диске (не на NFS/SMB).",
              bullets: [
                "Монтируйте весь каталог конфигурации (-v \"$PWD/config:/etc/muos-observer:ro\"), чтобы файлы token_file и\u00a0api_key_file были видны контейнеру и\u00a0редакторы не ломали bind-mount.",
                "В\u00a0образе уже задано MUOS_OBSERVER_LISTEN=0.0.0.0:9477; публикуйте -p 127.0.0.1:9477:9477 и\u00a0передавайте --user \"$(id -u):$(id -g)\" без chown 65532.",
                "Без Docker: запустите muos-observer init -url http://192.168.1.50 -sqlite ./state.db, затем muos-observer doctor -config config.yaml и\u00a0muos-observer run -config config.yaml."
              ],
              snippetLabel: "Запуск с\u00a0локальной базой SQLite",
              snippetKey: "stackWebui",
              note: "Использует ваш UID/GID для SQLite и\u00a0кеша обложек на локальном диске. Проверить установку целиком можно командой docker run --rm --user \"$(id -u):$(id -g)\" -v \"$PWD/config:/etc/muos-observer:ro\" -v \"$PWD/state:/var/lib/muos-observer\" ghcr.io/websanya/muos-observer:1.3.0 doctor -config /etc/muos-observer/config.yaml."
            }
          }
        },
        step2: {
          title: "Подключите консоль на muOS",
          muxzipSecurityNote: "Безопасность: внутри .muxzip лежит персональный Bearer-токен (FAT/exFAT на SD-карте не хранит права 0600). Удалите файл из ARCHIVE/ сразу после установки и\u00a0никогда не прикладывайте к\u00a0багрепортам.",
          tabs: {
            lan: {
              label: "Домашний Wi-Fi (проще)",
              summary: "Дома muos-observer сам опрашивает встроенный Web Dashboard в\u00a0muOS по локальной сети. На саму консоль ничего ставить не нужно.",
              bullets: [
                "Включите Web Dashboard в\u00a0настройках muOS.",
                "Запустите muos-observer init -url http://192.168.1.50 (или скопируйте configs/quickstart.yaml), чтобы считать serial/MAC и\u00a0создать готовый config.yaml.",
                "Проверьте доступность, identity, расхождение часов и\u00a0единицы температуры командой muos-observer doctor -config config.yaml."
              ],
              snippetLabel: "Генерация config.yaml по живому опросу консоли",
              snippetKey: "lanProbe",
              note: "Или через Docker: docker run --rm --user \"$(id -u):$(id -g)\" -v \"$PWD/config:/out\" ghcr.io/websanya/muos-observer:1.3.0 init -url http://192.168.1.50 -sqlite /var/lib/muos-observer/state.db -out /out/config.yaml."
            },
            push: {
              label: "HTTPS-пуш в\u00a0поездках (.muxzip)",
              summary: "Для поездок без VPN включите push.enabled, sinks.http.ingest.enabled, token_file и\u00a0HTTPS-прокси, соберите приватный .muxzip и\u00a0установите его через Archive Manager.",
              bullets: [
                "Скопируйте .muxzip в\u00a0SD1/ARCHIVE/ или SD2/ARCHIVE/, установите через Archive Manager и\u00a0сразу удалите архив из ARCHIVE/.",
                "Включите Web Dashboard и\u00a0User Init Scripts в\u00a0настройках muOS, затем перезагрузите консоль.",
                "Опционально: задайте sinks.http.ingest.listen для изоляции /api/v1/ingest/* от / и\u00a0/api/v1/*. Ротация токена: обновите token_file, перезапустите сервис и\u00a0установите новый .muxzip."
              ],
              snippetLabel: "Сборка архива .muxzip на сервере",
              snippetKey: "packMuxzip",
              note: "Используйте бинарник из GitHub Releases или docker run --rm --user \"$(id -u):$(id -g)\" -v \"$PWD/config:/etc/muos-observer:ro\" -v \"$PWD:/out\" ghcr.io/websanya/muos-observer:1.3.0 pack-muxzip."
            }
          }
        }
      },
      stacks: {
        drawerTitle: "Уже используете Prometheus, Grafana, Zabbix или Loki?",
        drawerSub: "Откройте готовые пресеты Docker Compose, дашборды и\u00a0фрагменты конфига.",
        tabs: [
          {
            id: "prometheus",
            label: "Prometheus и\u00a0Grafana",
            audience: "Домашняя лаборатория",
            title: "Метрики Prometheus на /metrics и\u00a0дашборд Grafana",
            summary: "Prometheus собирает метрики батареи, температуры, накопителей и\u00a0времени в\u00a0играх, а\u00a0плагин Infinity берет топ игр из /api/v1/wrapped.",
            bullets: [
              "Стек Docker Compose из трех контейнеров: Prometheus, Grafana OSS 12.4 и\u00a0плагин Infinity.",
              "Шаблон grafana-prometheus-only.json импортируется без доработок.",
              "Названия игр, IP-адреса, имена хостов и\u00a0Wi-Fi SSID не попадают в\u00a0лейблы метрик."
            ],
            snippetLabel: "Конфиг и\u00a0стек Docker Compose",
            presetNote: "presets/grafana-prometheus-docker/"
          },
          {
            id: "zabbix",
            label: "Zabbix и\u00a0Loki",
            audience: "Полный мониторинг",
            title: "Обнаружение устройств в\u00a0Zabbix Agent 2 и\u00a0отправка событий через Alloy",
            summary: "Атомарный снимок muos.json для Zabbix 7 и\u00a08 работает в\u00a0паре с\u00a0журналом JSONL (права 0640, с\u00a0поддержкой logrotate), который Grafana Alloy передает в\u00a0Loki.",
            bullets: [
              "Шаблон zabbix-template-muos-observer.yaml содержит правила отбрасывания пустых значений.",
              "Фиксирует события выхода в\u00a0сеть, сна, смены локации, запуска игр и\u00a0разряда в\u00a0режиме сна.",
              "Дашборд grafana-muos-observer.json объединяет данные из Zabbix, Loki и\u00a0Infinity."
            ],
            snippetLabel: "Systemd и\u00a0файловые приемники",
            presetNote: "presets/zabbix-alloy-systemd/"
          },
          {
            id: "pushloki",
            label: "Прямой Loki и\u00a0HTTPS-пуш",
            audience: "Поездки и\u00a0Docker",
            title: "Прямая отправка loki_http и\u00a0прием HTTPS за Nginx или Caddy",
            summary: "Демон отправляет сжатые события прямо в\u00a0Loki без Alloy, а\u00a0консоли в\u00a0поездках шлют данные по HTTPS на порт 443 через обратный прокси.",
            bullets: [
              "Наружу открывается только маршрут POST /api/v1/ingest/{device_id}.",
              "Определяет домашнюю сеть или мобильную точку доступа по шлюзу site_by_gateway.",
              "Опция wrapped_path выгружает статический JSON для изолированных сетей Grafana."
            ],
            snippetLabel: "Настройка push и\u00a0loki_http",
            presetNote: "presets/zabbix-loki-docker/ и\u00a0docs/HTTPS-PUSH.md"
          }
        ]
      },
      engineering: {
        drawerTitle: "Под капотом: особенности карманного железа",
        drawerSub: "Как muos-observer обрабатывает обрывы Wi-Fi, старые названия папок, смену DHCP IP и\u00a0лейблы метрик.",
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
            badge: "В\u00a0прошивке"
          }
        },
        rows: [
          {
            label: "Где хранятся данные и\u00a0аккаунт",
            observer: "Локальный SQLite на сервере, без аккаунта",
            retroshelf: "Облачный сервер, нужен аккаунт",
            builtin: "JSON-файлы на microSD консоли"
          },
          {
            label: "Итоговые карточки и\u00a0обложки",
            observer: "SVG/PNG 1080x1350, обложки, 3 темы",
            retroshelf: "Веб-полка и\u00a0итоги года",
            builtin: "Нет"
          },
          {
            label: "RetroAchievements",
            observer: "Встроенная синхронизация Web API v1 (открыто, пройдено, 100%)",
            retroshelf: "Не интегрировано",
            builtin: "Не отслеживается"
          },
          {
            label: "Разряд батареи во сне и\u00a0в\u00a0игре",
            observer: "Замер в\u00a0%/ч с\u00a0фильтрами перезагрузок и\u00a0зарядки",
            retroshelf: "Не отслеживается",
            builtin: "Не отслеживается"
          },
          {
            label: "Телеметрия железа (SoC, RAM, Wi-Fi)",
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
            label: "История сессий и\u00a0парк консолей",
            observer: "Без лимита в\u00a0SQLite по всем консолям",
            retroshelf: "Хранение в\u00a0облаке, общий профиль",
            builtin: "До 50 сессий на игру, отдельно на каждом устройстве"
          },
          {
            label: "Стеки мониторинга и\u00a0прошивки",
            observer: "Prometheus, Grafana, Zabbix, Loki (muOS 2606.0+)",
            retroshelf: "Только веб (muOS, OnionOS, Knulli, ROCKNIX, Android)",
            builtin: "Сырой локальный JSON (штатный muOS)"
          }
        ]
      },
      hardwareAndFaq: {
        hardwareTitle: "Проверенное железо и\u00a0совместимость",
        hardwareVerified: "На реальном железе работа пока проверена только на Anbernic RG 40XX H с\u00a0прошивкой muOS 2606.0_ANDROMEDA (одна и\u00a0две SD-карты, установка .muxzip через Archive Manager).",
        hardwareSupported: "Другие консоли на muOS Andromeda 2606.0+ с\u00a0включенным Web Dashboard используют тот же API /state/status.json, /state/detail.json и\u00a0/state/tracker.json, но на живом железе другие модели пока не проверялись.",
        probeTitle: "Сбор обезличенных файлов для новых прошивок",
        probeNote: "Запускайте бинарником из GitHub Releases или через Docker (mkdir -p ./muos-fixtures && docker run --rm -u \"$(id -u):$(id -g)\" -v \"$PWD/muos-fixtures:/out\" ghcr.io/websanya/muos-observer:1.3.0 probe -url http://192.168.1.50 -dump-sanitized /out). Проверьте созданные файлы перед публикацией, так как в\u00a0свежей версии muOS могут появиться новые приватные поля.",
        faqTitle: "Частые вопросы",
        faqItems: [
          {
            q: "Чем muos-observer отличается от RetroShelf и\u00a0встроенного muOS Activity Tracker?",
            a: "RetroShelf работает через облачный сервер с\u00a0аккаунтом и\u00a0не собирает телеметрию железа, а\u00a0встроенный muOS Activity Tracker хранит до 50 сессий на игру в\u00a0JSON на карте microSD. muos-observer держит неограниченную историю по парку консолей в\u00a0локальном SQLite, добавляет синхронизацию RetroAchievements и\u00a0итоговые карточки 1080x1350, а\u00a0также измеряет ночной разряд во сне (%/ч) и\u00a0температуру SoC с\u00a0выгрузкой в\u00a0Prometheus, Grafana, Zabbix и\u00a0Loki."
          },
          {
            q: "Какие консоли и\u00a0версии muOS поддерживаются?",
            a: "На реальном железе работа пока подтверждена только на Anbernic RG 40XX H с\u00a0прошивкой muOS 2606.0_ANDROMEDA (одна и\u00a0две карты SD, установка .muxzip через Archive Manager). Другие консоли на muOS Andromeda 2606.0+ с\u00a0включенным Web Dashboard используют тот же API /state/status.json, /state/detail.json и\u00a0/state/tracker.json, но на живом железе другие модели пока не проверялись."
          },
          {
            q: "Почему обычные графики батареи падают в\u00a00% во время сна и\u00a0как muos-observer считает разряд во сне?",
            a: "Во сне консоль отключает Wi-Fi, из-за чего обычные коллекторы рисуют обрыв до 0% и\u00a0ложные алерты. muos-observer во время сна не отдает волатильные метрики Prometheus (и\u00a0отбрасывает их в\u00a0Zabbix), отфильтровывает перезагрузки, зарядку и\u00a0офлайн-игру, опирается на монотонный uptime при отсутствии RTC и\u00a0считает честный ночной разряд в\u00a0%/ч."
          },
          {
            q: "Как работает синхронизация с\u00a0RetroAchievements?",
            a: "Укажите свой ник и\u00a0ключ Web API в\u00a0разделе integrations.retroachievements файла config.yaml. Сервер сам сопоставит сыгранные игры, сохранит открытые, пройденные и\u00a0закрытые на 100% наборы в\u00a0SQLite и\u00a0покажет их в\u00a0Web UI и\u00a0на итоговых карточках без нагрузки на консоль."
          },
          {
            q: "Не изнашивает ли трекер карту памяти microSD?",
            a: "Нет. В\u00a0режиме опроса по локальной сети на консоль ничего не ставится. Скрипт HTTPS-пуша читает /run/muos/state из оперативной памяти и\u00a0держит временные буферы только в\u00a0/tmp (tmpfs)."
          },
          {
            q: "Нужно ли подключаться к\u00a0консоли по SSH для настройки пуша?",
            a: "Нет. Запустите muos-observer pack-muxzip на сервере (бинарником из GitHub Releases или через docker run --rm ghcr.io/websanya/muos-observer:1.3.0 pack-muxzip), скопируйте готовый файл .muxzip в\u00a0папку SD1/ARCHIVE/ или SD2/ARCHIVE/ на карте памяти и\u00a0установите архив через Archive Manager."
          },
          {
            q: "Будут ли приходить данные в\u00a0поездках без VPN на консоли?",
            a: "Да. HTTPS-пуш отправляет сжатые запросы по 1 КБ на порт 443 через Nginx или Caddy. Офлайн-сессии (до 50 на игру) подтянутся из tracker.json при следующем подключении к\u00a0Wi-Fi."
          },
          {
            q: "Какие права нужны Docker-контейнеру на папку с\u00a0базой?",
            a: "Передавайте --user \"$(id -u):$(id -g)\" с\u00a0локальным каталогом ./state и\u00a0монтируйте весь каталог конфигурации (-v \"$PWD/config:/etc/muos-observer:ro\"). Храните SQLite state.db только на локальном диске (не на NFS/SMB), а\u00a0для воспроизводимости фиксируйте образ по @sha256 из IMAGE_DIGEST.txt."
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
        repoTitle: "muos-observer v1.3.0",
        repoBody: "Открытый код под лицензией MIT. Написан на Go со встроенным SQLite и\u00a0без зависимостей CGO в\u00a0рантайме.",
        links: {
          github: "Репозиторий GitHub",
          release: "Релиз v1.3.0",
          architecture: "Документация по архитектуре",
          httpsPush: "Настройка HTTPS-пуша",
          dashboards: "Дашборды и\u00a0шаблоны",
          license: "Лицензия MIT"
        },
        bottomNote: "muos-observer для muOS Andromeda 2606.0+. Без облачных аккаунтов."
      }
    }
  };
  /* __SITE_DATA_END__ */

  const state = {
    lang: document.documentElement.lang === "ru" ? "ru" : "en",
    themePref: "system",
    wrappedDevice: "rg40xxh",
    wrappedPeriod: "all",
    wrappedTheme: "midnight",
    sleepMode: "awake",
    runMode: "demo",
    connectMode: "lan",
    activeStack: "prometheus"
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
    document.documentElement.style.colorScheme = resolved;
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
      '  <text x="116" y="1120" fill="' + pal.mutedInk + '" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="17" letter-spacing="2">SLEEP DRAIN</text>\n' +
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

  function renderBulletList(listEl, items) {
    if (!listEl) return;
    const frag = document.createDocumentFragment();
    items.forEach(function (text) {
      const li = document.createElement("li");
      li.textContent = text;
      frag.appendChild(li);
    });
    listEl.replaceChildren(frag);
  }

  function resetCopyButton(btn, snippetKey) {
    if (!btn) return;
    btn.setAttribute("data-copy-key", snippetKey);
    const lbl = btn.querySelector(".copy-label");
    if (lbl) lbl.textContent = COPY[state.lang].hero.copyButton;
    btn.classList.remove("copied");
  }

  function renderRunPanel() {
    const step1 = COPY[state.lang].start.step1;
    const mode = state.runMode === "real" ? "real" : "demo";
    const tab = step1.tabs[mode] || step1.tabs.demo;

    document.querySelectorAll("[data-run-tab]").forEach(function (btn) {
      const selected = btn.getAttribute("data-run-tab") === mode;
      btn.setAttribute("aria-selected", selected ? "true" : "false");
      btn.setAttribute("tabindex", selected ? "0" : "-1");
    });

    const summaryEl = document.getElementById("run-summary");
    if (summaryEl) summaryEl.textContent = tab.summary;
    renderBulletList(document.getElementById("run-bullets"), tab.bullets);

    const snippetLabelEl = document.getElementById("run-snippet-label");
    if (snippetLabelEl) snippetLabelEl.textContent = tab.snippetLabel;
    const codeEl = document.getElementById("run-code");
    if (codeEl) codeEl.textContent = CODE_SNIPPETS[tab.snippetKey] || "";
    const noteEl = document.getElementById("run-note");
    if (noteEl) noteEl.textContent = tab.note;

    resetCopyButton(document.getElementById("run-copy-btn"), tab.snippetKey);
  }

  function renderConnectPanel() {
    const step2 = COPY[state.lang].start.step2;
    const mode = state.connectMode === "push" ? "push" : "lan";
    const tab = step2.tabs[mode] || step2.tabs.lan;

    document.querySelectorAll("[data-connect-tab]").forEach(function (btn) {
      const selected = btn.getAttribute("data-connect-tab") === mode;
      btn.setAttribute("aria-selected", selected ? "true" : "false");
      btn.setAttribute("tabindex", selected ? "0" : "-1");
    });

    const summaryEl = document.getElementById("connect-summary");
    if (summaryEl) summaryEl.textContent = tab.summary;
    renderBulletList(document.getElementById("connect-bullets"), tab.bullets);

    const secEl = document.getElementById("connect-security-note");
    if (secEl) secEl.hidden = mode !== "push";

    const snippetLabelEl = document.getElementById("connect-snippet-label");
    if (snippetLabelEl) snippetLabelEl.textContent = tab.snippetLabel;
    const codeEl = document.getElementById("connect-code");
    if (codeEl) codeEl.textContent = CODE_SNIPPETS[tab.snippetKey] || "";
    const noteEl = document.getElementById("connect-note");
    if (noteEl) noteEl.textContent = tab.note;

    resetCopyButton(document.getElementById("connect-copy-btn"), tab.snippetKey);
  }

  function renderStackPanel() {
    const tabs = COPY[state.lang].stacks.tabs;
    const active = tabs.find(function (t) { return t.id === state.activeStack; }) || tabs[0];
    const snippetKey = STACK_SNIPPET_MAP[active.id] || "stackPrometheus";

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

    renderBulletList(document.getElementById("stack-bullets"), active.bullets);
    resetCopyButton(document.getElementById("stack-copy-btn"), snippetKey);
  }

  function renderComparisonTable() {
    const tbody = document.getElementById("compare-tbody");
    if (!tbody) return;
    const rows = COPY[state.lang].comparison.rows;
    const frag = document.createDocumentFragment();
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

      frag.appendChild(tr);
    });
    tbody.replaceChildren(frag);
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
    const frag = document.createDocumentFragment();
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
      frag.appendChild(details);
    });
    list.replaceChildren(frag);
  }

  function hydrateInteractive(lang) {
    state.lang = lang === "ru" ? "ru" : "en";
    applyEcosystemLinks();
    renderWrappedPlayground();
    renderSleepWidget();
    renderRunPanel();
    renderConnectPanel();
    renderStackPanel();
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

    function bindTablist(selector, attr, onSelect) {
      const buttons = Array.prototype.slice.call(document.querySelectorAll(selector));
      buttons.forEach(function (btn, idx) {
        btn.addEventListener("click", function () {
          onSelect(btn.getAttribute(attr));
        });
        btn.addEventListener("keydown", function (ev) {
          let nextIdx = -1;
          if (ev.key === "ArrowRight") nextIdx = (idx + 1) % buttons.length;
          if (ev.key === "ArrowLeft") nextIdx = (idx - 1 + buttons.length) % buttons.length;
          if (ev.key === "Home") nextIdx = 0;
          if (ev.key === "End") nextIdx = buttons.length - 1;
          if (nextIdx >= 0) {
            ev.preventDefault();
            const target = buttons[nextIdx];
            onSelect(target.getAttribute(attr));
            target.focus();
          }
        });
      });
    }

    bindTablist("[data-run-tab]", "data-run-tab", function (mode) {
      state.runMode = mode;
      renderRunPanel();
    });

    bindTablist("[data-connect-tab]", "data-connect-tab", function (mode) {
      state.connectMode = mode;
      renderConnectPanel();
    });

    bindTablist("[data-stack-tab]", "data-stack-tab", function (tabId) {
      state.activeStack = tabId;
      renderStackPanel();
    });

    document.querySelectorAll(".btn-copy").forEach(function (btn) {
      btn.addEventListener("click", function () {
        const key = btn.getAttribute("data-copy-key");
        copySnippet(key, btn);
      });
    });

    const heroDemoLink = document.getElementById("hero-demo-link");
    if (heroDemoLink) {
      heroDemoLink.addEventListener("click", function () {
        state.runMode = "demo";
        renderRunPanel();
      });
    }
  }

  function init() {
    const pageLang = document.documentElement.lang === "ru" ? "ru" : "en";
    const params = new URLSearchParams(window.location.search);
    const urlLang = params.get("lang");
    if (urlLang === "ru" && pageLang !== "ru") {
      window.location.replace("ru/" + (window.location.hash || ""));
      return;
    }
    if (urlLang === "en" && pageLang === "ru") {
      window.location.replace("../" + (window.location.hash || ""));
      return;
    }

    applyEcosystemLinks();

    const urlTheme = params.get("theme");
    const storedTheme = readStorage("muos-observer-theme");
    const initialTheme = (urlTheme === "light" || urlTheme === "dark" || urlTheme === "system")
      ? urlTheme
      : (storedTheme === "light" || storedTheme === "dark" || storedTheme === "system" ? storedTheme : "system");

    const codeProbe = document.getElementById("code-probeDump");
    if (codeProbe) codeProbe.textContent = CODE_SNIPPETS.probeDump;

    bindEvents();
    applyTheme(initialTheme, false);
    hydrateInteractive(pageLang);
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", init);
  } else {
    init();
  }
})();
