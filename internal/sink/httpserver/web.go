package httpserver

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/websanya/muos-observer/internal/artwork"
	"github.com/websanya/muos-observer/internal/model"
	"github.com/websanya/muos-observer/internal/store"
)

//go:embed web/*.html
var webFS embed.FS

// CardRenderOptions controls optional visual theme and inline cover artwork for Wrapped SVG cards.
type CardRenderOptions struct {
	DeviceLabel       string
	Theme             string // "default" | "daylight" | "midnight"
	TopGameArtDataURI string // validated data:image/jpeg;base64,... or data:image/png;base64,...
}

func attachGameArtwork(ctx context.Context, r ArtworkResolver, games []model.GameRecord) {
	if r == nil || len(games) == 0 {
		return
	}
	for i := range games {
		g := &games[i]
		if id := r.ResolveID(ctx, artwork.Key{
			System:  g.System,
			GameKey: g.GameKey,
			Name:    g.Name,
			Path:    g.Path,
		}); id != "" {
			g.ArtworkID = id
		}
	}
}

func attachWrappedRAMeta(w *model.WrappedSummary, enabled bool, username string) {
	if w == nil || !enabled {
		return
	}
	if w.Achievements == nil {
		w.Achievements = &model.WrappedAchievements{
			Enabled:  true,
			Username: username,
		}
		return
	}
	w.Achievements.Enabled = true
	if username != "" {
		w.Achievements.Username = username
	}
}

func parseWrappedFilter(r *http.Request, now time.Time) store.WrappedFilter {
	q := r.URL.Query()
	deviceID := strings.TrimSpace(q.Get("device"))
	period := strings.ToLower(strings.TrimSpace(q.Get("period")))
	nowUTC := now.UTC()

	switch period {
	case "year":
		yr := nowUTC.Year()
		if raw := strings.TrimSpace(q.Get("year")); raw != "" {
			if parsed, err := strconv.Atoi(raw); err == nil && parsed >= 2000 && parsed <= 2100 {
				yr = parsed
			}
		}
		from := time.Date(yr, time.January, 1, 0, 0, 0, 0, time.UTC)
		return store.WrappedFilter{
			DeviceID: deviceID,
			Period:   fmt.Sprintf("year:%d", yr),
			From:     from.Unix(),
			To:       from.AddDate(1, 0, 0).Unix(),
		}
	case "month":
		yr := nowUTC.Year()
		mo := nowUTC.Month()
		if raw := strings.TrimSpace(q.Get("year")); raw != "" {
			if parsed, err := strconv.Atoi(raw); err == nil && parsed >= 2000 && parsed <= 2100 {
				yr = parsed
			}
		}
		if raw := strings.TrimSpace(q.Get("month")); raw != "" {
			if parsed, err := strconv.Atoi(raw); err == nil && parsed >= 1 && parsed <= 12 {
				mo = time.Month(parsed)
			}
		}
		from := time.Date(yr, mo, 1, 0, 0, 0, 0, time.UTC)
		return store.WrappedFilter{
			DeviceID: deviceID,
			Period:   fmt.Sprintf("month:%04d-%02d", yr, int(mo)),
			From:     from.Unix(),
			To:       from.AddDate(0, 1, 0).Unix(),
		}
	case "30d":
		from := nowUTC.AddDate(0, 0, -30)
		return store.WrappedFilter{
			DeviceID: deviceID,
			Period:   "30d",
			From:     from.Unix(),
			To:       nowUTC.Add(time.Second).Unix(),
		}
	default:
		return store.WrappedFilter{DeviceID: deviceID, Period: "all"}
	}
}

func makeStaticHTMLHandler(name string) http.HandlerFunc {
	raw, err := webFS.ReadFile("web/" + name)
	if err != nil {
		panic(fmt.Sprintf("missing embedded web asset %q: %v", name, err))
	}
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; style-src 'unsafe-inline'; script-src 'unsafe-inline'")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(raw)
	}
}

