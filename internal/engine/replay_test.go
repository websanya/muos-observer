package engine

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/model"
	"github.com/websanya/muos-observer/internal/muos"
	"github.com/websanya/muos-observer/internal/store"
)

func makeReplayStatus(epoch, uptime int64, bat, chg int, ip string, content *muos.RunningContent) *muos.StatusPayload {
	up := uptime
	b := bat
	c := chg
	proc := "muxfrontend"
	if content != nil {
		proc = "retroarch"
	}
	return &muos.StatusPayload{
		Epoch:   epoch,
		Uptime:  &up,
		Address: ip,
		Device: &muos.StatusDevice{
			Name:    "Anbernic RG40-H",
			Version: "2606.0_ANDROMEDA",
			Build:   "db2a3bd0",
			Kernel:  "Linux 4.9.170",
		},
		Battery: &muos.StatusBattery{
			Capacity: &b,
			Charging: &c,
		},
		Running: &muos.StatusRunning{
			Process: proc,
			Content: content,
		},
	}
}

func makeReplayDetail(serial, mac, ip, gw string, rawTemp int64) *muos.DetailPayload {
	rt := rawTemp
	return &muos.DetailPayload{
		System: &muos.DetailSystem{
			Version: "2606.0_ANDROMEDA",
			Device:  "rg40xx-h",
			Serial:  serial,
		},
		Network: &muos.DetailNetwork{
			Hostname: "muos-test",
			MAC:      mac,
			IP:       ip,
			Gateway:  gw,
		},
		Runtime: &muos.DetailRuntime{
			Temperature: &rt,
		},
	}
}

func makePushOnlyReplayEngine(t *testing.T, st *store.Store, nowPtr *time.Time) (*Engine, *memorySink) {
	t.Helper()
	cfg, err := config.Parse([]byte(`
store:
  sqlite_path: ":memory:"
devices:
  - id: rg40xxh
    name: "Anbernic RG40XX H"
    model: rg40xx-h
    identity:
      serial: "0000000000000000001"
      mac: "02:00:00:00:00:01"
    push:
      enabled: true
      token: "` + strings.Repeat("a", 64) + `"
      default_site: roaming
      freshness_limit: 180s
      max_clock_skew: 60s
      session_grace: 120s
      site_by_gateway:
        "192.0.2.1": home
sinks:
  http:
    enabled: true
    ingest:
      enabled: true
analytics:
  sleep_drain:
    min_duration: 30m
    max_duration: 72h
`))
	if err != nil {
		t.Fatalf("parse replay cfg: %v", err)
	}
	sink := &memorySink{}
	eng, err := New("test", cfg, st, []Sink{sink}, nil)
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}
	eng.nowFn = func() time.Time { return *nowPtr }
	return eng, sink
}

