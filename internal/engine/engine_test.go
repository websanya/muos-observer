package engine

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/model"
	"github.com/websanya/muos-observer/internal/store"
)

type memorySink struct {
	mu     sync.Mutex
	snaps  []model.FleetSnapshot
	events []model.Event
}

func (m *memorySink) Name() string { return "memory" }
func (m *memorySink) PublishSnapshot(_ context.Context, snap model.FleetSnapshot) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.snaps = append(m.snaps, snap)
	return nil
}
func (m *memorySink) PublishEvents(_ context.Context, events []model.Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, events...)
	return nil
}
func (m *memorySink) Close() error { return nil }

func readTestdata(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "andromeda", name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	return b
}

func TestEngineLiveGameplayTrackerIdempotencyAndSleepDrain(t *testing.T) {
	detailRaw := readTestdata(t, "detail.json")
	trackerRaw := readTestdata(t, "tracker.json")

	var mu sync.Mutex
	online := true
	playing := false
	battery := 80
	charging := 0
	uptime := int64(1000)
	now := time.Unix(1796376080, 0).UTC()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		isOnline := online
		isPlaying := playing
		bat := battery
		chg := charging
		up := uptime
		epoch := now.Unix()
		mu.Unlock()

		if !isOnline {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		switch r.URL.Path {
		case "/state/status.json":
			var runningContent any
			proc := "muxfrontend"
			if isPlaying {
				proc = "retroarch"
				runningContent = map[string]any{
					"name":   "Sample Andromeda (USA)",
					"system": "Nintendo NES - Famicom",
					"core":   "fceumm_libretro.so",
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"epoch":   epoch,
				"uptime":  up,
				"address": "192.0.2.50",
				"device": map[string]any{
					"name":    "Anbernic RG40-H",
					"version": "2606.0_ANDROMEDA",
					"build":   "db2a3bd0",
					"kernel":  "Linux 4.9.170",
				},
				"battery": map[string]any{
					"capacity": bat,
					"voltage":  4000,
					"charging": chg,
				},
				"running": map[string]any{
					"process": proc,
					"module":  "",
					"elapsed": nil,
					"content": runningContent,
				},
				"activity": map[string]any{
					"titles":     3,
					"launches":   12,
					"total_time": 2336,
				},
			})
		case "/state/detail.json":
			_, _ = w.Write(detailRaw)
		case "/state/tracker.json":
			_, _ = w.Write(trackerRaw)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	cfg, err := config.Parse([]byte(`
store:
  sqlite_path: ":memory:"
devices:
  - id: rg40xxh
    name: "Anbernic RG40XX H"
    model: rg40xx-h
    identity:
      serial: "0000000000000000001"
    web_dashboard:
      enabled: true
      timeout: 1s
      session_grace: 120s
      endpoints:
        - site: home
          url: ` + srv.URL + `
analytics:
  sleep_drain:
    min_duration: 30m
    max_duration: 72h
`))
	if err != nil {
		t.Fatalf("parse cfg: %v", err)
	}

	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer st.Close()

	sink := &memorySink{}
	eng, err := New("test", cfg, st, []Sink{sink}, nil)
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}
	eng.nowFn = func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return now
	}

	// 1. Initial poll: online + ingests 2 tracker sessions once.
	eng.PollOnce(context.Background())
	wrapped, err := st.Wrapped(context.Background(), "rg40xxh")
	if err != nil {
		t.Fatalf("wrapped: %v", err)
	}
	if wrapped.SessionCount != 2 || wrapped.TotalTitles != 3 {
		t.Fatalf("expected 2 sessions & 3 titles, got %+v", wrapped)
	}

	// 2. Start playing, then short Wi-Fi blip (< session_grace), then back: session must NOT split.
	mu.Lock()
	playing = true
	now = now.Add(20 * time.Second)
	uptime += 20
	mu.Unlock()
	eng.PollOnce(context.Background())

	mu.Lock()
	online = false
	now = now.Add(30 * time.Second)
	mu.Unlock()
	eng.PollOnce(context.Background())

	mu.Lock()
	online = true
	now = now.Add(30 * time.Second)
	uptime += 60
	mu.Unlock()
	eng.PollOnce(context.Background())

	for _, ev := range sink.events {
		if ev.Event == "game_stopped" {
			t.Fatalf("session should not have been stopped during brief Wi-Fi blip: %+v", ev)
		}
	}

	// 3. Exit game, go offline for 2h, wake up with -4% battery & monotonic uptime -> sleep_drain_measured.
	mu.Lock()
	playing = false
	now = now.Add(20 * time.Second)
	uptime += 20
	mu.Unlock()
	eng.PollOnce(context.Background())

	mu.Lock()
	online = false
	now = now.Add(20 * time.Second)
	mu.Unlock()
	eng.PollOnce(context.Background())

	mu.Lock()
	online = true
	battery = 76
	now = now.Add(2 * time.Hour)
	uptime += 10 // monotonic (not rebooted)
	mu.Unlock()
	eng.PollOnce(context.Background())

	foundSleepDrain := false
	sessionRecordedCount := 0
	for _, ev := range sink.events {
		if ev.Event == "sleep_drain_measured" {
			foundSleepDrain = true
			if ev.Payload["sleep_drain_pct"] != float64(4) {
				t.Fatalf("unexpected sleep_drain_pct: %+v", ev.Payload)
			}
		}
		if ev.Event == "session_recorded" {
			sessionRecordedCount++
		}
	}
	if !foundSleepDrain {
		t.Fatalf("expected sleep_drain_measured event, events=%+v", sink.events)
	}
	if sessionRecordedCount != 2 {
		t.Fatalf("expected exactly 2 idempotent session_recorded events across all polls, got %d", sessionRecordedCount)
	}
}

func TestEngineSymmetricPastClockSkewDoesNotMarkStale(t *testing.T) {
	detailRaw := readTestdata(t, "detail.json")
	trackerRaw := readTestdata(t, "tracker.json")
	uptime := int64(50)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/state/status.json":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"epoch":   int64(1000), // 1970 clock before NTP sync!
				"uptime":  uptime,
				"address": "192.0.2.50",
				"device":  map[string]any{"name": "Anbernic RG40-H", "version": "2606.0_ANDROMEDA"},
				"battery": map[string]any{"capacity": 85, "voltage": 4050, "charging": 0},
				"running": map[string]any{"process": "muxfrontend", "module": "muxplore"},
			})
		case "/state/detail.json":
			_, _ = w.Write(detailRaw)
		case "/state/tracker.json":
			_, _ = w.Write(trackerRaw)
		}
	}))
	defer srv.Close()

	cfg, err := config.Parse([]byte(`
store:
  sqlite_path: ":memory:"
devices:
  - id: rg40xxh
    name: "RG40XX H"
    web_dashboard:
      enabled: true
      max_clock_skew: 60s
      endpoints:
        - site: home
          url: ` + srv.URL + `
`))
	if err != nil {
		t.Fatalf("parse cfg: %v", err)
	}
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer st.Close()

	eng, err := New("test", cfg, st, nil, nil)
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}
	eng.PollOnce(context.Background())

	snap := eng.LatestSnapshot().Devices["rg40xxh"]
	if snap.Online != 1 || snap.Valid != 1 {
		t.Fatalf("expected live device with past RTC to remain online+valid, got %+v", snap)
	}
	if snap.SourceClockValid != 0 {
		t.Fatalf("expected source_clock_valid=0 for 1970 clock, got %d", snap.SourceClockValid)
	}
}