func makeWrappedCardSVGHandler(st *store.Store, snaps SnapshotProvider, art ArtworkResolver, raEnabled bool, raUsername string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		filter := parseWrappedFilter(r, time.Now().UTC())
		summary, err := st.WrappedFiltered(r.Context(), filter)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "query_failed"})
			return
		}
		attachGameArtwork(r.Context(), art, summary.TopGames)
		attachWrappedRAMeta(summary, raEnabled, raUsername)

		deviceLabel := "ALL HANDHELDS"
		if filter.DeviceID != "" {
			deviceLabel = "UNKNOWN DEVICE"
			if snap := snaps.LatestSnapshot(); snap.Devices != nil {
				if d, ok := snap.Devices[filter.DeviceID]; ok {
					if d.Name != "" {
						deviceLabel = d.Name
					} else if d.ID != "" {
						deviceLabel = d.ID
					}
				}
			}
		}

		var topArtURI string
		if art != nil && len(summary.TopGames) > 0 && summary.TopGames[0].ArtworkID != "" {
			if uri, ok := art.DataURI(r.Context(), summary.TopGames[0].ArtworkID); ok {
				topArtURI = uri
			}
		}

		theme := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("theme")))
		svgBytes, err := RenderWrappedCardSVGWithOptions(summary, CardRenderOptions{
			DeviceLabel:       deviceLabel,
			Theme:             theme,
			TopGameArtDataURI: topArtURI,
		})
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "render_failed"})
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src data:; style-src 'unsafe-inline'")
		w.WriteHeader(http.StatusOK)
		// #nosec G705 -- SVG rendered via html/template escaping with strict default-src 'none' CSP and nosniff
		_, _ = w.Write(svgBytes)
	}
}

type cardPalette struct {
	BG0, BG1, BG2           string
	HasHardShadow           bool
	HardShadowFill          string
	CardFill, CardOpacity   string
	CardStroke              string
	CardStrokeW             string
	CardRX                  int
	Bar0, Bar1, Bar2        string
	BrandAccent             string
	PeriodFill              string
	PeriodStroke            string
	PeriodInk               string
	DeviceInk               string
	HeroInk                 string
	MutedInk                string
	TileFill, TileOpacity   string
	TileStroke, TileStrokeW string
	LongestInk              string
	TopFill, TopOpacity     string
	TopStroke, TopStrokeW   string
	TopLabelInk             string
	TopMetaInk              string
	TrackFill               string
	SysNameInk, SysHrsInk   string
	SysBarColors            [3]string
	StripFill, StripOpacity string
	DrainInk                string
	SuspendsInk             string
	SiteInk                 string
	RAFill, RAStroke        string
	RAInk, RALabelInk       string
	FooterInk               string
}