func TestReplaySleepHonestyAndBatteryLab(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer st.Close()

	now := time.Unix(1800000000, 0).UTC()
	eng, sink := makePushOnlyReplayEngine(t, st, &now)
	det := makeReplayDetail("0000000000000000001", "02:00:00:00:00:01", "192.0.2.50", "192.0.2.1", 42500)
	trackerBase := []muos.TrackerEntry{
		{Key: "gba/metroid.gba", Name: "Metroid Fusion", System: "Nintendo Game Boy Advance", TotalTime: 1000},
	}

	// Online baseline
	if err := eng.IngestPush(ctx, "rg40xxh", "home", makeReplayStatus(now.Unix(), 5000, 90, 0, "192.0.2.50", nil), det, trackerBase); err != nil {
		t.Fatalf("baseline push: %v", err)
	}

	// Scenario 1: Router reboot overnight (device stayed awake for 3h; uptime grew by 10800s) -> excluded offline_unknown
	now = now.Add(4 * time.Minute)
	eng.CheckPushExpiry(ctx, "rg40xxh")
	now = now.Add(3 * time.Hour)
	if err := eng.IngestPush(ctx, "rg40xxh", "home", makeReplayStatus(now.Unix(), 5000+10800, 75, 0, "192.0.2.50", nil), det, trackerBase); err != nil {
		t.Fatalf("router reboot wake: %v", err)
	}

	// Scenario 2: Wi-Fi drop while gaming offline (tracker total_time increased by 1800s) -> excluded offline_unknown
	now = now.Add(4 * time.Minute)
	eng.CheckPushExpiry(ctx, "rg40xxh")
	now = now.Add(2 * time.Hour)
	trackerPlayed := []muos.TrackerEntry{
		{Key: "gba/metroid.gba", Name: "Metroid Fusion", System: "Nintendo Game Boy Advance", TotalTime: 2800},
	}
	if err := eng.IngestPush(ctx, "rg40xxh", "home", makeReplayStatus(now.Unix(), 5000+10800+60, 65, 0, "192.0.2.50", nil), det, trackerPlayed); err != nil {
		t.Fatalf("offline play wake: %v", err)
	}

	// Scenario 3: Mid-offline charging (battery jumped 65 -> 95) -> excluded charging_interrupted
	now = now.Add(4 * time.Minute)
	eng.CheckPushExpiry(ctx, "rg40xxh")
	now = now.Add(2 * time.Hour)
	if err := eng.IngestPush(ctx, "rg40xxh", "home", makeReplayStatus(now.Unix(), 5000+10800+70, 95, 0, "192.0.2.50", nil), det, trackerPlayed); err != nil {
		t.Fatalf("charging wake: %v", err)
	}

	// Scenario 4: Reboot with RTC clock skew (uptime reset to 40, clock lagging 1 year in past) -> excluded reboot, not stale
	now = now.Add(4 * time.Minute)
	eng.CheckPushExpiry(ctx, "rg40xxh")
	now = now.Add(2 * time.Hour)
	skewedEpoch := now.Add(-365 * 24 * time.Hour).Unix()
	if err := eng.IngestPush(ctx, "rg40xxh", "home", makeReplayStatus(skewedEpoch, 40, 92, 0, "192.0.2.50", nil), det, trackerPlayed); err != nil {
		t.Fatalf("reboot skewed wake: %v", err)
	}
	if snap := eng.LatestSnapshot().Devices["rg40xxh"]; snap.Valid != 1 || snap.SourceClockValid != 0 {
		t.Fatalf("expected valid=1 with source_clock_valid=0 under RTC skew, got valid=%d clock_valid=%d", snap.Valid, snap.SourceClockValid)
	}

	// Scenario 5: Short 45m sleep with 1% drop -> valid confirmed_sleep, LOW confidence (quantization guard)
	now = now.Add(4 * time.Minute)
	eng.CheckPushExpiry(ctx, "rg40xxh")
	now = now.Add(45 * time.Minute)
	if err := eng.IngestPush(ctx, "rg40xxh", "home", makeReplayStatus(now.Unix(), 50, 91, 0, "192.0.2.50", nil), det, trackerPlayed); err != nil {
		t.Fatalf("short sleep wake: %v", err)
	}

	// Scenario 6: 3h confirmed sleep with 2% drop -> MEDIUM confidence
	now = now.Add(4 * time.Minute)
	eng.CheckPushExpiry(ctx, "rg40xxh")
	now = now.Add(3 * time.Hour)
	if err := eng.IngestPush(ctx, "rg40xxh", "home", makeReplayStatus(now.Unix(), 60, 89, 0, "192.0.2.50", nil), det, trackerPlayed); err != nil {
		t.Fatalf("3h sleep wake: %v", err)
	}

	// Scenario 7: 8h overnight confirmed sleep with 3% drop -> HIGH confidence
	now = now.Add(4 * time.Minute)
	eng.CheckPushExpiry(ctx, "rg40xxh")
	now = now.Add(8 * time.Hour)
	if err := eng.IngestPush(ctx, "rg40xxh", "home", makeReplayStatus(now.Unix(), 70, 86, 0, "192.0.2.50", nil), det, trackerPlayed); err != nil {
		t.Fatalf("8h sleep wake: %v", err)
	}

	// Scenario 8: Stale wake payload (valid clock offset? No, clock 10m behind server -> skew > 60s -> monotonic check;
	// test stale when sourceClockValid=true is impossible if freshness_limit > max_clock_skew, so test frozen uptime > freshness_limit)
	now = now.Add(10 * time.Second)
	if err := eng.IngestPush(ctx, "rg40xxh", "home", makeReplayStatus(now.Add(-2*time.Hour).Unix(), 70, 86, 0, "192.0.2.50", nil), det, trackerPlayed); err != nil {
		t.Fatalf("frozen uptime #1: %v", err)
	}
	now = now.Add(4 * time.Minute)
	if err := eng.IngestPush(ctx, "rg40xxh", "home", makeReplayStatus(now.Add(-2*time.Hour).Unix(), 70, 86, 0, "192.0.2.50", nil), det, trackerPlayed); err != nil {
		t.Fatalf("frozen uptime #2: %v", err)
	}
	if snap := eng.LatestSnapshot().Devices["rg40xxh"]; snap.Valid != 0 || snap.Error == nil || *snap.Error != string(model.ErrorStaleSource) {
		t.Fatalf("expected stale_source on frozen uptime payload, got valid=%d err=%v", snap.Valid, snap.Error)
	}

	lab, err := st.BatteryLab(ctx, "rg40xxh")
	if err != nil {
		t.Fatalf("BatteryLab: %v", err)
	}
	if lab.ValidSamples != 3 {
		t.Fatalf("expected 3 valid sleep intervals, got %d (%+v)", lab.ValidSamples, lab.Last7Nights)
	}
	if len(lab.ExcludedIntervals) != 4 {
		t.Fatalf("expected 4 excluded intervals (router reboot, offline play, charging, reboot), got %d (%+v)", len(lab.ExcludedIntervals), lab.ExcludedIntervals)
	}
	// Verify confidence levels (ordered newest first: 8h=high, 3h=medium, 45m=low)
	if lab.Last7Nights[0].Confidence != model.SleepConfidenceHigh ||
		lab.Last7Nights[1].Confidence != model.SleepConfidenceMedium ||
		lab.Last7Nights[2].Confidence != model.SleepConfidenceLow {
		t.Fatalf("unexpected confidence tiers: %s, %s, %s",
			lab.Last7Nights[0].Confidence, lab.Last7Nights[1].Confidence, lab.Last7Nights[2].Confidence)
	}
	if lab.MedianSleepDrainPctPerH == nil || lab.BestNight == nil || lab.WorstNight == nil {
		t.Fatalf("expected median/best/worst night populated: %+v", lab)
	}
	if lab.BestNight.DrainRatePctPerH >= lab.WorstNight.DrainRatePctPerH {
		t.Fatalf("expected best night rate < worst night rate, got best=%.2f worst=%.2f",
			lab.BestNight.DrainRatePctPerH, lab.WorstNight.DrainRatePctPerH)
	}
	// Verify all excluded intervals carry human-readable reasons.
	for _, ex := range lab.ExcludedIntervals {
		if ex.Reason == "" || !ex.Excluded {
			t.Errorf("excluded interval missing reason or excluded flag: %+v", ex)
		}
	}

	// Verify reboot event was emitted.
	sawReboot := false
	for _, ev := range sink.events {
		if ev.Event == "device_rebooted" {
			sawReboot = true
		}
	}
	if !sawReboot {
		t.Fatal("expected device_rebooted event in replay")
	}
}

