package httpserver

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"image"
	"image/color"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/websanya/muos-observer/internal/artwork"
	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/model"
	"github.com/websanya/muos-observer/internal/store"
)

func TestWebUIAndWrappedCardSVGEscaping(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()

	ctx := context.Background()
	evilName := `A & B <script>alert("xss")</script>.nes`
	now := time.Now().UTC()
	start := now.Add(-2 * time.Hour).Unix()

	_ = st.UpsertGame(ctx, model.GameRecord{
		DeviceID: "rg40xxh", GameKey: "fc/evil.nes", Name: evilName,
		System: "Nintendo NES & Famicom", Launches: 4, TotalTimeS: 7200, LongestSessS: 3600, UpdatedAt: now.Unix(),
	})
	_, _ = st.InsertSessionIfNew(ctx, model.SessionRecord{
		DeviceID: "rg40xxh", GameKey: "fc/evil.nes", GameName: evilName,
		System: "Nintendo NES & Famicom", StartAt: start, EndAt: start + 3600, LengthS: 3600,
		Core: "fceumm", Runtime: "retroarch", Site: "home", Suspends: 2, Origin: "tracker", RecordedAt: now.Unix(),
	})

	snap := model.FleetSnapshot{
		SchemaVersion: 1, At: now.Unix(), Observer: model.ObserverInfo{OK: 1, Version: "1.1.0"},
		Devices: map[string]model.DeviceSnapshot{
			"rg40xxh": {ID: "rg40xxh", Name: "Anbernic <RG40XX>", Online: 1, Valid: 1},
		},
	}

	srv, err := New(config.HTTPSinkConfig{
		Enabled: true,
		Listen:  "127.0.0.1:0",
		API:     config.HTTPFeatureConfig{Enabled: true},
	}, nil, stubSnaps{snap: snap}, nil, st)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	// 1. Dashboard HTML and Wrapped HTML load with text/html.
	for _, path := range []string{"/", "/wrapped"} {
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s expected 200, got %d", path, rec.Code)
		}
		if path == "/wrapped" {
			body := rec.Body.String()
			for _, want := range []string{`@websanya`, `Support on Boosty`, `href="https://boosty.to/websanya" rel="noreferrer"`} {
				if !strings.Contains(body, want) {
					t.Fatalf("wrapped page missing %q", want)
				}
			}
		}
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
			t.Fatalf("GET %s unexpected content-type %q", path, ct)
		}
	}

	// 2. Wrapped SVG card must parse as strict XML with XSS payloads escaped.
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/wrapped/card.svg?device=rg40xxh&period=year", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /wrapped/card.svg expected 200, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "image/svg+xml") {
		t.Fatalf("unexpected svg content-type %q", ct)
	}
	svg := rec.Body.String()
	if strings.Contains(svg, "boosty.to/websanya") {
		t.Fatal("support link leaked into SVG export")
	}
	if !strings.HasPrefix(svg, "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<svg ") {
		t.Fatalf("SVG missing unescaped XML prolog, starts with: %q", svg[:min(60, len(svg))])
	}
	if strings.Contains(svg, "<script>") {
		t.Fatalf("unescaped <script> tag found in SVG output")
	}
	if !strings.Contains(svg, "dated sessions only") {
		t.Fatalf("expected period disclosure note in filtered SVG")
	}
	var parsed any
	if err := xml.Unmarshal([]byte(svg), &parsed); err != nil {
		t.Fatalf("generated SVG is not valid XML: %v", err)
	}

	// 3. Long classic titles (e.g. 34 runes) scale down to 32px instead of truncating prematurely.
	longSummary := &model.WrappedSummary{
		Period:         "all",
		TotalPlaytimeS: 167580,
		TotalTitles:    1,
		TotalLaunches:  45,
		TopGames: []model.GameRecord{{
			Name: "Castlevania - Circle of the Moon", System: "Nintendo Game Boy Advance", TotalTimeS: 167580, Launches: 45,
		}},
	}
	longSVGBytes, err := RenderWrappedCardSVG(longSummary, "Anbernic RG40XX H")
	if err != nil {
		t.Fatalf("RenderWrappedCardSVG long title: %v", err)
	}
	longSVG := string(longSVGBytes)
	if !strings.Contains(longSVG, "Castlevania - Circle of the Moon") {
		t.Fatalf("expected full 32-rune title without truncation, got:\n%s", longSVG)
	}
	if !strings.Contains(longSVG, `font-size="32"`) {
		t.Fatalf("expected scaled font-size=\"32\" for medium-long title")
	}
}