func paletteForTheme(theme string) cardPalette {
	switch strings.ToLower(strings.TrimSpace(theme)) {
	case "daylight":
		return cardPalette{
			BG0: "#f4ede0", BG1: "#efe6d6", BG2: "#e9dfd0",
			HasHardShadow: true, HardShadowFill: "#272038",
			CardFill: "#fffdf7", CardOpacity: "1",
			CardStroke: "#272038", CardStrokeW: "4", CardRX: 28,
			Bar0: "#e64d56", Bar1: "#2d68d8", Bar2: "#28a89a",
			BrandAccent: "#e64d56",
			PeriodFill:  "#272038", PeriodStroke: "#272038", PeriodInk: "#fff7e8",
			DeviceInk: "#6a607a", HeroInk: "#1f1930", MutedInk: "#6a607a",
			TileFill: "#ede3d1", TileOpacity: "1", TileStroke: "#272038", TileStrokeW: "2.5",
			LongestInk: "#1f8a7d",
			TopFill:    "#fdf1ee", TopOpacity: "1", TopStroke: "#272038", TopStrokeW: "3",
			TopLabelInk: "#e64d56", TopMetaInk: "#4f4661",
			TrackFill:  "#e9dfd0",
			SysNameInk: "#1f1930", SysHrsInk: "#272038",
			SysBarColors: [3]string{"#e64d56", "#2d68d8", "#28a89a"},
			StripFill:    "#ede3d1", StripOpacity: "1",
			DrainInk: "#9a6200", SuspendsInk: "#2d68d8", SiteInk: "#1f8a7d",
			RAFill: "#ede3d1", RAStroke: "#272038", RAInk: "#1f1930", RALabelInk: "#e64d56",
			FooterInk: "#6a607a",
		}
	case "midnight":
		return cardPalette{
			BG0: "#141122", BG1: "#120f1f", BG2: "#0f0d1b",
			CardFill: "#201b36", CardOpacity: "0.96",
			CardStroke: "#41386b", CardStrokeW: "2.5", CardRX: 28,
			Bar0: "#ff5c82", Bar1: "#4de2d8", Bar2: "#ffd24d",
			BrandAccent: "#ff5c82",
			PeriodFill:  "#0c0918", PeriodStroke: "#41386b", PeriodInk: "#f6f1e6",
			DeviceInk: "#a49bc4", HeroInk: "#f6f1e6", MutedInk: "#a49bc4",
			TileFill: "#2a2447", TileOpacity: "0.95", TileStroke: "#41386b", TileStrokeW: "1.5",
			LongestInk: "#4de2d8",
			TopFill:    "#2a2447", TopOpacity: "0.98", TopStroke: "#ff5c82", TopStrokeW: "2",
			TopLabelInk: "#ff5c82", TopMetaInk: "#d5cee8",
			TrackFill:  "#141122",
			SysNameInk: "#f6f1e6", SysHrsInk: "#d5cee8",
			SysBarColors: [3]string{"#ff5c82", "#4de2d8", "#ffd24d"},
			StripFill:    "#2a2447", StripOpacity: "0.95",
			DrainInk: "#ffd24d", SuspendsInk: "#ff5c82", SiteInk: "#4de2d8",
			RAFill: "#2a2447", RAStroke: "#4de2d8", RAInk: "#f6f1e6", RALabelInk: "#ffd24d",
			FooterInk: "#a49bc4",
		}
	default:
		return cardPalette{
			BG0: "#0b1020", BG1: "#111827", BG2: "#1a1230",
			CardFill: "#0f172a", CardOpacity: "0.72",
			CardStroke: "#334155", CardStrokeW: "2", CardRX: 36,
			Bar0: "#38bdf8", Bar1: "#4ade80", Bar2: "#c084fc",
			BrandAccent: "#38bdf8",
			PeriodFill:  "#1e293b", PeriodStroke: "#475569", PeriodInk: "#e2e8f0",
			DeviceInk: "#94a3b8", HeroInk: "#f8fafc", MutedInk: "#94a3b8",
			TileFill: "#1e293b", TileOpacity: "0.8", TileStroke: "none", TileStrokeW: "0",
			LongestInk: "#4ade80",
			TopFill:    "#172554", TopOpacity: "0.65", TopStroke: "#38bdf8", TopStrokeW: "1.5",
			TopLabelInk: "#38bdf8", TopMetaInk: "#cbd5e1",
			TrackFill:  "#1e293b",
			SysNameInk: "#e2e8f0", SysHrsInk: "#cbd5e1",
			SysBarColors: [3]string{"#58a6ff", "#3fb950", "#d2a8ff"},
			StripFill:    "#1e293b", StripOpacity: "0.72",
			DrainInk: "#fb923c", SuspendsInk: "#c084fc", SiteInk: "#38bdf8",
			RAFill: "#1e293b", RAStroke: "#38bdf8", RAInk: "#f8fafc", RALabelInk: "#fbbf24",
			FooterInk: "#64748b",
		}
	}
}

type svgSystemRow struct {
	Rank  int
	Name  string
	Hours string
	BarW  int
	Y     int
	Color string
}

type svgCardData struct {
	Palette         cardPalette
	PeriodLabel     string
	DeviceLabel     string
	TotalHours      string
	TotalHoursSize  int
	TotalTitles     int
	TotalRuns       int
	RunsLabel       string
	LongestLabel    string
	HasRA           bool
	RAProgress      string
	RASubline       string
	HasTopGame      bool
	HasTopGameArt   bool
	TopGameArtURI   template.URL
	TopGameTextX    int
	TopGameName     string
	TopGameFontSize int
	TopGameMeta     string
	HasTopGameRA    bool
	TopGameRALabel  string
	Systems         []svgSystemRow
	Suspends        int
	FavoriteSite    string
	SleepDrain      string
	HistoryNote     string
}