func TestReplayObserverRestartMidSessionAndPushPullDedupAndIPChange(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer st.Close()

	var mu sync.Mutex
	now := time.Unix(1800100000, 0).UTC()
	endpoint1Online := true
	detailRaw := readTestdata(t, "detail.json")
	trackerRaw := readTestdata(t, "tracker.json")

	makeSrv := func(siteIP string, enabled *bool) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			ok := *enabled
			ep := now.Unix()
			mu.Unlock()
			if !ok {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			switch r.URL.Path {
			case "/state/status.json":
				_ = json.NewEncoder(w).Encode(makeReplayStatus(ep, 2000, 80, 0, siteIP, &muos.RunningContent{
					Name:   "Metroid Fusion",
					System: "Nintendo Game Boy Advance",
					Core:   "mgba",
				}))
			case "/state/detail.json":
				_, _ = w.Write(detailRaw)
			case "/state/tracker.json":
				_, _ = w.Write(trackerRaw)
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))
	}

	endpoint2Online := false
	srv1 := makeSrv("192.0.2.50", &endpoint1Online)
	defer srv1.Close()
	srv2 := makeSrv("198.51.100.77", &endpoint2Online)
	defer srv2.Close()

	cfgYAML := `
store:
  sqlite_path: ":memory:"
devices:
  - id: rg40xxh
    name: "Anbernic RG40XX H"
    model: rg40xx-h
    identity:
      serial: "0000000000000000001"
      mac: "02:00:00:00:00:01"
    web_dashboard:
      enabled: true
      timeout: 1s
      session_grace: 180s
      endpoints:
        - site: home
          url: ` + srv1.URL + `
        - site: office
          url: ` + srv2.URL + `
    push:
      enabled: true
      token: "` + strings.Repeat("b", 64) + `"
      default_site: roaming
sinks:
  http:
    enabled: true
    ingest:
      enabled: true
`
	cfg, err := config.Parse([]byte(cfgYAML))
	if err != nil {
		t.Fatalf("parse cfg: %v", err)
	}

	// 1. Start observer #1, poll on endpoint 1 -> starts live session & ingests 2 tracker sessions.
	sink1 := &memorySink{}
	eng1, err := New("test", cfg, st, []Sink{sink1}, nil)
	if err != nil {
		t.Fatalf("new eng1: %v", err)
	}
	eng1.nowFn = func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	eng1.PollOnce(ctx)

	// 2. Simulate observer restart mid-session 30s later (< session_grace) with IP changed to endpoint 2.
	mu.Lock()
	now = now.Add(30 * time.Second)
	endpoint1Online = false
	endpoint2Online = true
	mu.Unlock()

	sink2 := &memorySink{}
	eng2, err := New("test", cfg, st, []Sink{sink2}, nil)
	if err != nil {
		t.Fatalf("new eng2: %v", err)
	}
	eng2.nowFn = func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	eng2.PollOnce(ctx)

	for _, ev := range sink2.events {
		if ev.Event == "game_started" || ev.Event == "game_stopped" {
			t.Fatalf("observer restart mid-session should seamlessly continue active session, got %+v", ev)
		}
	}
	if snap := eng2.LatestSnapshot().Devices["rg40xxh"]; snap.Site != "office" || snap.Values.ActiveSessionDurationS == nil || *snap.Values.ActiveSessionDurationS != 30 {
		t.Fatalf("expected site=office and continuous session duration 30s, got site=%q dur=%v", snap.Site, snap.Values.ActiveSessionDurationS)
	}

	// 3. Push arrives 10s later with the exact same tracker sessions at a different server timestamp -> must remain idempotent!
	mu.Lock()
	now = now.Add(10 * time.Second)
	mu.Unlock()
	trackerEntries, _ := muos.ParseTracker(trackerRaw)
	detailObj, _ := muos.ParseDetail(detailRaw)
	if err := eng2.IngestPush(ctx, "rg40xxh", "office", makeReplayStatus(now.Unix(), 2040, 79, 0, "198.51.100.77", &muos.RunningContent{
		Name:   "Metroid Fusion",
		System: "Nintendo Game Boy Advance",
		Core:   "mgba",
	}), detailObj, trackerEntries); err != nil {
		t.Fatalf("push dedup: %v", err)
	}

	wr, err := st.Wrapped(ctx, "rg40xxh")
	if err != nil {
		t.Fatalf("Wrapped: %v", err)
	}
	if wr.SessionCount != 2 {
		t.Fatalf("expected exactly 2 deduplicated tracker sessions after pull+push, got %d", wr.SessionCount)
	}
}