func TestWrappedCardThemesArtworkAndRAIntegration(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	ctx := context.Background()
	now := time.Now().UTC().Unix()
	_ = st.UpsertGame(ctx, model.GameRecord{
		DeviceID: "rg40xxh", GameKey: "gba/metroid-fusion.gba",
		Name: "Metroid Fusion", System: "Nintendo Game Boy Advance",
		Launches: 18, TotalTimeS: 64800, LongestSessS: 5400, UpdatedAt: now,
	})
	_ = st.UpsertRAGames(ctx, []model.RAGameRecord{
		{
			RAGameID: 555, ConsoleID: 5, ConsoleName: "Game Boy Advance",
			Title: "Metroid Fusion", MaxPossible: 52, NumAwarded: 38, NumAwardedHardcore: 38,
			HighestAwardKind: "beaten-hardcore", SyncedAt: now,
		},
	})

	art, err := artwork.New(config.ArtworkConfig{MaxDownloadBytes: 4 << 20, MaxDimension: 4096, ThumbMaxEdge: 240}, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer art.Close()

	img := image.NewNRGBA(image.Rect(0, 0, 120, 120))
	for y := 0; y < 120; y++ {
		for x := 0; x < 120; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 230, G: 77, B: 86, A: 255})
		}
	}
	artID, err := art.RegisterGeneratedPNG("Nintendo Game Boy Advance", "Metroid Fusion", img)
	if err != nil {
		t.Fatal(err)
	}

	activeGame := "Metroid Fusion"
	activeSys := "Nintendo Game Boy Advance"
	snap := model.FleetSnapshot{
		SchemaVersion: 1, At: now, Observer: model.ObserverInfo{OK: 1, Version: "1.2.0"},
		Devices: map[string]model.DeviceSnapshot{
			"rg40xxh": {
				ID: "rg40xxh", Name: "Anbernic RG40XX H", Online: 1, Valid: 1,
				Values: model.DeviceValues{ActiveGame: &activeGame, ActiveSystem: &activeSys},
			},
		},
	}

	srv, err := NewWithOptions(config.HTTPSinkConfig{
		Enabled: true, Listen: "127.0.0.1:0", API: config.HTTPFeatureConfig{Enabled: true},
	}, nil, stubSnaps{snap: snap}, nil, st, WithArtwork(art), WithRAInfo(true, "demo-player"))
	if err != nil {
		t.Fatal(err)
	}

	// 1. /api/v1/artwork/{id} serves valid cached thumbnail with private cache header, rejects bad IDs.
	recArt := httptest.NewRecorder()
	srv.Handler().ServeHTTP(recArt, httptest.NewRequest(http.MethodGet, "/api/v1/artwork/"+artID, nil))
	if recArt.Code != http.StatusOK || recArt.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatalf("expected 200 image/jpeg, got %d %q", recArt.Code, recArt.Header().Get("Content-Type"))
	}
	if cc := recArt.Header().Get("Cache-Control"); !strings.Contains(cc, "max-age=3600") {
		t.Fatalf("expected artwork cache-control header, got %q", cc)
	}
	recBad := httptest.NewRecorder()
	srv.Handler().ServeHTTP(recBad, httptest.NewRequest(http.MethodGet, "/api/v1/artwork/not-a-hex-id", nil))
	if recBad.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for invalid artwork id, got %d", recBad.Code)
	}

	// 2. /api/v1/status attaches ActiveArtworkID and ActiveAchievements.
	recStatus := httptest.NewRecorder()
	srv.Handler().ServeHTTP(recStatus, httptest.NewRequest(http.MethodGet, "/api/v1/status", nil))
	var gotSnap model.FleetSnapshot
	if err := json.Unmarshal(recStatus.Body.Bytes(), &gotSnap); err != nil {
		t.Fatal(err)
	}
	dev := gotSnap.Devices["rg40xxh"]
	if dev.Values.ActiveArtworkID == nil || *dev.Values.ActiveArtworkID != artID {
		t.Fatalf("expected ActiveArtworkID=%q, got %v", artID, dev.Values.ActiveArtworkID)
	}
	if dev.Values.ActiveAchievements == nil || dev.Values.ActiveAchievements.Unlocked != 38 {
		t.Fatalf("expected ActiveAchievements unlocked=38, got %+v", dev.Values.ActiveAchievements)
	}

	// 3. All 3 SVG themes render valid XML, embed data URI cleanly without #ZgotmplZ, and include RA summary.
	for _, tc := range []struct {
		theme string
		token string
	}{
		{"default", "#0b1020"},
		{"daylight", "#f4ede0"},
		{"midnight", "#201b36"},
	} {
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/wrapped/card.svg?theme="+tc.theme, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("theme %s returned %d", tc.theme, rec.Code)
		}
		if csp := rec.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "img-src data:") {
			t.Fatalf("theme %s missing img-src data: CSP, got %q", tc.theme, csp)
		}
		svg := rec.Body.String()
		if strings.Contains(svg, "#ZgotmplZ") {
			t.Fatalf("theme %s contains html/template #ZgotmplZ sanitization failure", tc.theme)
		}
		if !strings.Contains(svg, "data:image/jpeg;base64,") {
			t.Fatalf("theme %s missing inline cover art data URI", tc.theme)
		}
		if !strings.Contains(svg, tc.token) {
			t.Fatalf("theme %s missing expected palette color %q", tc.theme, tc.token)
		}
		if !strings.Contains(svg, "RETROACHIEVEMENTS") || !strings.Contains(svg, "38 / 52") || !strings.Contains(svg, "BEATEN 38/52 RA") {
			t.Fatalf("theme %s missing RetroAchievements hero or top game pill", tc.theme)
		}
		var parsed any
		if err := xml.Unmarshal([]byte(svg), &parsed); err != nil {
			t.Fatalf("theme %s generated invalid XML: %v", tc.theme, err)
		}
	}
}
