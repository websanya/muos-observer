/* ==========================================================================
   muos-observer GitHub Pages Interactive Client
   Zero dependencies, pure static JS
   ========================================================================== */

(function () {
  "use strict";

  /* __SITE_DATA_START__ */
  const RELEASE = {
    version: "1.5.1",
    tag: "v1.5.1",
    date: "2026-12-29",
    image: "ghcr.io/websanya/muos-observer:1.5.1"
  };

  // Centralized links (synced with https://websanya.github.io/muos-neoretro/).
  const ECOSYSTEM_LINKS = {
    neoretroUrl: "https://websanya.github.io/muos-neoretro/",
    repoUrl: "https://github.com/websanya/muos-observer",
    releaseUrl: "https://github.com/websanya/muos-observer/releases/tag/" + RELEASE.tag,
    changelogUrl: "https://github.com/websanya/muos-observer/blob/main/CHANGELOG.md",
    quickstartUrl: "https://github.com/websanya/muos-observer/blob/main/configs/quickstart.yaml",
    docsArchUrl: "https://github.com/websanya/muos-observer/blob/main/docs/ARCHITECTURE.md",
    docsPushUrl: "https://github.com/websanya/muos-observer/blob/main/docs/HTTPS-PUSH.md",
    docsDashboardsUrl: "https://github.com/websanya/muos-observer/blob/main/dashboards/README.md",
    licenseUrl: "https://github.com/websanya/muos-observer/blob/main/LICENSE"
  };

  const LOCALIZED_DOC_LINKS = {
    en: {
      neoretroUrl: "https://websanya.github.io/muos-neoretro/",
      changelogUrl: "https://github.com/websanya/muos-observer/blob/main/CHANGELOG.md",
      docsArchUrl: "https://github.com/websanya/muos-observer/blob/main/docs/ARCHITECTURE.md",
      docsPushUrl: "https://github.com/websanya/muos-observer/blob/main/docs/HTTPS-PUSH.md",
      docsDashboardsUrl: "https://github.com/websanya/muos-observer/blob/main/dashboards/README.md"
    },
    ru: {
      neoretroUrl: "https://websanya.github.io/muos-neoretro/ru/",
      changelogUrl: "https://github.com/websanya/muos-observer/blob/main/CHANGELOG.ru.md",
      docsArchUrl: "https://github.com/websanya/muos-observer/blob/main/docs/ARCHITECTURE.ru.md",
      docsPushUrl: "https://github.com/websanya/muos-observer/blob/main/docs/HTTPS-PUSH.ru.md",
      docsDashboardsUrl: "https://github.com/websanya/muos-observer/blob/main/dashboards/README.ru.md"
    }
  };

  // Exact SVG card palettes matching internal/sink/httpserver/web.go in muos-observer.
  const CARD_PALETTES = {
    daylight: {
      bg0: "#f4ede0", bg1: "#efe6d6", bg2: "#e9dfd0",
      hasHardShadow: true, hardShadowFill: "#272038",
      cardFill: "#fffdf7", cardOpacity: "1",
      cardStroke: "#272038", cardStrokeW: "4", cardRx: 28,
      bar0: "#e64d56", bar1: "#2d68d8", bar2: "#28a89a",
      brandAccent: "#b8283a",
      periodFill: "#272038", periodStroke: "#272038", periodInk: "#fff7e8",
      deviceInk: "#5d536d", heroInk: "#1f1930", mutedInk: "#5d536d",
      tileFill: "#ede3d1", tileOpacity: "1", tileStroke: "#272038", tileStrokeW: "2.5",
      longestInk: "#166d62",
      topFill: "#fdf1ee", topOpacity: "1", topStroke: "#272038", topStrokeW: "3",
      topLabelInk: "#b8283a", topMetaInk: "#4f4661",
      trackFill: "#e9dfd0",
      sysNameInk: "#1f1930", sysHrsInk: "#272038",
      sysBarColors: ["#e64d56", "#2d68d8", "#28a89a"],
      stripFill: "#ede3d1", stripOpacity: "1",
      drainInk: "#8a5200", suspendsInk: "#2253b5", siteInk: "#166d62",
      raFill: "#ede3d1", raStroke: "#272038", raInk: "#1f1930", raLabelInk: "#b8283a",
      footerInk: "#5d536d"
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
      footerInk: "#94a3b8"
    }
  };

  // Literal canonical system strings match muOS Andromeda tracker.json and cmd/muos-observer/demo.go.
  const WRAPPED_DATA = {
    rg40xxh: {
      all: {
        deviceLabel: "Anbernic RG 40XX H",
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
        deviceLabel: "Anbernic RG 40XX H",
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
        sleepDrain: "0.37%/h",
        suspends: 9,
        favoriteSite: "home",
        sessionHistoryOnly: true
      },
      "30d": {
        deviceLabel: "Anbernic RG 40XX H",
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
        deviceLabel: "Anbernic RG 35XX SP (demo)",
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
        deviceLabel: "Anbernic RG 35XX SP (demo)",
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
        deviceLabel: "Anbernic RG 35XX SP (demo)",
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
        deviceLabel: "ALL HANDHELDS (demo)",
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
        sleepDrain: "0.36%/h",
        suspends: 40,
        favoriteSite: "home",
        sessionHistoryOnly: false
      },
      year: {
        deviceLabel: "ALL HANDHELDS (demo)",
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
        sleepDrain: "0.36%/h",
        suspends: 30,
        favoriteSite: "home",
        sessionHistoryOnly: true
      },
      "30d": {
        deviceLabel: "ALL HANDHELDS (demo)",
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
      { text: 'muos_observer_info{version="' + RELEASE.version + '"} 1', cls: "" },
      { text: 'muos_device_online{device="rg40xxh",model="rg40xx-h"} 1', cls: "" },
      { text: 'muos_device_valid{device="rg40xxh",model="rg40xx-h"} 1', cls: "" },
      { text: 'muos_device_source_clock_valid{device="rg40xxh",model="rg40xx-h"} 1', cls: "" },
      { text: 'muos_device_last_seen_timestamp_seconds{device="rg40xxh"} 1797240000', cls: "" },
      { text: 'muos_device_site_info{device="rg40xxh",site="home"} 1', cls: "" },
      { text: 'muos_device_playing{device="rg40xxh"} 1', cls: "prom-volatile" },
      { text: 'muos_battery_percent{device="rg40xxh"} 81', cls: "prom-volatile" },
      { text: 'muos_battery_charging{device="rg40xxh"} 0', cls: "prom-volatile" },
      { text: 'muos_runtime_cpu_temp_celsius{device="rg40xxh"} 49.8', cls: "prom-volatile" },
      { text: 'muos_network_wifi_signal_dbm{device="rg40xxh"} -42', cls: "prom-volatile" },
      { text: 'muos_analytics_play_drain_rate_pct_per_hour{device="rg40xxh"} 14.2', cls: "prom-volatile" }
    ],
    offline: [
      { text: "muos_observer_up 1", cls: "" },
      { text: 'muos_observer_info{version="' + RELEASE.version + '"} 1', cls: "" },
      { text: 'muos_device_online{device="rg40xxh",model="rg40xx-h"} 0', cls: "" },
      { text: 'muos_device_valid{device="rg40xxh",model="rg40xx-h"} 0', cls: "" },
      { text: 'muos_device_source_clock_valid{device="rg40xxh",model="rg40xx-h"} 1', cls: "" },
      { text: 'muos_device_last_seen_timestamp_seconds{device="rg40xxh"} 1797240000', cls: "" },
      { text: 'muos_device_site_info{device="rg40xxh",site="home"} 1', cls: "" },
      { text: 'muos_device_error_info{device="rg40xxh",error_class="offline_timeout"} 1', cls: "prom-error" }
    ],
    woke: [
      { text: "muos_observer_up 1", cls: "" },
      { text: 'muos_observer_info{version="' + RELEASE.version + '"} 1', cls: "" },
      { text: 'muos_device_online{device="rg40xxh",model="rg40xx-h"} 1', cls: "" },
      { text: 'muos_device_valid{device="rg40xxh",model="rg40xx-h"} 1', cls: "" },
      { text: 'muos_device_source_clock_valid{device="rg40xxh",model="rg40xx-h"} 1', cls: "" },
      { text: 'muos_device_last_seen_timestamp_seconds{device="rg40xxh"} 1797269520', cls: "" },
      { text: 'muos_device_site_info{device="rg40xxh",site="home"} 1', cls: "" },
      { text: 'muos_device_playing{device="rg40xxh"} 0', cls: "prom-volatile" },
      { text: 'muos_battery_percent{device="rg40xxh"} 81', cls: "prom-volatile" },
      { text: 'muos_battery_charging{device="rg40xxh"} 0', cls: "prom-volatile" },
      { text: 'muos_runtime_cpu_temp_celsius{device="rg40xxh"} 34.2', cls: "prom-volatile" },
      { text: 'muos_network_wifi_signal_dbm{device="rg40xxh"} -44', cls: "prom-volatile" },
      { text: 'muos_analytics_sleep_drain_rate_pct_per_hour{device="rg40xxh"} 0.37', cls: "prom-volatile" }
    ]
  };

  const CODE_SNIPPETS = {
    heroDemo:
      "docker run --rm -p 127.0.0.1:9477:9477 \\\n" +
      "  " + RELEASE.image + " demo",
    setupDocker:
      "mkdir -p ./config ./state\n\n" +
      "# Replace 192.0.2.50 with your handheld Wi-Fi IP\n" +
      "# 1. Generate config.yaml from your handheld (Web Dashboard ON)\n" +
      "docker run --rm --user \"$(id -u):$(id -g)\" \\\n" +
      "  -v \"$PWD/config:/out\" \\\n" +
      "  " + RELEASE.image + " init \\\n" +
      "  -url http://192.0.2.50 \\\n" +
      "  -sqlite /var/lib/muos-observer/state.db \\\n" +
      "  -out /out/config.yaml\n\n" +
      "# 2. Run live diagnostics before starting the daemon\n" +
      "docker run --rm --user \"$(id -u):$(id -g)\" \\\n" +
      "  -v \"$PWD/config:/etc/muos-observer:ro\" \\\n" +
      "  -v \"$PWD/state:/var/lib/muos-observer\" \\\n" +
      "  " + RELEASE.image + " doctor \\\n" +
      "  -config /etc/muos-observer/config.yaml\n\n" +
      "# 3. Start muos-observer with persistent SQLite\n" +
      "docker run -d --name muos-observer \\\n" +
      "  --user \"$(id -u):$(id -g)\" \\\n" +
      "  -p 127.0.0.1:9477:9477 \\\n" +
      "  --restart unless-stopped \\\n" +
      "  -v \"$PWD/config:/etc/muos-observer:ro\" \\\n" +
      "  -v \"$PWD/state:/var/lib/muos-observer\" \\\n" +
      "  " + RELEASE.image,
    setupNative:
      "mkdir -p ./config ./state\n\n" +
      "# Replace 192.0.2.50 with your handheld Wi-Fi IP\n" +
      "# 1. Probe handheld and write ./config/config.yaml\n" +
      "./muos-observer init \\\n" +
      "  -url http://192.0.2.50 \\\n" +
      "  -sqlite ./state/state.db \\\n" +
      "  -out ./config/config.yaml\n\n" +
      "# 2. Check handheld, database, clock, and temperature units\n" +
      "./muos-observer doctor -config ./config/config.yaml\n\n" +
      "# 3. Start the server (UI opens on http://127.0.0.1:9477/)\n" +
      "./muos-observer run -config ./config/config.yaml",
    lanVerify:
      "# Verify healthcheck endpoint once muos-observer is running\n" +
      "./muos-observer healthcheck -url http://127.0.0.1:9477/healthz\n\n" +
      "# Or re-run full live diagnostics via Docker\n" +
      "docker run --rm --user \"$(id -u):$(id -g)\" \\\n" +
      "  -v \"$PWD/config:/etc/muos-observer:ro\" \\\n" +
      "  -v \"$PWD/state:/var/lib/muos-observer\" \\\n" +
      "  " + RELEASE.image + " doctor \\\n" +
      "  -config /etc/muos-observer/config.yaml",
    packMuxzip:
      "# Run ONLY the block for your firmware (do not paste all three at once).\n" +
      "mkdir -p ./out\n\n" +
      "# Supernova 2612 (writes MUOS/hook/startup/)\n" +
      "./muos-observer pack-muxzip \\\n" +
      "  -target supernova \\\n" +
      "  -config ./config/config.yaml \\\n" +
      "  -device rg40xxh \\\n" +
      "  -base-url https://muos.example.com \\\n" +
      "  -out ./out/muos-observer-supernova-rg40xxh.muxzip\n\n" +
      "# Andromeda 2606 (writes MUOS/init/)\n" +
      "./muos-observer pack-muxzip \\\n" +
      "  -target andromeda \\\n" +
      "  -config ./config/config.yaml \\\n" +
      "  -device rg40xxh \\\n" +
      "  -base-url https://muos.example.com \\\n" +
      "  -out ./out/muos-observer-andromeda-rg40xxh.muxzip\n\n" +
      "# Docker example (Supernova 2612; change -target to andromeda on 2606)\n" +
      "docker run --rm --user \"$(id -u):$(id -g)\" \\\n" +
      "  -v \"$PWD/config:/etc/muos-observer:ro\" \\\n" +
      "  -v \"$PWD/out:/out\" \\\n" +
      "  " + RELEASE.image + " pack-muxzip \\\n" +
      "  -target supernova \\\n" +
      "  -config /etc/muos-observer/config.yaml \\\n" +
      "  -device rg40xxh \\\n" +
      "  -base-url https://muos.example.com \\\n" +
      "  -out /out/muos-observer-supernova-rg40xxh.muxzip",
    probeDump:
      "# Replace 192.0.2.50 with your handheld Wi-Fi IP\n" +
      "# Native binary\n" +
      "./muos-observer probe -url http://192.0.2.50 -dump-sanitized ./muos-fixtures\n\n" +
      "# Or via Docker\n" +
      "mkdir -p ./muos-fixtures\n" +
      "docker run --rm --user \"$(id -u):$(id -g)\" \\\n" +
      "  -v \"$PWD/muos-fixtures:/out\" \\\n" +
      "  " + RELEASE.image + " probe \\\n" +
      "  -url http://192.0.2.50 -dump-sanitized /out",
    stackHa:
      "sinks:\n" +
      "  mqtt:\n" +
      "    enabled: true\n" +
      "    # 127.0.0.1 is for native host runs; in Docker use your broker LAN IP or Compose service name\n" +
      "    broker: tcp://127.0.0.1:1883\n" +
      "    client_id: muos-observer\n" +
      "    discovery_prefix: homeassistant\n" +
      "    topic_prefix: muos_observer\n" +
      "    expire_after: 5m\n" +
      "    publish_game_title: false",
    stackPrometheusYaml:
      "sinks:\n" +
      "  http:\n" +
      "    enabled: true\n" +
      "    # Keep loopback on host; Docker sets MUOS_OBSERVER_LISTEN=0.0.0.0:9477.\n" +
      "    listen: 127.0.0.1:9477\n" +
      "    api:\n" +
      "      enabled: true\n" +
      "    metrics:\n" +
      "      enabled: true",
    stackPrometheusCompose:
      "docker compose \\\n" +
      "  -f presets/grafana-prometheus-docker/docker-compose.yml up -d",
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
      "    listen: 127.0.0.1:9477\n" +
      "    ingest:\n" +
      "      enabled: true\n" +
      "      # Separate listener for reverse proxy (isolates /api/v1/ingest/* from / and /api/v1/*)\n" +
      "      # For Docker split ingest set listen to 0.0.0.0:9478 and publish -p 127.0.0.1:9478:9478\n" +
      "      listen: 127.0.0.1:9478\n" +
      "  loki_http:\n" +
      "    enabled: true\n" +
      "    # For Docker replace 127.0.0.1 with the Loki LAN IP or Compose service name\n" +
      "    url: http://127.0.0.1:3100/loki/api/v1/push"
  };

  const STACK_SNIPPET_MAP = {
    ha: { primary: "stackHa" },
    prometheus: { primary: "stackPrometheusYaml", secondary: "stackPrometheusCompose" },
    zabbix: { primary: "stackZabbix" },
    pushloki: { primary: "stackPushLoki" }
  };

  const VOLATILE_SLEEP_FIELDS = new Set(["battery", "socTemp", "wifi"]);

  const COPY = {
    en: {
      meta: {
        title: "muos-observer | Playtime and battery drain on muOS handhelds",
        description: "Track playtime and sleep drain on muOS Andromeda and Supernova. Store data in SQLite, export game cards and send sensors to Home Assistant.",
      },
      seo: {
        swDesc: "Self-hosted Go service with embedded SQLite for muOS (MustardOS) Andromeda 2606 and Supernova 2612 handhelds. Tracks playtime, syncs RetroAchievements, builds 1080x1350 summary cards, classifies overnight sleep battery drain in Battery Lab, and exports to Home Assistant (MQTT), Prometheus, Grafana, Zabbix, and Loki.",
        swFeatures: [
          "Unlimited multi-handheld playtime history stored in local SQLite with no cloud account",
          "Battery Lab overnight sleep classification (confirmed_sleep, probable_sleep, offline_unknown, reboot, charging_interrupted, insufficient_data) with quantization bounds",
          "1080x1350 SVG and PNG summary cards with game covers and RetroAchievements Web API v1 sync",
          "Native zero-dependency MQTT 3.1.1 Home Assistant auto-discovery with two-tier availability",
          "LAN Web Dashboard polling with nothing installed on the handheld, plus optional /tmp-buffered HTTPS push (.muxzip) and split ingest listener",
          "Prometheus /metrics, Grafana Infinity presets, Zabbix templates, and Loki logs, plus init, doctor, and healthcheck CLI tools"
        ],
        swReq: "Linux or macOS host (static Go binary or Docker) and a muOS Andromeda 2606 or Supernova 2612 handheld with Web Dashboard enabled",
        os: "Linux, macOS, Docker (collects from muOS Andromeda 2606 and Supernova 2612)",
        subCategory: "Retro Gaming Telemetry, Battery Diagnostics, Home Assistant",
        ogAlt: "muos-observer for muOS Andromeda 2606 and Supernova 2612 showing a 1080x1350 summary card, RetroAchievements, and overnight battery tracking",
        wrappedAlt: "Sample 1080x1350 summary card generated by muos-observer for Anbernic RG40XX H with RetroAchievements and overnight sleep drain"
      },
      a11y: {
        skipLink: "Skip to main content",
        homeLink: "muos-observer home",
        projectMeta: "Release metadata",
        primaryNav: "Primary",
        languageNav: "Language",
        themeGroup: "Color theme",
        heroFacts: "Key properties",
        sleepStateGroup: "Battery Lab demo state",
        step1Tabs: "Installation method",
        step2Tabs: "Handheld connection",
        stackTabs: "Integrations and monitoring",
        compareRegion: "Comparison table",
        docsNav: "Documentation",
        copyDone: "Copied to clipboard",
        copyFailed: "Clipboard blocked. The command is selected so you can press Ctrl+C or Cmd+C.",
        zoomOpen: "Enlarge card",
        zoomClose: "Close preview",
        cardDialogTitle: "Summary card preview, 1080x1350"
      },
      ecosystemStrip: {
        label: "muOS Andromeda 2606 and Supernova 2612",
        releaseBadge: RELEASE.tag,
        licenseBadge: "MIT License",
        privacyBadge: "Local SQLite"
      },
      nav: {
        links: {
          wrapped: "Card",
          sleep: "Battery Lab",
          start: "Setup",
          stacks: "Integrations",
          compare: "Compare"
        },
        themeLabel: "Theme",
        themeOptions: {
          system: "System",
          light: "Light",
          dark: "Dark"
        },
        githubLabel: "GitHub"
      },
      hero: {
        kicker: "For muOS Andromeda 2606 and Supernova 2612 handhelds",
        headline: "Track your playtime and overnight battery drain on muOS",
        subhead: "Self-hosted service for your PC, Raspberry Pi, or NAS. Play history stays in local SQLite, and at home nothing is installed on your muOS handheld. Battery Lab separates confirmed sleep from unknown Wi-Fi gaps. The service also syncs RetroAchievements, exports 1080x1350 cards, and publishes Home Assistant sensors.",
        facts: [
          "Battery Lab sleep checks",
          "Home Assistant via MQTT",
          "Summary cards + RetroAchievements",
          "Nothing installed for LAN use"
        ],
        ctaPrimary: "Connect your handheld",
        ctaRepo: "View on GitHub",
        demoHintPrefix: "No handheld handy?",
        demoHintLink: "Try the 1-command Docker demo.",
        copyButton: "Copy",
        copiedButton: "Copied"
      },
      wrappedPlayground: {
        eyebrow: "Interactive summary card",
        deviceLabel: "Handheld",
        periodLabel: "Period",
        styleLabel: "Card style",
        devices: {
          rg40xxh: "RG 40XX H",
          rg35xxsp: "RG 35XX SP (demo)",
          all: "All (demo)"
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
        zoomButton: "Full size",
        downloadSvg: "SVG",
        downloadPng: "Download PNG",
        summaryTpl: "{device}, {period}. {hours} across {titles} games, top game {topGame}, sleep drain {drain}.",
        syntheticNote: "Sample 2026 data matching muos-observer " + RELEASE.tag + " output. Only Anbernic RG 40XX H is verified on live hardware.",
        periodHistoryNote: "Period view counts dated sessions only. Legacy totals without session history are excluded."
      },
      highlights: [
        {
          tag: "Battery Lab",
          title: "Confirmed sleep vs unknown gaps",
          body: "On Supernova, Battery Lab uses kernel sleep records to measure duration and battery drain. Wi-Fi gaps without evidence of sleep appear under excluded intervals."
        },
        {
          tag: "Home Assistant",
          title: "Native MQTT auto-discovery",
          body: "Point sinks.mqtt at your broker and sensors appear automatically. Live metrics mark unavailable while asleep, and your last sleep drain stays retained."
        },
        {
          tag: "Cards + RA",
          title: "Summary cards and RetroAchievements",
          body: "Builds 1080x1350 SVG and PNG summary cards with game covers and unlocked, beaten, and mastered counts from RetroAchievements Web API v1."
        }
      ],
      sleepPlayground: {
        eyebrow: "Battery Lab",
        title: "Overnight battery drain without false 0% drops",
        subhead: "Retro handhelds drop Wi-Fi the moment you press power. Switch between active play, offline gap, and wake-up to see how Battery Lab classifies the window.",
        points: [
          {
            title: "No 0% cliffs when Wi-Fi drops",
            body: "While the handheld is unreachable, muos-observer omits live battery and temperature gauges in Prometheus and marks live MQTT sensors unavailable."
          },
          {
            title: "Verdict happens after wake, not on timeout",
            body: "A missing Wi-Fi ping alone never proves sleep. After reconnect, Battery Lab checks uptime, clock, charging, and offline play before recording %/h with quantization bounds."
          },
          {
            title: "Works on boards without a hardware clock",
            body: "When the handheld clock resets before NTP syncs, Battery Lab falls back to monotonic uptime and flags low-confidence windows."
          }
        ],
        widget: {
          title: "Battery Lab state simulator",
          deviceMeta: "rg40xxh, Anbernic RG 40XX H, muOS 2606.0",
          states: {
            awake: "Playing",
            offline: "Wi-Fi dropped",
            woke: "Woke up"
          },
          statusLabels: {
            awake: "Online",
            offline: "Offline gap",
            woke: "confirmed_sleep"
          },
          fields: {
            battery: "Battery",
            socTemp: "SoC temp",
            wifi: "Wi-Fi",
            sleepDrain: "Battery Lab verdict",
            nowPlaying: "Activity"
          },
          stateValues: {
            awake: {
              battery: "81%, discharging",
              socTemp: "49.8°C",
              wifi: "-42 dBm",
              sleepDrain: "Active play, 14.2%/h",
              nowPlaying: "Metroid Fusion on mgba"
            },
            offline: {
              battery: "omitted (last 84%)",
              socTemp: "omitted",
              wifi: "omitted",
              sleepDrain: "Pending wake check (offline_timeout)",
              nowPlaying: "Unreachable, session closed"
            },
            woke: {
              battery: "81%, idle",
              socTemp: "34.2°C",
              wifi: "-44 dBm",
              sleepDrain: "0.37%/h (0.24–0.49%/h, confirmed_sleep)",
              nowPlaying: "8h 12m gap, no reboot or charge"
            }
          },
          sparklineTitle: "Battery level over the last 12 hours",
          sparklineBadges: {
            awake: "81% live",
            offline: "omitted",
            woke: "confirmed_sleep"
          },
          sparklineCaptions: {
            awake: "Live polling every 20 seconds while playing. Battery dropped from 94% to 81%.",
            offline: "Wi-Fi dropped 3 hours ago. No 0% value is emitted and sleep is not confirmed yet.",
            woke: "Handheld reconnected at 81% after an 8h 12m verified sleep window. Drain 0.37%/h (bounds 0.24–0.49%/h)."
          },
          sparklineGapLabel: "OFFLINE GAP",
          sparklineWokeLabel: "SLEEP (8h)",
          sparklineNeverZero: "0% never emitted",
          sparklineAxes: ["-12h", "-8h", "-3h", "now"],
          metricsSummary: "Inspect raw GET /metrics output",
          metricsAnnotations: {
            awake: "Handheld reachable and valid. All live hardware gauges are exported.",
            offline: "Volatile gauges are omitted while unreachable. Presence, last seen timestamp, and offline_timeout remain.",
            woke: "Handheld back online. Sleep drain rate is updated only after the gap passes reboot, charging, and play checks."
          }
        }
      },
      start: {
        eyebrow: "Setup",
        title: "Start with a demo or connect your handheld",
        subhead: "Try the throwaway Docker demo without a handheld, or set up your real device in order with init, doctor, and run.",
        step1: {
          title: "Prepare config and start muos-observer",
          tabs: {
            docker: {
              label: "Docker (recommended)",
              summary: "Creates ./config and ./state, generates config.yaml from your handheld, runs live diagnostics with doctor, and starts the container on http://127.0.0.1:9477/.",
              bullets: [
                "Enable Configuration -> Connectivity -> Web Services -> Web Dashboard on the handheld, keep it awake during init and doctor, and replace 192.0.2.50 with its Wi-Fi IP.",
                "Run init first so ./config/config.yaml exists before the container starts.",
                "Mount the full ./config directory read-only so token_file and api_key_file stay reachable across editor saves.",
                "Keep ./state on local storage (never NFS or SMB). Built-in Docker HEALTHCHECK calls muos-observer healthcheck automatically."
              ],
              snippetLabel: "Create config, check with doctor, and run in Docker",
              snippetKey: "setupDocker",
              note: "On the same machine open http://127.0.0.1:9477/ (Web UI, /wrapped cards, /api/v1/battery-lab sleep diagnostics). For a headless Raspberry Pi or NAS, publish -p SERVER_LAN_IP:9477:9477 or tunnel with ssh -L 9477:127.0.0.1:9477 user@server. The Web UI has no login screen, so never expose port 9477 to the internet."
            },
            native: {
              label: "Static binary (Linux / macOS)",
              summary: "Download the ~7 MB archive for Linux (amd64/arm64) or macOS (arm64) from GitHub Releases. Uses the same ./config/config.yaml path in every step.",
              bullets: [
                "Enable Configuration -> Connectivity -> Web Services -> Web Dashboard on the handheld, keep it awake, and replace 192.0.2.50 with its Wi-Fi IP.",
                "./muos-observer runs directly after extracting (the macOS build is arm64 Apple Silicon only). No Go runtime, no CGO, and no external database server needed.",
                "init detects your handheld serial and MAC from Web Dashboard automatically.",
                "doctor verifies SQLite writes, listener binding, clock skew, and SoC temperature units before you leave it running."
              ],
              snippetLabel: "Init, doctor, and run with the static binary",
              snippetKey: "setupNative",
              note: "Binds 127.0.0.1:9477 by default. Stop any running demo container on port 9477 before starting your real instance."
            },
            demo: {
              label: "Try demo (no handheld)",
              summary: "Starts a temporary in-memory server with sample handheld data, procedural cover art, Battery Lab history, and RetroAchievements. Stop it with Ctrl+C when done.",
              bullets: [
                "Opens at http://127.0.0.1:9477/ with no config file and no handheld.",
                "Discards all sample data on exit without creating SQLite files (Docker only downloads the image once).",
                "Stop the demo container before starting your real instance on port 9477."
              ],
              snippetLabel: "Run the in-memory Docker demo",
              snippetKey: "heroDemo",
              note: "Visit http://127.0.0.1:9477/ (Web UI), /wrapped (summary cards), and /metrics (Prometheus)."
            }
          }
        },
        step2: {
          title: "Choose how your handheld connects",
          muxzipSecurityNote: "The .muxzip archive contains your handheld Bearer token, and FAT/exFAT SD cards do not enforce Unix 0600 permissions. Delete the archive from ARCHIVE/ right after installing and never attach it to bug reports. If it leaks, rotate token_file, restart muos-observer, and install a new archive.",
          tabs: {
            lan: {
              label: "Home Wi-Fi (nothing on handheld)",
              summary: "At home, muos-observer polls the built-in muOS Web Dashboard over your local network. You install nothing on the handheld and nothing writes to its microSD card.",
              bullets: [
                "Turn on Web Dashboard in muOS Configuration -> Services.",
                "Your history stays on your computer. RetroAchievements sync is optional and only needs your RA Web API key.",
                "Check service health anytime with muos-observer healthcheck or re-run doctor."
              ],
              snippetLabel: "Verify a running server and handheld link",
              snippetKey: "lanVerify",
              note: "No SSH and no background scripts on the handheld. Works across single-SD and dual-SD setups."
            },
            push: {
              label: "Travel HTTPS push (.muxzip)",
              summary: "On trips and hotel Wi-Fi without VPN, your handheld pushes small 1 KB gzip payloads over HTTPS port 443 through Nginx or Caddy. Install once via muOS Archive Manager.",
              bullets: [
                "Before packing, prepare a public HTTPS reverse proxy on port 443, a generated Bearer token, push.enabled and sinks.http.ingest.enabled, -device matching devices[].id, and point push.token_file at ./config/rg40xxh.token on a native host or /etc/muos-observer/rg40xxh.token in Docker.",
                "On Supernova 2612, always pack with -target supernova, because a 2606 init/ archive uses a legacy init handler that moves the directory and can overwrite other startup files on Supernova 2612.",
                "Enable Web Dashboard plus Configuration -> General Settings -> Advanced -> User Hook Scripts on 2612 (User Init Scripts on 2606).",
                "Copy the generated .muxzip to SD1/ARCHIVE/ or SD2/ARCHIVE/, install it in Archive Manager, delete the .muxzip file immediately, and then reboot."
              ],
              snippetLabel: "Pack a private .muxzip archive (native or Docker)",
              snippetKey: "packMuxzip",
              note: "Replace https://muos.example.com with your own server URL. Each .muxzip contains your Bearer token, so delete the copy from ARCHIVE/ before rebooting."
            }
          }
        }
      },
      stacks: {
        drawerTitle: "Home Assistant, Prometheus, Grafana, Zabbix, or Loki",
        drawerSub: "Copy ready-to-use YAML snippets and Compose presets. The built-in Web UI works on its own without any of these.",
        tabs: [
          {
            id: "ha",
            label: "Home Assistant (MQTT)",
            audience: "Smart home",
            title: "Zero-dependency MQTT 3.1.1 auto-discovery",
            summary: "If you already run an MQTT broker, enable sinks.mqtt. With MQTT discovery on, Home Assistant adds battery, sleep drain, online status, and temperature sensors automatically.",
            bullets: [
              "Two-tier availability via LWT and expire_after marks live sensors unavailable while asleep while keeping your last sleep drain retained.",
              "publish_game_title defaults to false so active ROM titles stay off your MQTT broker unless you opt in.",
              "Supports tcp:// and tls:// brokers with password_file or password_env."
            ],
            snippetLabel: "Add sinks.mqtt to config.yaml",
            presetNote: "configs/muos-observer.example.yaml"
          },
          {
            id: "prometheus",
            label: "Prometheus and Grafana",
            audience: "Homelab metrics",
            title: "Prometheus /metrics and standalone Grafana dashboard",
            summary: "Scrape hardware, battery, storage, and playtime gauges from /metrics while the Grafana Infinity plugin reads /api/v1/wrapped for game leaderboards.",
            bullets: [
              "Ships a Compose stack with Prometheus and Grafana OSS 12.4 with the Infinity, Business Text, and Business Charts plugins pre-provisioned.",
              "Includes grafana-prometheus-only.json ready for import. Keep port 9477 on loopback or your private LAN (built-in UI and API have no login screen).",
              "Game titles, IPs, hostnames, and Wi-Fi SSIDs never enter Prometheus labels."
            ],
            snippetLabel: "1. Enable /metrics in config.yaml",
            secondarySnippetLabel: "2. Start the Compose stack",
            presetNote: "presets/grafana-prometheus-docker/"
          },
          {
            id: "zabbix",
            label: "Zabbix and Loki",
            audience: "Full monitoring",
            title: "Zabbix Agent 2 discovery and Alloy event shipping",
            summary: "Export atomic muos.json fleet snapshots for Zabbix 7 and 8 alongside logrotate-safe JSONL events tailed by Grafana Alloy into Loki.",
            bullets: [
              "Includes zabbix-template-muos-observer.yaml with null-value discard rules.",
              "Logs structured events for online, offline, site changes, game runs, and sleep drain.",
              "Includes grafana-muos-observer.json querying Zabbix, Loki, and Infinity together."
            ],
            snippetLabel: "Enable file sinks in config.yaml",
            presetNote: "presets/zabbix-alloy-systemd/"
          },
          {
            id: "pushloki",
            label: "Split ingest and Direct Loki",
            audience: "Roaming behind proxy",
            title: "Dedicated ingest listener and direct loki_http push",
            summary: "Bind sinks.http.ingest.listen to a separate port behind Nginx or Caddy so only POST /api/v1/ingest/{device_id} is reachable externally while your dashboard stays LAN-only.",
            bullets: [
              "Isolates /api/v1/ingest/* on its own port (such as 127.0.0.1:9478; publish a second -p in Docker if needed).",
              "Tags home, office, or hotspot locations automatically via site_by_gateway.",
              "Sends gzipped JSON events directly to Loki without running Alloy."
            ],
            snippetLabel: "Split ingest listener and loki_http config",
            presetNote: "docs/HTTPS-PUSH.md"
          }
        ]
      },
      engineering: {
        drawerTitle: "Under the hood, how handheld edge cases are handled",
        drawerSub: "Session deduplication, legacy folder names, brief Wi-Fi drops, DHCP identity checks, and allowlist redaction.",
        cards: [
          {
            tag: "SQLite",
            title: "Each session counts once",
            body: "Sessions from tracker.json insert by (device_id, game_key, start_at). Repeated pulls and travel pushes never double-count your playtime."
          },
          {
            tag: "Folders",
            title: "Legacy system folders stay merged",
            body: "Pre-Andromeda prefixes like FC and SFC map to full Andromeda system names automatically. Custom system_aliases override any rule."
          },
          {
            tag: "150s grace",
            title: "Short Wi-Fi drops don't split runs",
            body: "When signal drops, live status flips off right away while the active session stays open in SQLite for 150 seconds."
          },
          {
            tag: "Identity",
            title: "Reused DHCP IPs can't poison state",
            body: "Every startup, restart, and site switch verifies serial, MAC, hostname, or device fields from detail.json. Foreign hosts on a reused DHCP IP are rejected before writing telemetry."
          },
          {
            tag: "Labels",
            title: "Bounded metric cardinality",
            body: "Game titles, hostnames, LAN IPs, and Wi-Fi SSIDs stay in SQLite and never enter Prometheus, Loki, or Zabbix labels."
          },
          {
            tag: "Bug reports",
            title: "Strict allowlist fixture dumps",
            body: "probe -dump-sanitized writes status.json, detail.json, and tracker.json through a strict allowlist that keeps only safe telemetry fields and scrubs serials, MACs, IPs, SSIDs, and ROM titles."
          }
        ]
      },
      comparison: {
        eyebrow: "Comparison",
        title: "How muos-observer compares",
        subhead: "Storage, battery diagnostics, and integrations across three ways to track muOS play (as of December 2026).",
        scrollHint: "Swipe horizontally to compare all columns.",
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
            name: "muOS built-in tracker alone",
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
            observer: "Optional Web API v1 sync (unlocked, beaten, mastered)",
            retroshelf: "Not integrated",
            builtin: "Not tracked"
          },
          {
            label: "Sleep and active battery drain",
            observer: "Battery Lab sleep classes + bounds, active play %/h",
            retroshelf: "Not tracked",
            builtin: "Not tracked"
          },
          {
            label: "Hardware telemetry (SoC, RAM, Wi-Fi)",
            observer: "Live metrics and SQLite history",
            retroshelf: "Not tracked",
            builtin: "Live Web Dashboard only"
          },
          {
            label: "Handheld microSD writes",
            observer: "LAN polling adds no SD writes; HTTPS push buffers in /tmp",
            retroshelf: "Depends on client sync",
            builtin: "Writes tracker files to SD card"
          },
          {
            label: "History and multi-device rollup",
            observer: "Unlimited SQLite rows across all handhelds",
            retroshelf: "Cloud retention, shared profile",
            builtin: "Recent sessions per game, per handheld"
          },
          {
            label: "Integrations and firmware",
            observer: "Home Assistant (MQTT), Prometheus, Grafana, Zabbix, Loki (muOS 2606 and 2612)",
            retroshelf: "Web only (muOS, OnionOS, Knulli, ROCKNIX, Android)",
            builtin: "Raw local JSON (stock muOS)"
          }
        ]
      },
      hardwareAndFaq: {
        hardwareTitle: "Tested hardware and scope",
        hardwareVerified: "Verified on Anbernic RG40XX H with Andromeda 2606 (1 or 2 SD cards) and Supernova 2612 (2 SD cards, HTTPS push via hook/startup/).",
        hardwareSupported: "Enable Web Dashboard on the handheld. Other muOS 2606 and 2612 handhelds are expected to work but have not been tested on hardware yet.",
        nonGoalsTitle: "What muos-observer doesn't do",
        nonGoalsBody: "It isn't a cloud service, doesn't sync saves or ROMs, and doesn't ship built-in user login for the web UI (keep port 9477 on loopback or your private LAN, and isolate public push on sinks.http.ingest.listen).",
        probeTitle: "Capture allowlist-sanitized files for another handheld",
        probeNote: "Strict allowlist redaction strips unknown keys, serials, MACs, SSIDs, IPs, and ROM names. Still skim the output files before posting to a public issue.",
        faqTitle: "Common questions",
        faqItems: [
          {
            q: "How is muos-observer different from RetroShelf and the built-in muOS Activity Tracker?",
            a: "RetroShelf is a hosted cloud service with an account and no hardware telemetry, while the built-in muOS Activity Tracker stores recent sessions per game in JSON on your microSD card. muos-observer keeps unlimited multi-handheld history in local SQLite, adds Battery Lab overnight sleep diagnostics, RetroAchievements sync, 1080x1350 summary cards, and native Home Assistant (MQTT), Prometheus, Grafana, Zabbix, and Loki outputs."
          },
          {
            q: "Which muOS handhelds and firmware versions work?",
            a: "Tested on Anbernic RG40XX H with Andromeda 2606 (1 or 2 SD cards) and Supernova 2612 (2 SD cards, HTTPS push from hook/startup/). Other muOS 2606 and 2612 handhelds with Web Dashboard enabled are expected to work, though they are untested on hardware so far."
          },
          {
            q: "How does Battery Lab tell real sleep apart from a Wi-Fi drop or reboot?",
            a: "While the handheld is unreachable, muos-observer omits live battery gauges so charts never drop to 0%, and it doesn't call the gap sleep until the handheld reconnects. On wake, Battery Lab checks monotonic uptime, clock sanity, charging events, and offline play sessions, then tags the gap as confirmed_sleep, probable_sleep, offline_unknown, reboot, charging_interrupted, or insufficient_data with quantization bounds."
          },
          {
            q: "Does it work with Home Assistant without Prometheus or Grafana?",
            a: "Yes. Enable sinks.mqtt in config.yaml and point it at your MQTT broker. With MQTT discovery enabled, Home Assistant creates battery, sleep drain, temperature, and online sensors automatically, with no extra exporter or database required."
          },
          {
            q: "How does RetroAchievements sync work?",
            a: "Add your username and Web API key under integrations.retroachievements in config.yaml. muos-observer matches played games on your server, caches unlocked, beaten, and mastered counts in SQLite, and displays them in the Web UI and summary cards without adding load to the handheld."
          },
          {
            q: "Does muos-observer wear down my handheld microSD card?",
            a: "LAN polling installs nothing on the handheld and doesn't write to the SD card. Travel HTTPS push installs one small script once via Archive Manager, reads /run/muos/state in RAM, and buffers temporary payloads only in /tmp (tmpfs)."
          },
          {
            q: "Do I need SSH access on the handheld to set up travel HTTPS push?",
            a: "No. Run pack-muxzip on your server and pass -target supernova on 2612, because the default init/ archives can overwrite other startup files on Supernova. Enable Web Dashboard and Configuration -> General Settings -> Advanced -> User Hook Scripts on 2612 (User Init Scripts on 2606), install via Archive Manager, and delete the archive right away because it contains your token."
          },
          {
            q: "What permissions does the Docker container need?",
            a: "Create ./config and ./state first, pass --user \"$(id -u):$(id -g)\", mount ./state read-write on local storage (never NFS or SMB), and mount ./config read-only at /etc/muos-observer:ro. Pin releases by @sha256 digest from IMAGE_DIGEST.txt for reproducible updates."
          }
        ]
      },
      footer: {
        ecosystemCard: {
          kicker: "Companion project",
          title: "NeoRetro Theme for muOS",
          body: "Dark and light themes for all 5 muOS resolutions that share the same Daylight paper and Midnight plum palettes as this dashboard.",
          cta: "Open NeoRetro for muOS"
        },
        repoTitle: "muos-observer " + RELEASE.tag,
        repoBody: "Open source under the MIT License. Written in Go with pure-Go SQLite and no runtime CGO dependencies.",
        authorPrefix: "Built by",
        authorName: "Alexander Goncharov (websanya)",
        links: {
          github: "GitHub repository",
          release: "Release " + RELEASE.tag,
          changelog: "Changelog",
          architecture: "Architecture docs",
          httpsPush: "HTTPS push guide",
          dashboards: "Dashboards and templates",
          license: "MIT license"
        },
        bottomNote: "muos-observer " + RELEASE.tag + " for muOS Andromeda 2606 and Supernova 2612. Local-first, no cloud account."
      }
    },
    ru: {
      meta: {
        title: "muos-observer | История игр и расход батареи на muOS",
        description: "Следите за временем в играх и расходом батареи во сне на muOS Andromeda и Supernova. Храните данные в SQLite и передавайте их в Home Assistant.",
      },
      seo: {
        swDesc: "Локальный Go-сервис со встроенным SQLite для консолей на muOS (MustardOS) Andromeda 2606 и Supernova 2612. Хранит историю игр, синхронизирует RetroAchievements, собирает итоговые карточки 1080x1350, проверяет ночной разряд в Battery Lab и отправляет данные в Home Assistant (MQTT), Prometheus, Grafana, Zabbix и Loki.",
        swFeatures: [
          "История игр в локальном SQLite по всем консолям без облачного аккаунта",
          "Battery Lab с классификацией ночного разряда (confirmed_sleep, probable_sleep, offline_unknown, reboot, charging_interrupted, insufficient_data) и границами точности",
          "Итоговые карточки 1080x1350 (SVG/PNG) с обложками игр и синхронизацией RetroAchievements Web API v1",
          "Встроенный MQTT 3.1.1 с автообнаружением датчиков Home Assistant и двухуровневой доступностью",
          "Опрос Web Dashboard по домашней сети без установки софта на консоль, плюс опциональный HTTPS-пуш (.muxzip) с буфером в /tmp и отдельным портом приема",
          "Метрики Prometheus /metrics, пресеты Grafana Infinity, шаблоны Zabbix, логи Loki и команды init, doctor, healthcheck"
        ],
        swReq: "Компьютер, Raspberry Pi или NAS на Linux или macOS (статический бинарник Go или Docker) и консоль на muOS Andromeda 2606 или Supernova 2612 с включенным Web Dashboard",
        os: "Linux, macOS, Docker (сбор данных с muOS Andromeda 2606 и Supernova 2612)",
        subCategory: "Телеметрия ретро-консолей, диагностика батареи, Home Assistant",
        ogAlt: "muos-observer для muOS Andromeda 2606 и Supernova 2612, итоговая карточка 1080x1350, RetroAchievements и ночной разряд батареи",
        wrappedAlt: "Пример итоговой карточки 1080x1350 из muos-observer для Anbernic RG40XX H с прогрессом RetroAchievements и расходом во сне"
      },
      a11y: {
        skipLink: "Перейти к основному содержимому",
        homeLink: "На главную muos-observer",
        projectMeta: "Сведения о релизе",
        primaryNav: "Основная",
        languageNav: "Язык",
        themeGroup: "Цветовая тема",
        heroFacts: "Главные особенности",
        sleepStateGroup: "Состояние симулятора Battery Lab",
        step1Tabs: "Способ запуска",
        step2Tabs: "Подключение консоли",
        stackTabs: "Интеграции и мониторинг",
        compareRegion: "Таблица сравнения",
        docsNav: "Документация",
        copyDone: "Скопировано в буфер обмена",
        copyFailed: "Браузер заблокировал буфер обмена. Команда выделена, нажмите Ctrl+C или Cmd+C.",
        zoomOpen: "Увеличить карточку",
        zoomClose: "Закрыть просмотр",
        cardDialogTitle: "Просмотр итоговой карточки, 1080x1350"
      },
      ecosystemStrip: {
        label: "muOS Andromeda 2606 and Supernova 2612",
        releaseBadge: RELEASE.tag,
        licenseBadge: "Лицензия MIT",
        privacyBadge: "Локальный SQLite"
      },
      nav: {
        links: {
          wrapped: "Карточка",
          sleep: "Battery Lab",
          start: "Запуск",
          stacks: "Интеграции",
          compare: "Сравнение"
        },
        themeLabel: "Тема",
        themeOptions: {
          system: "Система",
          light: "Светлая",
          dark: "Темная"
        },
        githubLabel: "GitHub"
      },
      hero: {
        kicker: "Для портативок на muOS Andromeda 2606 и Supernova 2612",
        headline: "История игр и\u00a0ночной разряд батареи на\u00a0muOS",
        subhead: "Сервис для вашего компьютера, Raspberry Pi или NAS. История игр хранится в\u00a0локальном SQLite, а\u00a0дома на консоль на muOS ничего ставить не нужно. Battery Lab отличает подтвержденный сон от неизвестных перерывов. Сервис также подтягивает RetroAchievements, собирает карточки 1080x1350 и\u00a0передает показания в\u00a0Home Assistant.",
        facts: [
          "Battery Lab для ночного сна",
          "Home Assistant по MQTT",
          "Итоговые карточки + RetroAchievements",
          "Дома ничего ставить на консоль не нужно"
        ],
        ctaPrimary: "Подключить консоль",
        ctaRepo: "Открыть на GitHub",
        demoHintPrefix: "Нет консоли под рукой?",
        demoHintLink: "Попробуйте демо в\u00a0Docker одной командой.",
        copyButton: "Копировать",
        copiedButton: "Скопировано"
      },
      wrappedPlayground: {
        eyebrow: "Интерактивная итоговая карточка",
        deviceLabel: "Консоль",
        periodLabel: "Период",
        styleLabel: "Стиль карточки",
        devices: {
          rg40xxh: "RG 40XX H",
          rg35xxsp: "RG 35XX SP (демо)",
          all: "Все (демо)"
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
        zoomButton: "Крупнее",
        downloadSvg: "SVG",
        downloadPng: "Скачать PNG",
        summaryTpl: "{device}, {period}. {hours} в\u00a0{titles} играх, лидер {topGame}, расход во сне {drain}.",
        syntheticNote: "Тестовые данные 2026 года в\u00a0формате muos-observer " + RELEASE.tag + ". На живом железе проверена только Anbernic RG 40XX H.",
        periodHistoryNote: "За выбранный период считаются только сессии с\u00a0датой. Старая суммарная статистика без истории сюда не попадает."
      },
      highlights: [
        {
          tag: "Battery Lab",
          title: "Подтвержденный сон вместо догадок",
          body: "На Supernova Battery Lab берет длительность сна и заряд из журнала ядра. При обрыве Wi-Fi без подтвержденного сна интервал можно найти в исключенных замерах."
        },
        {
          tag: "Home Assistant",
          title: "Датчики по MQTT из коробки",
          body: "Укажите свой MQTT-брокер в\u00a0sinks.mqtt, и\u00a0датчики появятся в\u00a0Home Assistant сами. Пока консоль спит, текущие датчики переходят в\u00a0unavailable, а\u00a0последний расход во сне остается сохраненным."
        },
        {
          tag: "Карточки + RA",
          title: "Итоговые карточки и\u00a0RetroAchievements",
          body: "Собирает итоговые карточки 1080x1350 в\u00a0SVG и\u00a0PNG с\u00a0обложками игр и\u00a0счетчиками открытых, пройденных и\u00a0закрытых на 100% наборов из RetroAchievements Web API v1."
        }
      ],
      sleepPlayground: {
        eyebrow: "Battery Lab",
        title: "Как менялся заряд за ночь без ложных провалов в\u00a00%",
        subhead: "Консоль отключает Wi-Fi сразу после нажатия кнопки питания. Переключите состояние от игры к\u00a0потере сети и\u00a0пробуждению, чтобы увидеть логику Battery Lab.",
        points: [
          {
            title: "Без обрыва в\u00a00%, когда пропадает Wi-Fi",
            body: "Пока консоль не отвечает, muos-observer не отдает текущие метрики батареи и\u00a0температуры в\u00a0Prometheus и\u00a0переводит живые датчики MQTT в\u00a0unavailable."
          },
          {
            title: "Оценка появляется после пробуждения, а\u00a0не по таймауту",
            body: "Пропавший Wi-Fi сам по себе не доказывает сон. После возвращения в\u00a0сеть Battery Lab проверяет uptime, часы, зарядку и\u00a0сессии без сети, а\u00a0затем считает %/ч с\u00a0границами погрешности."
          },
          {
            title: "Работает на платах без часов реального времени",
            body: "Если системные часы консоли сбились до синхронизации по сети, расчет опирается на монотонный uptime и\u00a0отмечает точность оценки."
          }
        ],
        widget: {
          title: "Симулятор состояний Battery Lab",
          deviceMeta: "rg40xxh, Anbernic RG 40XX H, muOS 2606.0",
          states: {
            awake: "Игра",
            offline: "Пропал Wi-Fi",
            woke: "Проснулась"
          },
          statusLabels: {
            awake: "В\u00a0сети",
            offline: "Нет связи",
            woke: "confirmed_sleep"
          },
          fields: {
            battery: "Батарея",
            socTemp: "Температура SoC",
            wifi: "Сигнал Wi-Fi",
            sleepDrain: "Оценка Battery Lab",
            nowPlaying: "Состояние"
          },
          stateValues: {
            awake: {
              battery: "81%, разряд",
              socTemp: "49,8\u00a0°C",
              wifi: "-42\u00a0дБм",
              sleepDrain: "Активная игра, 14,2\u00a0%/ч",
              nowPlaying: "Metroid Fusion, эмулятор mgba"
            },
            offline: {
              battery: "скрыто (было 84%)",
              socTemp: "скрыто",
              wifi: "скрыто",
              sleepDrain: "Ждет пробуждения (offline_timeout)",
              nowPlaying: "Не отвечает, сессия закрыта"
            },
            woke: {
              battery: "81%, простой",
              socTemp: "34,2\u00a0°C",
              wifi: "-44\u00a0дБм",
              sleepDrain: "0,37\u00a0%/ч (0,24–0,49\u00a0%/ч, confirmed_sleep)",
              nowPlaying: "Перерыв 8 ч 12 мин, без перезагрузки и\u00a0зарядки"
            }
          },
          sparklineTitle: "Заряд батареи за последние 12\u00a0часов",
          sparklineBadges: {
            awake: "81% в\u00a0сети",
            offline: "скрыто",
            woke: "confirmed_sleep"
          },
          sparklineCaptions: {
            awake: "Опрос каждые 20\u00a0секунд во время игры. Заряд снизился с\u00a094% до 81%.",
            offline: "Wi-Fi пропал 3\u00a0часа назад. Значение 0% не отдается, а\u00a0сон еще не подтвержден.",
            woke: "Консоль вернулась в\u00a0сеть с\u00a081% после подтвержденного сна на 8\u00a0ч 12\u00a0мин. Расход 0,37\u00a0%/ч (границы 0,24–0,49\u00a0%/ч)."
          },
          sparklineGapLabel: "НЕТ СВЯЗИ",
          sparklineWokeLabel: "СОН (8 Ч)",
          sparklineNeverZero: "0% не отдается",
          sparklineAxes: ["-12ч", "-8ч", "-3ч", "сейчас"],
          metricsSummary: "Показать сырой вывод GET /metrics",
          metricsAnnotations: {
            awake: "Консоль в\u00a0сети, данные актуальны. Экспортируются все метрики железа.",
            offline: "Пока связи нет, muos-observer не выводит текущие метрики. Остаются статус присутствия, время последнего отклика и\u00a0offline_timeout.",
            woke: "Консоль проснулась. Расход во сне обновляется только после проверки на перезагрузку, зарядку и\u00a0игру без сети."
          }
        }
      },
      start: {
        eyebrow: "Запуск",
        title: "Попробуйте демо или подключите свою консоль",
        subhead: "Можно открыть временное демо без консоли или сразу пройти рабочий запуск по шагам через init, doctor и\u00a0run.",
        step1: {
          title: "Создайте конфиг и\u00a0запустите muos-observer",
          tabs: {
            docker: {
              label: "Docker (рекомендуется)",
              summary: "Создает каталоги ./config и\u00a0./state, генерирует config.yaml по опросу консоли, проверяет все командой doctor и\u00a0запускает контейнер на http://127.0.0.1:9477/.",
              bullets: [
                "Включите на консоли Configuration -> Connectivity -> Web Services -> Web Dashboard, держите ее активной во время init и doctor и замените 192.0.2.50 на ее Wi-Fi IP.",
                "Сначала выполните init, чтобы ./config/config.yaml появился до старта контейнера.",
                "Монтируйте каталог ./config целиком в\u00a0режиме только чтения, чтобы контейнер видел файлы токенов и\u00a0ключей.",
                "Храните ./state на локальном диске (не на NFS или SMB). Встроенный HEALTHCHECK контейнера сам вызывает muos-observer healthcheck."
              ],
              snippetLabel: "Генерация конфига, проверка doctor и\u00a0запуск в\u00a0Docker",
              snippetKey: "setupDocker",
              note: "На том же компьютере откройте http://127.0.0.1:9477/ (Web UI, /wrapped карточки, /api/v1/battery-lab разбор сна). Для Raspberry Pi или NAS без монитора опубликуйте -p SERVER_LAN_IP:9477:9477 или пробросьте ssh -L 9477:127.0.0.1:9477 user@server. У Web UI нет экрана входа, поэтому порт 9477 никогда не выставляйте в интернет."
            },
            native: {
              label: "Бинарник (Linux / macOS)",
              summary: "Скачайте архив около 7\u00a0МБ под Linux (amd64/arm64) или macOS (arm64) из GitHub Releases. Во всех командах используется один путь ./config/config.yaml.",
              bullets: [
                "Включите на консоли Configuration -> Connectivity -> Web Services -> Web Dashboard, держите ее активной и замените 192.0.2.50 на ее Wi-Fi IP.",
                "./muos-observer работает напрямую после распаковки (macOS-сборка только arm64 Apple Silicon). Не требует установленного Go, CGO и\u00a0отдельной базы данных.",
                "Команда init сама считывает серийник и\u00a0MAC из Web Dashboard и\u00a0пишет готовый конфиг.",
                "Команда doctor проверяет запись в\u00a0SQLite, порт, расхождение часов и\u00a0единицы температуры SoC."
              ],
              snippetLabel: "Команды init, doctor и\u00a0run для бинарника",
              snippetKey: "setupNative",
              note: "По умолчанию слушает 127.0.0.1:9477. Если до этого запускали демо, остановите его, чтобы освободить порт 9477."
            },
            demo: {
              label: "Демо (без консоли)",
              summary: "Поднимает временный сервер в\u00a0оперативной памяти с\u00a0тестовыми данными, обложками, историей Battery Lab и\u00a0RetroAchievements. Остановка по Ctrl+C.",
              bullets: [
                "Открывается по адресу http://127.0.0.1:9477/ без файла конфигурации и\u00a0без консоли.",
                "Тестовые данные стираются при выходе и\u00a0не создают базу SQLite (Docker лишь один раз скачает образ).",
                "Перед запуском реального экземпляра остановите демо-контейнер, чтобы освободить порт 9477."
              ],
              snippetLabel: "Запуск демо в\u00a0Docker",
              snippetKey: "heroDemo",
              note: "Откройте http://127.0.0.1:9477/ (дашборд), /wrapped (карточки) и\u00a0/metrics (Prometheus)."
            }
          }
        },
        step2: {
          title: "Выберите способ подключения консоли",
          muxzipSecurityNote: "В архиве .muxzip лежит токен вашей консоли, а\u00a0SD-карты с\u00a0FAT/exFAT не хранят права 0600. Удалите архив из ARCHIVE/ сразу после установки и\u00a0не прикладывайте его к\u00a0отчету об ошибке. Если файл попал в\u00a0чужие руки, обновите token_file, перезапустите сервис и\u00a0установите новый архив.",
          tabs: {
            lan: {
              label: "Домашний Wi-Fi (ничего на консоль)",
              summary: "Дома muos-observer сам опрашивает встроенный Web Dashboard в\u00a0muOS по локальной сети. На саму консоль ничего ставить не нужно, и\u00a0на карту памяти ничего не пишется.",
              bullets: [
                "Включите Web Dashboard в\u00a0настройках muOS (Configuration -> Services).",
                "История хранится на вашем компьютере. Синхронизация с\u00a0RetroAchievements включается по желанию и\u00a0требует ключ Web API этого сервиса.",
                "Проверить состояние сервиса можно командой muos-observer healthcheck или повторным запуском doctor."
              ],
              snippetLabel: "Проверка живого сервиса и\u00a0связи с\u00a0консолью",
              snippetKey: "lanVerify",
              note: "Никакого SSH и\u00a0фоновых скриптов на консоли. Работает с\u00a0одной и\u00a0двумя картами SD."
            },
            push: {
              label: "HTTPS-пуш в\u00a0поездках (.muxzip)",
              summary: "В поездках без VPN консоль сама шлет сжатые пакеты около 1\u00a0КБ по HTTPS (порт 443) через ваш Nginx или Caddy. Архив ставится один раз через Archive Manager.",
              bullets: [
                "Заранее подготовьте публичный HTTPS-прокси на порту 443, сгенерированный Bearer-токен, включите push.enabled и sinks.http.ingest.enabled, проверьте совпадение -device с devices[].id и укажите в push.token_file путь ./config/rg40xxh.token для нативного запуска или /etc/muos-observer/rg40xxh.token в Docker.",
                "На Supernova 2612 всегда передавайте -target supernova, потому что архив init/ от 2606 использует старый init-обработчик, который переносит каталог и может перезаписать чужие файлы автозапуска на Supernova 2612.",
                "Включите Web Dashboard плюс Configuration -> General Settings -> Advanced -> User Hook Scripts на 2612 (User Init Scripts на 2606).",
                "Скопируйте .muxzip в\u00a0SD1/ARCHIVE/ или SD2/ARCHIVE/, установите через Archive Manager, сразу удалите архив с\u00a0карты и\u00a0затем перезагрузите консоль."
              ],
              snippetLabel: "Сборка приватного архива .muxzip (бинарник или Docker)",
              snippetKey: "packMuxzip",
              note: "Замените https://muos.example.com на адрес своего сервера. Внутри .muxzip лежит ваш Bearer-токен, поэтому удалите копию из ARCHIVE/ до перезагрузки."
            }
          }
        }
      },
      stacks: {
        drawerTitle: "Home Assistant, Prometheus, Grafana, Zabbix или Loki",
        drawerSub: "Готовые фрагменты конфига и\u00a0пресеты Docker Compose. Встроенный Web UI работает и\u00a0без них.",
        tabs: [
          {
            id: "ha",
            label: "Home Assistant (MQTT)",
            audience: "Умный дом",
            title: "Автообнаружение датчиков по MQTT 3.1.1 без зависимостей",
            summary: "Если у\u00a0вас уже есть MQTT-брокер, включите sinks.mqtt. При активном MQTT Discovery датчики батареи, разряда во сне, температуры и\u00a0присутствия появятся в\u00a0Home Assistant автоматически.",
            bullets: [
              "Связка LWT и\u00a0expire_after переводит текущие датчики в\u00a0unavailable во время сна, но сохраняет последний измеренный ночной разряд.",
              "Опция publish_game_title по умолчанию выключена, чтобы названия запущенных ROM не уходили в\u00a0брокер.",
              "Поддерживаются tcp:// и\u00a0tls:// с\u00a0чтением пароля из password_file или password_env."
            ],
            snippetLabel: "Добавьте sinks.mqtt в\u00a0config.yaml",
            presetNote: "configs/muos-observer.example.yaml"
          },
          {
            id: "prometheus",
            label: "Prometheus и\u00a0Grafana",
            audience: "Метрики",
            title: "Метрики Prometheus на /metrics и\u00a0дашборд Grafana",
            summary: "Prometheus собирает метрики батареи, температуры, накопителей и\u00a0времени в\u00a0играх, а\u00a0плагин Infinity берет топ игр из /api/v1/wrapped.",
            bullets: [
              "Готовый стек Docker Compose с\u00a0Prometheus и\u00a0Grafana OSS 12.4 с\u00a0предустановленными плагинами Infinity, Business Text и\u00a0Business Charts.",
              "Шаблон grafana-prometheus-only.json импортируется без доработок. Держите порт 9477 на 127.0.0.1 или в\u00a0домашней сети (во встроенном UI нет авторизации).",
              "Названия игр, IP-адреса, имена хостов и\u00a0Wi-Fi SSID не попадают в\u00a0лейблы метрик."
            ],
            snippetLabel: "1. Включите /metrics в\u00a0config.yaml",
            secondarySnippetLabel: "2. Запустите стек Docker Compose",
            presetNote: "presets/grafana-prometheus-docker/"
          },
          {
            id: "zabbix",
            label: "Zabbix и\u00a0Loki",
            audience: "Полный мониторинг",
            title: "Обнаружение устройств в\u00a0Zabbix Agent 2 и\u00a0события через Alloy",
            summary: "Атомарный снимок muos.json для Zabbix 7 и\u00a08 работает в\u00a0паре с\u00a0журналом JSONL (права 0640, с\u00a0поддержкой logrotate), который Grafana Alloy передает в\u00a0Loki.",
            bullets: [
              "Шаблон zabbix-template-muos-observer.yaml содержит правила отбрасывания пустых значений.",
              "Пишет структурированные события выхода в\u00a0сеть, перехода в\u00a0офлайн, смены локации, запуска игр и\u00a0разряда во сне.",
              "Дашборд grafana-muos-observer.json объединяет данные из Zabbix, Loki и\u00a0Infinity."
            ],
            snippetLabel: "Файловые приемники в\u00a0config.yaml",
            presetNote: "presets/zabbix-alloy-systemd/"
          },
          {
            id: "pushloki",
            label: "Раздельный ingest и\u00a0Loki",
            audience: "Поездки за прокси",
            title: "Отдельный порт приема пушей и\u00a0прямая отправка в\u00a0Loki",
            summary: "Вынесите sinks.http.ingest.listen на отдельный порт за Nginx или Caddy, чтобы наружу смотрел только POST /api/v1/ingest/{device_id}, а\u00a0веб-интерфейс оставался только дома.",
            bullets: [
              "Изолирует /api/v1/ingest/* на отдельном адресе (например 127.0.0.1:9478; в\u00a0Docker при необходимости пробросьте второй -p).",
              "Автоматически определяет дом, офис или мобильную точку по шлюзу site_by_gateway.",
              "Отправляет сжатые события напрямую в\u00a0Loki без Grafana Alloy."
            ],
            snippetLabel: "Раздельный ingest.listen и\u00a0loki_http",
            presetNote: "docs/HTTPS-PUSH.ru.md"
          }
        ]
      },
      engineering: {
        drawerTitle: "Под капотом, как обработаны особенности портативок",
        drawerSub: "Повторные сессии, старые названия папок, короткие обрывы Wi-Fi, смена DHCP-адресов и\u00a0обезличенные дампы.",
        cards: [
          {
            tag: "SQLite",
            title: "Одна сессия не попадет в\u00a0историю дважды",
            body: "Сессии из tracker.json сохраняются по ключу (device_id, game_key, start_at). Повторные опросы и\u00a0пуши не дублируют игровое время."
          },
          {
            tag: "Папки",
            title: "Как учитываются игры из старых папок",
            body: "Старые префиксы вроде FC и\u00a0SFC автоматически приводятся к\u00a0полным названиям систем Andromeda. Любое правило можно переопределить в\u00a0system_aliases."
          },
          {
            tag: "Буфер 150\u00a0с",
            title: "Что будет, если на минуту пропадет Wi-Fi",
            body: "При обрыве связи статус в\u00a0сети сразу падает в\u00a00, но открытая игровая сессия держится в\u00a0SQLite 150\u00a0секунд и\u00a0не дробится на две."
          },
          {
            tag: "Идентификация",
            title: "Другое устройство на том же IP не испортит базу",
            body: "При запуске, перезапуске и\u00a0смене сети сверяются serial, mac, hostname или device из detail.json. Чужой хост на переиспользованном DHCP-адресе отклоняется."
          },
          {
            tag: "Метрики",
            title: "Никаких лишних лейблов в\u00a0таймсериях",
            body: "Названия игр, SSID, IP-адреса и\u00a0имена хостов остаются только в\u00a0SQLite и\u00a0не раздувают метрики Prometheus, Loki и\u00a0Zabbix."
          },
          {
            tag: "Багрепорты",
            title: "Обезличенный дамп по строгому белому списку",
            body: "Команда probe -dump-sanitized пропускает status.json, detail.json и\u00a0tracker.json через строгий allowlist, оставляя только безопасные поля телеметрии и\u00a0убирая серийники, MAC, IP, SSID и\u00a0названия ROM."
          }
        ]
      },
      comparison: {
        eyebrow: "Сравнение",
        title: "Чем muos-observer отличается от аналогов",
        subhead: "Хранение истории, диагностика батареи и\u00a0интеграции в\u00a0трех способах учета игр на muOS (на декабрь 2026 года).",
        scrollHint: "Проведите по таблице вбок, чтобы увидеть все колонки.",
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
            name: "Только штатный трекер muOS",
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
            observer: "Опциональная синхронизация Web API v1 (открыто, пройдено, 100%)",
            retroshelf: "Не интегрировано",
            builtin: "Не отслеживается"
          },
          {
            label: "Разряд батареи во сне и\u00a0в\u00a0игре",
            observer: "Классы сна и\u00a0границы в\u00a0Battery Lab, расход в\u00a0игре (%/ч)",
            retroshelf: "Не отслеживается",
            builtin: "Не отслеживается"
          },
          {
            label: "Телеметрия железа (SoC, RAM, Wi-Fi)",
            observer: "Текущие метрики и\u00a0история в\u00a0SQLite",
            retroshelf: "Не отслеживается",
            builtin: "Только текущий экран Web Dashboard"
          },
          {
            label: "Запись на microSD консоли",
            observer: "Опрос по LAN не пишет на SD; HTTPS-пуш буферизует в\u00a0/tmp",
            retroshelf: "Зависит от клиента синхронизации",
            builtin: "Пишет файлы сессий на карту SD"
          },
          {
            label: "История сессий и\u00a0несколько консолей",
            observer: "Без лимита в\u00a0SQLite по всем консолям",
            retroshelf: "Хранение в\u00a0облаке, общий профиль",
            builtin: "Ограниченная история на игру, отдельно на каждом устройстве"
          },
          {
            label: "Интеграции и\u00a0прошивки",
            observer: "Home Assistant (MQTT), Prometheus, Grafana, Zabbix, Loki (muOS 2606 и 2612)",
            retroshelf: "Только веб (muOS, OnionOS, Knulli, ROCKNIX, Android)",
            builtin: "Сырой локальный JSON (штатный muOS)"
          }
        ]
      },
      hardwareAndFaq: {
        hardwareTitle: "Проверенное железо и\u00a0границы проекта",
        hardwareVerified: "Проверено на Anbernic RG40XX H с\u00a0Andromeda 2606 (1 или 2\u00a0карты SD) и\u00a0Supernova 2612 (2\u00a0карты SD, HTTPS-пуш через hook/startup/).",
        hardwareSupported: "Для сбора данных включите Web Dashboard. Другие консоли на muOS 2606 и\u00a02612 должны работать, но на железе пока не проверялись.",
        nonGoalsTitle: "Чего muos-observer не делает",
        nonGoalsBody: "Это не облачный сервис, он не синхронизирует сохранения и\u00a0ROM и\u00a0не содержит встроенного входа по паролю для веб-интерфейса (держите порт 9477 на 127.0.0.1 или в\u00a0домашней сети, а\u00a0внешний прием пушей выносите на sinks.http.ingest.listen).",
        probeTitle: "Сбор обезличенных файлов для другой консоли",
        probeNote: "Строгий allowlist вырезает неизвестные поля, серийники, MAC, SSID, IP и\u00a0названия ROM. Перед публикацией в\u00a0issue все равно бегло просмотрите получившиеся файлы.",
        faqTitle: "Частые вопросы",
        faqItems: [
          {
            q: "Чем muos-observer отличается от RetroShelf и\u00a0встроенного muOS Activity Tracker?",
            a: "RetroShelf работает через облачный сервер с\u00a0аккаунтом и\u00a0не собирает телеметрию железа, а\u00a0встроенный muOS Activity Tracker держит ограниченную историю по играм в\u00a0JSON на карте microSD. muos-observer хранит неограниченную историю по всем консолям в\u00a0локальном SQLite, добавляет диагностику сна Battery Lab, синхронизацию RetroAchievements, итоговые карточки 1080x1350 и\u00a0выгрузку в\u00a0Home Assistant (MQTT), Prometheus, Grafana, Zabbix и\u00a0Loki."
          },
          {
            q: "Какие консоли и\u00a0версии muOS работают?",
            a: "Проверено на Anbernic RG40XX H с\u00a0Andromeda 2606 (1 или 2\u00a0карты SD) и\u00a0Supernova 2612 (2\u00a0карты SD, HTTPS-пуш из hook/startup/). Другие консоли на muOS 2606 и\u00a02612 с включенным Web Dashboard должны работать, но на железе пока не проверялись."
          },
          {
            q: "Как Battery Lab отличает настоящий сон от пропавшего Wi-Fi или перезагрузки?",
            a: "Пока консоль не отвечает, muos-observer не отдает текущие метрики батареи, поэтому график не падает в\u00a00%, и\u00a0не называет перерыв сном заранее. После возвращения в\u00a0сеть Battery Lab сверяет монотонный uptime, часы, зарядку и\u00a0игровые сессии без сети, а\u00a0затем присваивает класс confirmed_sleep, probable_sleep, offline_unknown, reboot, charging_interrupted или insufficient_data с\u00a0границами погрешности."
          },
          {
            q: "Можно ли подключить Home Assistant без Prometheus и\u00a0Grafana?",
            a: "Да. Включите sinks.mqtt в\u00a0config.yaml и\u00a0укажите адрес вашего MQTT-брокера. При включенном MQTT Discovery Home Assistant сам создаст датчики батареи, ночного разряда, температуры и\u00a0присутствия без дополнительных экспортеров."
          },
          {
            q: "Как работает синхронизация с\u00a0RetroAchievements?",
            a: "Укажите свой ник и\u00a0ключ Web API в\u00a0разделе integrations.retroachievements файла config.yaml. Сервер сам сопоставит сыгранные игры, сохранит открытые, пройденные и\u00a0закрытые на 100% наборы в\u00a0SQLite и\u00a0покажет их в\u00a0Web UI и\u00a0на итоговых карточках без нагрузки на консоль."
          },
          {
            q: "Изнашивает ли трекер карту памяти microSD?",
            a: "В режиме опроса по домашней сети на консоль ничего не ставится и\u00a0на карту ничего не пишется. В режиме HTTPS-пуша один небольшой скрипт ставится разово через Archive Manager, читает /run/muos/state из RAM и\u00a0держит временные буферы только в\u00a0/tmp (tmpfs)."
          },
          {
            q: "Нужен ли SSH на консоли для настройки пуша в\u00a0поездках?",
            a: "Нет. Соберите архив на сервере через pack-muxzip и на 2612 передайте -target supernova, потому что архивы init/ по умолчанию могут перезаписать чужие файлы автозапуска на Supernova. Включите Web Dashboard и Configuration -> General Settings -> Advanced -> User Hook Scripts на 2612 (User Init Scripts на 2606), установите архив через Archive Manager и сразу удалите его с карты, поскольку в нем есть токен."
          },
          {
            q: "Какие права и\u00a0тома нужны Docker-контейнеру?",
            a: "Заранее создайте каталоги ./config и\u00a0./state, передайте --user \"$(id -u):$(id -g)\", смонтируйте ./state на локальный диск (не на NFS или SMB), а\u00a0./config подключите в\u00a0режиме только чтения в\u00a0/etc/muos-observer:ro. Для воспроизводимых обновлений фиксируйте образ по @sha256 из IMAGE_DIGEST.txt."
          }
        ]
      },
      footer: {
        ecosystemCard: {
          kicker: "Парный проект",
          title: "Тема NeoRetro для muOS",
          body: "Темная и\u00a0светлая темы под все 5\u00a0разрешений muOS в\u00a0тех же палитрах Daylight paper и\u00a0Midnight plum, что и\u00a0этот дашборд.",
          cta: "Открыть NeoRetro для muOS"
        },
        repoTitle: "muos-observer " + RELEASE.tag,
        repoBody: "Открытый исходный код под лицензией MIT. Написан на Go со встроенным SQLite без зависимостей CGO.",
        authorPrefix: "Автор",
        authorName: "Александр Гончаров (websanya)",
        links: {
          github: "Репозиторий на GitHub",
          release: "Релиз " + RELEASE.tag,
          changelog: "Список изменений",
          architecture: "Архитектура",
          httpsPush: "Настройка HTTPS-пуша",
          dashboards: "Дашборды и\u00a0шаблоны",
          license: "Лицензия MIT"
        },
        bottomNote: "muos-observer " + RELEASE.tag + " для muOS Andromeda 2606 и Supernova 2612. Локальное хранение без облака."
      }
    }
  };
  /* __SITE_DATA_END__ */

  const state = {
    lang: "en",
    themePref: "system",
    wrappedDevice: "rg40xxh",
    wrappedPeriod: "all",
    wrappedTheme: "midnight",
    wrappedHydrated: false,
    sleepMode: "awake",
    runMode: "docker",
    connectMode: "lan",
    activeStack: "ha"
  };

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

  function announceStatus(message) {
    const region = document.getElementById("sr-status");
    if (!region) return;
    region.textContent = "";
    window.setTimeout(function () {
      region.textContent = message;
    }, 30);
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

  function formatCardSummary(card) {
    const wp = COPY[state.lang].wrappedPlayground;
    return wp.summaryTpl
      .replace("{device}", card.deviceLabel)
      .replace("{period}", card.periodLabel)
      .replace("{hours}", card.totalHours)
      .replace("{titles}", String(card.totalTitles))
      .replace("{topGame}", card.topGameName)
      .replace("{drain}", card.sleepDrain);
  }

  function renderWrappedCardSVG(card, theme) {
    const pal = CARD_PALETTES[theme] || CARD_PALETTES.midnight;
    const hasArt = Boolean(card.topGameArt);
    const topGameTextX = hasArt ? 228 : 112;
    const ariaLabel = formatCardSummary(card);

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
      '<svg xmlns="http://www.w3.org/2000/svg" width="1080" height="1350" viewBox="0 0 1080 1350" role="img" aria-label="' + escXml(ariaLabel) + '">\n' +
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
    state.wrappedHydrated = true;
    const card = currentWrappedCard();
    const stage = document.getElementById("wrapped-svg-stage");
    if (stage) {
      replaceWithSvgMarkup(stage, renderWrappedCardSVG(card, state.wrappedTheme));
    }
    const summaryEl = document.getElementById("wrapped-summary-line");
    if (summaryEl) {
      summaryEl.textContent = formatCardSummary(card);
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

  function openCardZoomDialog() {
    const dialog = document.getElementById("wrapped-dialog");
    const body = document.getElementById("wrapped-dialog-stage");
    if (!dialog || !body) return;
    const card = currentWrappedCard();
    replaceWithSvgMarkup(body, renderWrappedCardSVG(card, state.wrappedTheme));
    if (typeof dialog.showModal === "function") {
      dialog.showModal();
    } else {
      dialog.setAttribute("open", "");
    }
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
    const filename = "muos-wrapped-" + state.wrappedDevice + "-" + state.wrappedPeriod + "-" + state.wrappedTheme + ".svg";
    const xml = '<?xml version="1.0" encoding="UTF-8"?>\n' + renderWrappedCardSVG(card, state.wrappedTheme);
    const blob = new Blob([xml], { type: "image/svg+xml;charset=utf-8" });
    triggerBlobDownload(blob, filename);
  }

  function downloadWrappedPng() {
    const card = currentWrappedCard();
    const filename = "muos-wrapped-" + state.wrappedDevice + "-" + state.wrappedPeriod + "-" + state.wrappedTheme + ".png";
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
            triggerBlobDownload(pngBlob, filename);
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

  function sparkX(hoursAgo) {
    return (504 - ((504 - 46) * hoursAgo) / 12).toFixed(1);
  }

  function sparkY(pct) {
    return (14 + ((100 - pct) * 90) / 100).toFixed(1);
  }

  function renderSparkline() {
    const container = document.getElementById("sparkline-container");
    if (!container) return;
    const wCopy = COPY[state.lang].sleepPlayground.widget;
    const mode = state.sleepMode;
    const isDark = document.documentElement.getAttribute("data-theme") === "dark";

    const gridCol = isDark ? "rgba(164,155,196,0.22)" : "rgba(39,32,56,0.18)";
    const textCol = isDark ? "#a49bc4" : "#5d536d";
    const lineCol = isDark ? "#4de2d8" : "#166d62";
    const gapCol = isDark ? "#ffd24d" : "#8a5200";
    const gapFill = isDark ? "rgba(255,210,77,0.12)" : "rgba(212,141,17,0.15)";
    const wokeFill = isDark ? "rgba(77,226,216,0.12)" : "rgba(22,109,98,0.12)";
    const zeroCol = isDark ? "#ff7394" : "#b8283a";

    // Exact linear time axis across 12h (x=46 at -12h .. x=504 at now).
    const prePoints = [
      [12, 94],
      [10, 91],
      [8, 88],
      [5.5, 86],
      [3, 84]
    ].map(function (pt) {
      return sparkX(pt[0]) + "," + sparkY(pt[1]);
    }).join(" ");

    const x3 = Number(sparkX(3));
    const y84 = Number(sparkY(84));
    let tailSegment = "";

    if (mode === "awake") {
      const activeTail = [
        [3, 84],
        [1.8, 83],
        [0.8, 82],
        [0, 81]
      ].map(function (pt) {
        return sparkX(pt[0]) + "," + sparkY(pt[1]);
      }).join(" ");
      tailSegment =
        '<polyline points="' + activeTail + '" fill="none" stroke="' + lineCol + '" stroke-width="3" stroke-linecap="square"/>' +
        '<rect x="' + (Number(sparkX(0)) - 5).toFixed(1) + '" y="' + (Number(sparkY(81)) - 5).toFixed(1) + '" width="10" height="10" fill="' + lineCol + '"/>';
    } else if (mode === "offline") {
      const gapW = (504 - x3).toFixed(1);
      const midX = (x3 + (504 - x3) / 2).toFixed(1);
      tailSegment =
        '<rect x="' + x3.toFixed(1) + '" y="14" width="' + gapW + '" height="90" fill="' + gapFill + '"/>' +
        '<line x1="' + x3.toFixed(1) + '" y1="14" x2="' + x3.toFixed(1) + '" y2="104" stroke="' + gapCol + '" stroke-width="1.5" stroke-dasharray="4 4"/>' +
        '<text x="' + midX + '" y="62" text-anchor="middle" fill="' + gapCol + '" font-family="JetBrains Mono, ui-monospace, monospace" font-size="11" font-weight="700">' + escXml(wCopy.sparklineGapLabel) + "</text>" +
        '<text x="' + midX + '" y="94" text-anchor="middle" fill="' + zeroCol + '" font-family="JetBrains Mono, ui-monospace, monospace" font-size="10" font-weight="600">' + escXml(wCopy.sparklineNeverZero) + "</text>";
    } else {
      const xWake = Number(sparkX(0.5));
      const yWake = Number(sparkY(81));
      const sleepW = (xWake - x3).toFixed(1);
      const midX = (x3 + (xWake - x3) / 2).toFixed(1);
      tailSegment =
        '<rect x="' + x3.toFixed(1) + '" y="14" width="' + sleepW + '" height="90" fill="' + wokeFill + '"/>' +
        '<line x1="' + x3.toFixed(1) + '" y1="14" x2="' + x3.toFixed(1) + '" y2="104" stroke="' + lineCol + '" stroke-width="1.5" stroke-dasharray="4 4"/>' +
        '<line x1="' + xWake.toFixed(1) + '" y1="14" x2="' + xWake.toFixed(1) + '" y2="104" stroke="' + lineCol + '" stroke-width="1.5" stroke-dasharray="4 4"/>' +
        '<text x="' + midX + '" y="64" text-anchor="middle" fill="' + lineCol + '" font-family="JetBrains Mono, ui-monospace, monospace" font-size="9" font-weight="700">' + escXml(wCopy.sparklineWokeLabel) + "</text>" +
        '<polyline points="' + xWake.toFixed(1) + "," + yWake.toFixed(1) + " 504," + yWake.toFixed(1) + '" fill="none" stroke="' + lineCol + '" stroke-width="3" stroke-linecap="square"/>' +
        '<rect x="499" y="' + (yWake - 5).toFixed(1) + '" width="10" height="10" fill="' + lineCol + '"/>';
    }

    replaceWithSvgMarkup(
      container,
      '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 520 112" role="img" aria-label="' + escXml(wCopy.sparklineTitle) + '">\n' +
      '  <line x1="46" y1="14" x2="504" y2="14" stroke="' + gridCol + '" stroke-dasharray="3 3"/>\n' +
      '  <line x1="46" y1="59" x2="504" y2="59" stroke="' + gridCol + '" stroke-dasharray="3 3"/>\n' +
      '  <line x1="46" y1="104" x2="504" y2="104" stroke="' + gridCol + '"/>\n' +
      '  <text x="38" y="18" text-anchor="end" fill="' + textCol + '" font-family="JetBrains Mono, ui-monospace, monospace" font-size="11" font-weight="600">100%</text>\n' +
      '  <text x="38" y="63" text-anchor="end" fill="' + textCol + '" font-family="JetBrains Mono, ui-monospace, monospace" font-size="11" font-weight="600">50%</text>\n' +
      '  <text x="38" y="108" text-anchor="end" fill="' + textCol + '" font-family="JetBrains Mono, ui-monospace, monospace" font-size="11" font-weight="600">0%</text>\n' +
      '  <polyline points="' + prePoints + '" fill="none" stroke="' + lineCol + '" stroke-width="3" stroke-linejoin="miter"/>\n' +
      '  <rect x="' + (x3 - 4).toFixed(1) + '" y="' + (y84 - 4).toFixed(1) + '" width="8" height="8" fill="' + lineCol + '"/>\n' +
      "  " + tailSegment + "\n" +
      "</svg>"
    );
  }

  function renderSleepWidget() {
    const widget = document.getElementById("sleep-widget");
    if (!widget) return;
    const mode = state.sleepMode;
    const wCopy = COPY[state.lang].sleepPlayground.widget;
    widget.setAttribute("data-state", mode);

    const statusPill = document.getElementById("sleep-status-pill");
    if (statusPill) {
      statusPill.textContent = wCopy.statusLabels[mode] || wCopy.statusLabels.awake;
    }

    document.querySelectorAll("[data-sleep-state]").forEach(function (btn) {
      btn.setAttribute("aria-pressed", btn.getAttribute("data-sleep-state") === mode ? "true" : "false");
    });

    const values = wCopy.stateValues[mode] || wCopy.stateValues.awake;
    widget.querySelectorAll("[data-sleep-field]").forEach(function (dd) {
      const key = dd.getAttribute("data-sleep-field");
      if (key && values[key] !== undefined) {
        dd.textContent = values[key];
      }
      if (VOLATILE_SLEEP_FIELDS.has(key)) {
        dd.setAttribute("data-volatile", mode === "offline" ? "true" : "false");
      }
    });

    const badge = document.getElementById("sparkline-badge");
    if (badge) {
      badge.textContent = wCopy.sparklineBadges[mode] || wCopy.sparklineBadges.awake;
    }
    const sparkCaption = document.getElementById("sparkline-caption");
    if (sparkCaption) {
      sparkCaption.textContent = wCopy.sparklineCaptions[mode] || wCopy.sparklineCaptions.awake;
    }

    const lines = PROMETHEUS_SAMPLES[mode] || PROMETHEUS_SAMPLES.awake;
    const countTag = document.getElementById("metrics-count-tag");
    if (countTag) {
      countTag.textContent = state.lang === "ru"
        ? String(lines.length) + "\u00a0строк"
        : String(lines.length) + " lines";
    }
    const metricsAnnotation = document.getElementById("metrics-annotation");
    if (metricsAnnotation) {
      metricsAnnotation.textContent = wCopy.metricsAnnotations[mode] || wCopy.metricsAnnotations.awake;
    }

    const metricsOut = document.getElementById("metrics-output");
    if (metricsOut) {
      const frag = document.createDocumentFragment();
      lines.forEach(function (line, idx) {
        const span = document.createElement("span");
        span.className = line.cls ? "prom-line " + line.cls : "prom-line";
        span.textContent = line.text + (idx < lines.length - 1 ? "\n" : "");
        frag.appendChild(span);
      });
      metricsOut.replaceChildren(frag);
    }

    renderSparkline();
  }

  function selectTabPanel(tabAttr, panelAttr, activeValue) {
    document.querySelectorAll("[" + tabAttr + "]").forEach(function (btn) {
      const selected = btn.getAttribute(tabAttr) === activeValue;
      btn.setAttribute("aria-selected", selected ? "true" : "false");
      btn.setAttribute("tabindex", selected ? "0" : "-1");
    });
    document.querySelectorAll("[" + panelAttr + "]").forEach(function (panel) {
      panel.hidden = panel.getAttribute(panelAttr) !== activeValue;
    });
  }

  function selectCodeText(btn) {
    const card = btn.closest(".terminal-card");
    if (!card) return;
    const code = card.querySelector("code");
    if (!code || !window.getSelection) return;
    const range = document.createRange();
    range.selectNodeContents(code);
    const sel = window.getSelection();
    sel.removeAllRanges();
    sel.addRange(range);
  }

  function fallbackCopy(text) {
    const ta = document.createElement("textarea");
    ta.value = text;
    ta.setAttribute("readonly", "");
    ta.style.position = "fixed";
    ta.style.opacity = "0";
    document.body.appendChild(ta);
    ta.select();
    let ok = false;
    try {
      ok = Boolean(document.execCommand("copy"));
    } catch (e) {
      ok = false;
    }
    document.body.removeChild(ta);
    return ok;
  }

  function copySnippet(key, btn) {
    const text = CODE_SNIPPETS[key];
    if (!text) return;
    const a11y = COPY[state.lang].a11y;

    const onSuccess = function () {
      const label = btn.querySelector(".copy-label");
      if (label) {
        label.textContent = COPY[state.lang].hero.copiedButton;
      }
      btn.classList.add("copied");
      announceStatus(a11y.copyDone);
      clearTimeout(btn._copyTimer);
      btn._copyTimer = setTimeout(function () {
        if (label) {
          label.textContent = COPY[state.lang].hero.copyButton;
        }
        btn.classList.remove("copied");
      }, 2000);
    };

    const onFail = function () {
      selectCodeText(btn);
      announceStatus(a11y.copyFailed);
    };

    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(text).then(onSuccess, function () {
        if (fallbackCopy(text)) {
          onSuccess();
        } else {
          onFail();
        }
      });
    } else if (fallbackCopy(text)) {
      onSuccess();
    } else {
      onFail();
    }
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

    const zoomBtn = document.getElementById("btn-zoom-card");
    if (zoomBtn) zoomBtn.addEventListener("click", openCardZoomDialog);

    const wrappedStage = document.getElementById("wrapped-svg-stage");
    if (wrappedStage) {
      wrappedStage.addEventListener("click", openCardZoomDialog);
    }

    const dialog = document.getElementById("wrapped-dialog");
    if (dialog) {
      dialog.addEventListener("click", function (ev) {
        if (ev.target === dialog && typeof dialog.close === "function") {
          dialog.close();
        }
      });
    }

    const closeDialogBtn = document.getElementById("btn-close-wrapped-dialog");
    if (closeDialogBtn && dialog) {
      closeDialogBtn.addEventListener("click", function () {
        if (typeof dialog.close === "function") {
          dialog.close();
        } else {
          dialog.removeAttribute("open");
        }
      });
    }

    const svgBtn = document.getElementById("btn-download-svg");
    if (svgBtn) svgBtn.addEventListener("click", downloadWrappedSvg);

    const pngBtn = document.getElementById("btn-download-png");
    if (pngBtn) pngBtn.addEventListener("click", downloadWrappedPng);

    document.querySelectorAll("[data-sleep-state]").forEach(function (btn) {
      btn.addEventListener("click", function () {
        state.sleepMode = btn.getAttribute("data-sleep-state") || "awake";
        renderSleepWidget();
      });
    });

    bindTablist("[data-run-tab]", "data-run-tab", function (mode) {
      state.runMode = mode;
      selectTabPanel("data-run-tab", "data-run-panel", mode);
    });

    bindTablist("[data-connect-tab]", "data-connect-tab", function (mode) {
      state.connectMode = mode;
      selectTabPanel("data-connect-tab", "data-connect-panel", mode);
    });

    bindTablist("[data-stack-tab]", "data-stack-tab", function (tabId) {
      state.activeStack = tabId;
      selectTabPanel("data-stack-tab", "data-stack-panel", tabId);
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
        selectTabPanel("data-run-tab", "data-run-panel", "demo");
      });
    }
  }

  function init() {
    const pageLang = document.documentElement.lang === "ru" ? "ru" : "en";
    state.lang = pageLang;

    const params = new URLSearchParams(window.location.search);
    const urlLang = params.get("lang");
    if ((urlLang === "ru" && pageLang !== "ru") || (urlLang === "en" && pageLang === "ru")) {
      params.delete("lang");
      const qs = params.toString();
      const target = (urlLang === "ru" ? "ru/" : "../") + (qs ? "?" + qs : "") + (window.location.hash || "");
      window.location.replace(target);
      return;
    }

    const urlTheme = params.get("theme");
    const storedTheme = readStorage("muos-observer-theme");
    const initialTheme = (urlTheme === "light" || urlTheme === "dark" || urlTheme === "system")
      ? urlTheme
      : (storedTheme === "light" || storedTheme === "dark" || storedTheme === "system" ? storedTheme : "system");

    bindEvents();
    applyTheme(initialTheme, false);
    // Do NOT overwrite pre-rendered WebP hero image or static tab panels on initial load.
    renderSleepWidget();
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", init);
  } else {
    init();
  }
})();