// RenderWrappedCardSVG renders a 1080x1350 shareable Gaming Wrapped SVG card in the classic default theme.
func RenderWrappedCardSVG(w *model.WrappedSummary, deviceLabel string) ([]byte, error) {
	return RenderWrappedCardSVGWithOptions(w, CardRenderOptions{
		DeviceLabel: deviceLabel,
		Theme:       "default",
	})
}

// RenderWrappedCardSVGWithOptions renders a 1080x1350 shareable Gaming Wrapped SVG card with optional theme and cover art.
func RenderWrappedCardSVGWithOptions(w *model.WrappedSummary, opts CardRenderOptions) ([]byte, error) {
	pal := paletteForTheme(opts.Theme)
	totalHrs := formatHours(w.TotalPlaytimeS)
	totalHrsSize := 136
	if len(totalHrs) >= 7 {
		totalHrsSize = 112
	}

	data := svgCardData{
		Palette:        pal,
		PeriodLabel:    formatPeriodLabel(w.Period),
		DeviceLabel:    truncateRunes(strings.TrimSpace(opts.DeviceLabel), 28),
		TotalHours:     totalHrs,
		TotalHoursSize: totalHrsSize,
		TotalTitles:    w.TotalTitles,
		TotalRuns:      w.TotalLaunches,
		RunsLabel:      "LAUNCHES",
		LongestLabel:   formatDurationShort(w.LongestSessionS),
		TopGameTextX:   112,
		Suspends:       w.TotalSuspends,
		FavoriteSite:   "roaming",
		SleepDrain:     "N/A",
	}
	if w.SessionHistoryOnly {
		data.RunsLabel = "SESSIONS"
		data.HistoryNote = "Period view counts dated sessions only. Legacy totals excluded."
	}
	if w.FavoriteSite != "" {
		data.FavoriteSite = truncateRunes(w.FavoriteSite, 16)
	}
	if w.AvgSleepDrainPctPerH != nil {
		data.SleepDrain = fmt.Sprintf("%.2f%%/h", *w.AvgSleepDrainPctPerH)
	}

	if w.Achievements != nil && w.Achievements.MatchedGames > 0 && w.Achievements.PossibleTotal > 0 {
		data.HasRA = true
		data.RAProgress = fmt.Sprintf("%d / %d", w.Achievements.UnlockedTotal, w.Achievements.PossibleTotal)
		data.RASubline = fmt.Sprintf("%d mastered  |  %d beaten", w.Achievements.MasteredGames, w.Achievements.BeatenGames)
	}

	if isSafeImageDataURI(opts.TopGameArtDataURI) {
		data.HasTopGameArt = true
		// #nosec G203 -- base64 JPEG/PNG data URI generated by internal artwork cache and byte-validated by isSafeImageDataURI
		data.TopGameArtURI = template.URL(opts.TopGameArtDataURI)
		data.TopGameTextX = 228
	}

	if len(w.TopGames) > 0 {
		g := w.TopGames[0]
		data.HasTopGame = true
		nameLen := len([]rune(g.Name))
		if data.HasTopGameArt {
			switch {
			case nameLen <= 22:
				data.TopGameFontSize = 36
				data.TopGameName = g.Name
			case nameLen <= 32:
				data.TopGameFontSize = 30
				data.TopGameName = g.Name
			default:
				data.TopGameFontSize = 24
				data.TopGameName = truncateRunes(g.Name, 40)
			}
			data.TopGameMeta = fmt.Sprintf("%s  |  %s  |  %d runs", truncateRunes(g.System, 28), formatDurationShort(g.TotalTimeS), g.Launches)
		} else {
			switch {
			case nameLen <= 28:
				data.TopGameFontSize = 38
				data.TopGameName = g.Name
			case nameLen <= 38:
				data.TopGameFontSize = 32
				data.TopGameName = g.Name
			default:
				data.TopGameFontSize = 26
				data.TopGameName = truncateRunes(g.Name, 46)
			}
			data.TopGameMeta = fmt.Sprintf("%s  |  %s  |  %d runs", truncateRunes(g.System, 28), formatDurationShort(g.TotalTimeS), g.Launches)
		}

		if g.Achievements != nil && g.Achievements.Total > 0 {
			data.HasTopGameRA = true
			switch strings.ToLower(g.Achievements.HighestAwardKind) {
			case "mastered":
				data.TopGameRALabel = fmt.Sprintf("MASTERED %d/%d", g.Achievements.Unlocked, g.Achievements.Total)
			case "completed":
				data.TopGameRALabel = fmt.Sprintf("COMPLETED %d/%d", g.Achievements.Unlocked, g.Achievements.Total)
			case "beaten-hardcore", "beaten-softcore":
				data.TopGameRALabel = fmt.Sprintf("BEATEN %d/%d RA", g.Achievements.Unlocked, g.Achievements.Total)
			default:
				data.TopGameRALabel = fmt.Sprintf("RA %d/%d", g.Achievements.Unlocked, g.Achievements.Total)
			}
		}
	}

	var maxSys int64
	if len(w.BySystem) > 0 {
		maxSys = w.BySystem[0].TimeS
	}
	for i := 0; i < len(w.BySystem) && i < 3; i++ {
		item := w.BySystem[i]
		barW := 24
		if maxSys > 0 {
			barW = int(float64(item.TimeS) / float64(maxSys) * 860.0)
			if barW < 24 {
				barW = 24
			}
		}
		data.Systems = append(data.Systems, svgSystemRow{
			Rank:  i + 1,
			Name:  truncateRunes(item.Name, 30),
			Hours: formatDurationShort(item.TimeS),
			BarW:  barW,
			Y:     790 + i*92,
			Color: pal.SysBarColors[i],
		})
	}

	var buf bytes.Buffer
	buf.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	if err := wrappedCardTmpl.Execute(&buf, data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func isSafeImageDataURI(s string) bool {
	var payload string
	switch {
	case strings.HasPrefix(s, "data:image/jpeg;base64,"):
		payload = strings.TrimPrefix(s, "data:image/jpeg;base64,")
	case strings.HasPrefix(s, "data:image/png;base64,"):
		payload = strings.TrimPrefix(s, "data:image/png;base64,")
	default:
		return false
	}
	if len(payload) < 12 {
		return false
	}
	for i := 0; i < len(payload); i++ {
		c := payload[i]
		isB64 := (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '+' || c == '/' || c == '='
		if !isB64 {
			return false
		}
	}
	return true
}

func formatPeriodLabel(p string) string {
	switch {
	case p == "" || p == "all":
		return "ALL TIME"
	case p == "30d":
		return "LAST 30 DAYS"
	case strings.HasPrefix(p, "year:"):
		return strings.TrimPrefix(p, "year:")
	case strings.HasPrefix(p, "month:"):
		return strings.TrimPrefix(p, "month:")
	default:
		return strings.ToUpper(p)
	}
}

func formatHours(sec int64) string {
	if sec < 3600 {
		return fmt.Sprintf("%dm", sec/60)
	}
	return fmt.Sprintf("%.1fh", float64(sec)/3600.0)
}

func formatDurationShort(sec int64) string {
	if sec <= 0 {
		return "0m"
	}
	h := sec / 3600
	m := (sec % 3600) / 60
	if h > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	}
	return fmt.Sprintf("%dm", m)
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 3 {
		return string(r[:max])
	}
	return string(r[:max-3]) + "..."
}

var wrappedCardTmpl = template.Must(template.New("wrapped_card").Parse(`<svg xmlns="http://www.w3.org/2000/svg" width="1080" height="1350" viewBox="0 0 1080 1350" role="img" aria-label="muOS Gaming Wrapped">
  <defs>
    <linearGradient id="bg" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0%" stop-color="{{.Palette.BG0}}"/>
      <stop offset="55%" stop-color="{{.Palette.BG1}}"/>
      <stop offset="100%" stop-color="{{.Palette.BG2}}"/>
    </linearGradient>
    <linearGradient id="accent" x1="0" y1="0" x2="1" y2="0">
      <stop offset="0%" stop-color="{{.Palette.Bar0}}"/>
      <stop offset="50%" stop-color="{{.Palette.Bar1}}"/>
      <stop offset="100%" stop-color="{{.Palette.Bar2}}"/>
    </linearGradient>
    {{- if .HasTopGameArt}}
    <clipPath id="topArtClip">
      <rect x="100" y="594" width="104" height="104" rx="14"/>
    </clipPath>
    {{- end}}
  </defs>

  <rect width="1080" height="1350" fill="url(#bg)"/>
  {{- if .Palette.HasHardShadow}}
  <rect x="48" y="48" width="1000" height="1270" rx="{{.Palette.CardRX}}" fill="{{.Palette.HardShadowFill}}"/>
  {{- end}}
  <rect x="40" y="40" width="1000" height="1270" rx="{{.Palette.CardRX}}" fill="{{.Palette.CardFill}}" fill-opacity="{{.Palette.CardOpacity}}" stroke="{{.Palette.CardStroke}}" stroke-width="{{.Palette.CardStrokeW}}"/>
  <rect x="80" y="88" width="920" height="6" rx="3" fill="url(#accent)"/>

  <!-- Header -->
  <text x="80" y="156" fill="{{.Palette.BrandAccent}}" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="26" font-weight="700" letter-spacing="4">MUOS GAMING WRAPPED</text>
  <rect x="740" y="122" width="260" height="46" rx="23" fill="{{.Palette.PeriodFill}}" stroke="{{.Palette.PeriodStroke}}" stroke-width="1.5"/>
  <text x="870" y="153" text-anchor="middle" fill="{{.Palette.PeriodInk}}" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="22" font-weight="700">{{.PeriodLabel}}</text>
  <text x="80" y="202" fill="{{.Palette.DeviceInk}}" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="28" font-weight="600">{{.DeviceLabel}}</text>

  <!-- Hero Playtime -->
  <text x="80" y="346" fill="{{.Palette.HeroInk}}" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="{{.TotalHoursSize}}" font-weight="800">{{.TotalHours}}</text>
  <text x="84" y="392" fill="{{.Palette.MutedInk}}" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="22" letter-spacing="3">TOTAL PLAYTIME</text>

  {{- if .HasRA}}
  <!-- RetroAchievements Hero Summary -->
  <rect x="680" y="256" width="320" height="124" rx="18" fill="{{.Palette.RAFill}}" stroke="{{.Palette.RAStroke}}" stroke-width="2"/>
  <text x="706" y="290" fill="{{.Palette.RALabelInk}}" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="16" font-weight="700" letter-spacing="2">RETROACHIEVEMENTS</text>
  <text x="706" y="336" fill="{{.Palette.RAInk}}" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="36" font-weight="800">{{.RAProgress}}</text>
  <text x="706" y="366" fill="{{.Palette.MutedInk}}" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="15">{{.RASubline}}</text>
  {{- end}}

  <!-- 3 KPI tiles -->
  <rect x="80" y="430" width="290" height="118" rx="20" fill="{{.Palette.TileFill}}" fill-opacity="{{.Palette.TileOpacity}}" stroke="{{.Palette.TileStroke}}" stroke-width="{{.Palette.TileStrokeW}}"/>
  <text x="110" y="476" fill="{{.Palette.MutedInk}}" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="18" letter-spacing="2">TITLES</text>
  <text x="110" y="526" fill="{{.Palette.HeroInk}}" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="44" font-weight="700">{{.TotalTitles}}</text>

  <rect x="395" y="430" width="290" height="118" rx="20" fill="{{.Palette.TileFill}}" fill-opacity="{{.Palette.TileOpacity}}" stroke="{{.Palette.TileStroke}}" stroke-width="{{.Palette.TileStrokeW}}"/>
  <text x="425" y="476" fill="{{.Palette.MutedInk}}" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="18" letter-spacing="2">{{.RunsLabel}}</text>
  <text x="425" y="526" fill="{{.Palette.HeroInk}}" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="44" font-weight="700">{{.TotalRuns}}</text>

  <rect x="710" y="430" width="290" height="118" rx="20" fill="{{.Palette.TileFill}}" fill-opacity="{{.Palette.TileOpacity}}" stroke="{{.Palette.TileStroke}}" stroke-width="{{.Palette.TileStrokeW}}"/>
  <text x="740" y="476" fill="{{.Palette.MutedInk}}" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="18" letter-spacing="2">LONGEST RUN</text>
  <text x="740" y="526" fill="{{.Palette.LongestInk}}" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="40" font-weight="700">{{.LongestLabel}}</text>

  <!-- #1 Top Game -->
  <rect x="80" y="578" width="920" height="136" rx="22" fill="{{.Palette.TopFill}}" fill-opacity="{{.Palette.TopOpacity}}" stroke="{{.Palette.TopStroke}}" stroke-width="{{.Palette.TopStrokeW}}"/>
  {{- if .HasTopGameArt}}
  <image x="100" y="594" width="104" height="104" preserveAspectRatio="xMidYMid slice" clip-path="url(#topArtClip)" href="{{.TopGameArtURI}}"/>
  <rect x="100" y="594" width="104" height="104" rx="14" fill="none" stroke="{{.Palette.TopStroke}}" stroke-width="2"/>
  {{- end}}
  <text x="{{.TopGameTextX}}" y="618" fill="{{.Palette.TopLabelInk}}" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="18" font-weight="700" letter-spacing="3">#1 MOST PLAYED GAME</text>
  {{- if .HasTopGameRA}}
  <rect x="756" y="593" width="220" height="32" rx="8" fill="{{.Palette.RAFill}}" stroke="{{.Palette.RAStroke}}" stroke-width="1.5"/>
  <text x="866" y="614" text-anchor="middle" fill="{{.Palette.RALabelInk}}" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="15" font-weight="700">{{.TopGameRALabel}}</text>
  {{- end}}
  {{- if .HasTopGame}}
  <text x="{{.TopGameTextX}}" y="664" fill="{{.Palette.HeroInk}}" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="{{.TopGameFontSize}}" font-weight="800">{{.TopGameName}}</text>
  <text x="{{.TopGameTextX}}" y="698" fill="{{.Palette.TopMetaInk}}" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="20">{{.TopGameMeta}}</text>
  {{- else}}
  <text x="{{.TopGameTextX}}" y="668" fill="{{.Palette.MutedInk}}" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="30" font-weight="600">No sessions recorded in this period</text>
  {{- end}}

  <!-- Top Systems -->
  <text x="80" y="760" fill="{{.Palette.MutedInk}}" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="20" font-weight="700" letter-spacing="3">TOP SYSTEMS</text>
  {{- range .Systems}}
  <text x="80" y="{{.Y}}" fill="{{$.Palette.SysNameInk}}" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="26" font-weight="600">#{{.Rank}}  {{.Name}}</text>
  <text x="1000" y="{{.Y}}" text-anchor="end" fill="{{$.Palette.SysHrsInk}}" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="24" font-weight="700">{{.Hours}}</text>
  <rect x="80" y="{{.Y}}" transform="translate(0, 14)" width="920" height="18" rx="9" fill="{{$.Palette.TrackFill}}"/>
  <rect x="80" y="{{.Y}}" transform="translate(0, 14)" width="{{.BarW}}" height="18" rx="9" fill="{{.Color}}"/>
  {{- end}}

  <!-- Hardware & Roaming strip -->
  <rect x="80" y="1080" width="920" height="114" rx="20" fill="{{.Palette.StripFill}}" fill-opacity="{{.Palette.StripOpacity}}" stroke="{{.Palette.TileStroke}}" stroke-width="{{.Palette.TileStrokeW}}"/>
  <text x="116" y="1120" fill="{{.Palette.MutedInk}}" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="17" letter-spacing="2">S3 SLEEP DRAIN</text>
  <text x="116" y="1166" fill="{{.Palette.DrainInk}}" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="34" font-weight="700">{{.SleepDrain}}</text>

  <text x="436" y="1120" fill="{{.Palette.MutedInk}}" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="17" letter-spacing="2">SUSPENDS</text>
  <text x="436" y="1166" fill="{{.Palette.SuspendsInk}}" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="34" font-weight="700">{{.Suspends}}</text>

  <text x="720" y="1120" fill="{{.Palette.MutedInk}}" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="17" letter-spacing="2">TOP SITE</text>
  <text x="720" y="1166" fill="{{.Palette.SiteInk}}" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="34" font-weight="700">{{.FavoriteSite}}</text>

  <!-- Footer -->
  {{- if .HistoryNote}}
  <text x="80" y="1232" fill="{{.Palette.FooterInk}}" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="17">{{.HistoryNote}}</text>
  {{- end}}
  <text x="80" y="1276" fill="{{.Palette.FooterInk}}" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="19">self-hosted via github.com/websanya/muos-observer</text>
</svg>
`))
