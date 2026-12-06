package httpserver

import (
	"context"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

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
