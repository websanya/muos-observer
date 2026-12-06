package httpserver

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/websanya/muos-observer/internal/model"
	"github.com/websanya/muos-observer/internal/store"
)

//go:embed web/*.html
var webFS embed.FS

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

func makeWrappedCardSVGHandler(st *store.Store, snaps SnapshotProvider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		filter := parseWrappedFilter(r, time.Now().UTC())
		summary, err := st.WrappedFiltered(r.Context(), filter)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "query_failed"})
			return
		}
		deviceLabel := "ALL HANDHELDS"
		if filter.DeviceID != "" {
			deviceLabel = filter.DeviceID
			if snap := snaps.LatestSnapshot(); snap.Devices != nil {
				if d, ok := snap.Devices[filter.DeviceID]; ok && d.Name != "" {
					deviceLabel = d.Name
				}
			}
		}
		svgBytes, err := RenderWrappedCardSVG(summary, deviceLabel)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "render_failed"})
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(svgBytes)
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
	PeriodLabel  string
	DeviceLabel  string
	TotalHours   string
	TotalTitles  int
	TotalRuns    int
	RunsLabel    string
	LongestLabel string
	HasTopGame      bool
	TopGameName     string
	TopGameFontSize int
	TopGameMeta     string
	Systems      []svgSystemRow
	Suspends     int
	FavoriteSite string
	SleepDrain   string
	HistoryNote  string
}

// RenderWrappedCardSVG renders a 1080x1350 shareable Gaming Wrapped SVG card using html/template escaping.
func RenderWrappedCardSVG(w *model.WrappedSummary, deviceLabel string) ([]byte, error) {
	data := svgCardData{
		PeriodLabel:  formatPeriodLabel(w.Period),
		DeviceLabel:  truncateRunes(strings.TrimSpace(deviceLabel), 28),
		TotalHours:   formatHours(w.TotalPlaytimeS),
		TotalTitles:  w.TotalTitles,
		TotalRuns:    w.TotalLaunches,
		RunsLabel:    "LAUNCHES",
		LongestLabel: formatDurationShort(w.LongestSessionS),
		Suspends:     w.TotalSuspends,
		FavoriteSite: "roaming",
		SleepDrain:   "N/A",
	}
	if w.SessionHistoryOnly {
		data.RunsLabel = "SESSIONS"
		data.HistoryNote = "Period view counts dated sessions only (legacy totals without session history excluded)"
	}
	if w.FavoriteSite != "" {
		data.FavoriteSite = truncateRunes(w.FavoriteSite, 16)
	}
	if w.AvgSleepDrainPctPerH != nil {
		data.SleepDrain = fmt.Sprintf("%.2f%%/h", *w.AvgSleepDrainPctPerH)
	}
	if len(w.TopGames) > 0 {
		g := w.TopGames[0]
		data.HasTopGame = true
		nameLen := len([]rune(g.Name))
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

	colors := []string{"#58a6ff", "#3fb950", "#d2a8ff"}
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
			Color: colors[i],
		})
	}

	var buf bytes.Buffer
	buf.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	if err := wrappedCardTmpl.Execute(&buf, data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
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
      <stop offset="0%" stop-color="#0b1020"/>
      <stop offset="55%" stop-color="#111827"/>
      <stop offset="100%" stop-color="#1a1230"/>
    </linearGradient>
    <linearGradient id="accent" x1="0" y1="0" x2="1" y2="0">
      <stop offset="0%" stop-color="#38bdf8"/>
      <stop offset="50%" stop-color="#4ade80"/>
      <stop offset="100%" stop-color="#c084fc"/>
    </linearGradient>
  </defs>

  <rect width="1080" height="1350" fill="url(#bg)"/>
  <rect x="40" y="40" width="1000" height="1270" rx="36" fill="#0f172a" fill-opacity="0.72" stroke="#334155" stroke-width="2"/>
  <rect x="80" y="88" width="920" height="6" rx="3" fill="url(#accent)"/>

  <!-- Header -->
  <text x="80" y="156" fill="#38bdf8" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="26" font-weight="700" letter-spacing="4">MUOS GAMING WRAPPED</text>
  <rect x="740" y="122" width="260" height="46" rx="23" fill="#1e293b" stroke="#475569" stroke-width="1.5"/>
  <text x="870" y="153" text-anchor="middle" fill="#e2e8f0" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="22" font-weight="700">{{.PeriodLabel}}</text>
  <text x="80" y="202" fill="#94a3b8" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="28" font-weight="600">{{.DeviceLabel}}</text>

  <!-- Hero Playtime -->
  <text x="80" y="346" fill="#f8fafc" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="136" font-weight="800">{{.TotalHours}}</text>
  <text x="84" y="392" fill="#94a3b8" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="22" letter-spacing="3">TOTAL PLAYTIME</text>

  <!-- 3 KPI tiles -->
  <rect x="80" y="430" width="290" height="118" rx="20" fill="#1e293b" fill-opacity="0.8"/>
  <text x="110" y="476" fill="#94a3b8" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="18" letter-spacing="2">TITLES</text>
  <text x="110" y="526" fill="#f8fafc" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="44" font-weight="700">{{.TotalTitles}}</text>

  <rect x="395" y="430" width="290" height="118" rx="20" fill="#1e293b" fill-opacity="0.8"/>
  <text x="425" y="476" fill="#94a3b8" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="18" letter-spacing="2">{{.RunsLabel}}</text>
  <text x="425" y="526" fill="#f8fafc" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="44" font-weight="700">{{.TotalRuns}}</text>

  <rect x="710" y="430" width="290" height="118" rx="20" fill="#1e293b" fill-opacity="0.8"/>
  <text x="740" y="476" fill="#94a3b8" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="18" letter-spacing="2">LONGEST RUN</text>
  <text x="740" y="526" fill="#4ade80" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="40" font-weight="700">{{.LongestLabel}}</text>

  <!-- #1 Top Game -->
  <rect x="80" y="578" width="920" height="136" rx="22" fill="#172554" fill-opacity="0.65" stroke="#38bdf8" stroke-width="1.5"/>
  <text x="112" y="618" fill="#38bdf8" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="18" font-weight="700" letter-spacing="3">#1 MOST PLAYED GAME</text>
  {{- if .HasTopGame}}
  <text x="112" y="664" fill="#f8fafc" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="{{.TopGameFontSize}}" font-weight="800">{{.TopGameName}}</text>
  <text x="112" y="698" fill="#cbd5e1" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="20">{{.TopGameMeta}}</text>
  {{- else}}
  <text x="112" y="668" fill="#94a3b8" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="30" font-weight="600">No sessions recorded in this period</text>
  {{- end}}

  <!-- Top Systems -->
  <text x="80" y="760" fill="#94a3b8" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="20" font-weight="700" letter-spacing="3">TOP SYSTEMS</text>
  {{- range .Systems}}
  <text x="80" y="{{.Y}}" fill="#e2e8f0" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="26" font-weight="600">#{{.Rank}}  {{.Name}}</text>
  <text x="1000" y="{{.Y}}" text-anchor="end" fill="#cbd5e1" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="24" font-weight="700">{{.Hours}}</text>
  <rect x="80" y="{{.Y}}" transform="translate(0, 14)" width="920" height="18" rx="9" fill="#1e293b"/>
  <rect x="80" y="{{.Y}}" transform="translate(0, 14)" width="{{.BarW}}" height="18" rx="9" fill="{{.Color}}"/>
  {{- end}}

  <!-- Hardware & Roaming strip -->
  <rect x="80" y="1080" width="920" height="114" rx="20" fill="#1e293b" fill-opacity="0.72"/>
  <text x="116" y="1120" fill="#94a3b8" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="17" letter-spacing="2">S3 SLEEP DRAIN</text>
  <text x="116" y="1166" fill="#fb923c" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="34" font-weight="700">{{.SleepDrain}}</text>

  <text x="436" y="1120" fill="#94a3b8" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="17" letter-spacing="2">SUSPENDS</text>
  <text x="436" y="1166" fill="#c084fc" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="34" font-weight="700">{{.Suspends}}</text>

  <text x="720" y="1120" fill="#94a3b8" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="17" letter-spacing="2">TOP SITE</text>
  <text x="720" y="1166" fill="#38bdf8" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="34" font-weight="700">{{.FavoriteSite}}</text>

  <!-- Footer -->
  {{- if .HistoryNote}}
  <text x="80" y="1232" fill="#64748b" font-family="-apple-system, BlinkMacSystemFont, Segoe UI, Roboto, sans-serif" font-size="17">{{.HistoryNote}}</text>
  {{- end}}
  <text x="80" y="1276" fill="#64748b" font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="19">self-hosted via github.com/websanya/muos-observer</text>
</svg>
`))
