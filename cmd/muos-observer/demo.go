package main

import (
	"context"
	"flag"
	"fmt"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/engine"
	"github.com/websanya/muos-observer/internal/model"
	"github.com/websanya/muos-observer/internal/muos"
	"github.com/websanya/muos-observer/internal/sink/httpserver"
	"github.com/websanya/muos-observer/internal/store"
	"github.com/websanya/muos-observer/testdata/andromeda"
)

func cmdDemo(args []string) error {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	listen := fs.String("listen", "0.0.0.0:9477", "address to bind the demo HTTP server")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg, err := config.Parse([]byte(fmt.Sprintf(`
log:
  level: info
  format: text
store:
  sqlite_path: ":memory:"
devices:
  - id: rg40xxh
    name: "Anbernic RG40XX H (Demo)"
    model: rg40xx-h
    identity:
      serial: "0000000000000000001"
      mac: "02:00:00:00:00:01"
    web_dashboard:
      enabled: false
    push:
      enabled: true
      token: %q
      default_site: roaming
      site_by_gateway:
        "192.0.2.1": home
sinks:
  http:
    enabled: true
    listen: %q
    api:
      enabled: true
    ingest:
      enabled: true
    metrics:
      enabled: true
`, strings.Repeat("d", 64), *listen)))
	if err != nil {
		return err
	}
	logger := buildLogger(cfg.Log)

	st, err := store.Open(":memory:")
	if err != nil {
		return err
	}
	defer st.Close()

	eng, err := engine.New(version+"-demo", cfg, st, nil, logger)
	if err != nil {
		return err
	}

	// Keep POST /api/v1/ingest disabled on the demo HTTP listener by passing nil ingester.
	httpCfg := cfg.Sinks.HTTP
	httpCfg.Ingest.Enabled = false
	srv, err := httpserver.New(httpCfg, cfg.Devices, eng, nil, st)
	if err != nil {
		return err
	}
	if err := srv.Start(); err != nil {
		return fmt.Errorf("start demo server on %s: %w", *listen, err)
	}

	rawPlaying, err := andromeda.FS.ReadFile("status_playing.json")
	if err != nil {
		return err
	}
	rawIdle, err := andromeda.FS.ReadFile("status_idle.json")
	if err != nil {
		return err
	}
	rawDetail, err := andromeda.FS.ReadFile("detail.json")
	if err != nil {
		return err
	}
	rawTracker, err := andromeda.FS.ReadFile("tracker.json")
	if err != nil {
		return err
	}

	stPlaying, err := muos.ParseStatus(rawPlaying)
	if err != nil {
		return err
	}
	stIdle, err := muos.ParseStatus(rawIdle)
	if err != nil {
		return err
	}
	detail, err := muos.ParseDetail(rawDetail)
	if err != nil {
		return err
	}
	tracker, err := muos.ParseTracker(rawTracker)
	if err != nil {
		return err
	}

	// Shift fixture session timestamps relative to today so year/month/30d Wrapped filters have live data.
	now := time.Now().UTC()
	var latestEnd int64
	for _, entry := range tracker {
		for _, s := range entry.Sessions {
			if end := s.Start + s.Length; end > latestEnd {
				latestEnd = end
			}
		}
	}
	if latestEnd > 0 {
		shift := now.Add(-6 * time.Hour).Unix() - latestEnd
		for i := range tracker {
			if tracker[i].LastPlayed > 0 {
				tracker[i].LastPlayed += shift
			}
			if tracker[i].FirstPlayed > 0 {
				tracker[i].FirstPlayed += shift
			}
			for j := range tracker[i].Sessions {
				tracker[i].Sessions[j].Start += shift
			}
		}
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// Seed realistic demo games/sessions and S3 sleep drain samples alongside fixtures.
	demoGames := []struct {
		key, name, sys, core string
		launches             int
		totalS, longestS     int64
		sessStart            time.Duration
		sessLen              int64
		suspends             int
		site                 string
	}{
		{"gba/metroid-fusion.gba", "Metroid Fusion", "Nintendo Game Boy Advance", "mgba", 18, 64800, 6120, -4 * time.Hour, 5400, 5, "home"},
		{"sfc/chrono-trigger.sfc", "Chrono Trigger", "Nintendo SNES - SFC", "snes9x", 14, 46800, 5400, -28 * time.Hour, 4800, 4, "home"},
		{"ps/symphony-of-the-night.chd", "Castlevania: Symphony of the Night", "Sony PlayStation", "pcsx_rearmed", 9, 25200, 3900, -52 * time.Hour, 3900, 3, "roaming"},
	}
	for _, g := range demoGames {
		stAt := now.Add(g.sessStart).Unix()
		_ = st.UpsertGame(ctx, model.GameRecord{
			DeviceID: "rg40xxh", GameKey: g.key, Name: g.name, System: g.sys,
			Launches: g.launches, TotalTimeS: g.totalS, FirstPlayedAt: now.Add(-60 * 24 * time.Hour).Unix(),
			LastPlayedAt: stAt + g.sessLen, LastSessionS: g.sessLen, LongestSessS: g.longestS,
			LastCore: g.core, LastRuntime: "retroarch", LastMode: "handheld", UpdatedAt: now.Unix(),
		})
		_, _ = st.InsertSessionIfNew(ctx, model.SessionRecord{
			DeviceID: "rg40xxh", GameKey: g.key, GameName: g.name, System: g.sys,
			StartAt: stAt, EndAt: stAt + g.sessLen, LengthS: g.sessLen,
			Core: g.core, Runtime: "retroarch", Mode: "handheld", Site: g.site,
			Suspends: g.suspends, Ended: "normal", Origin: "tracker", RecordedAt: now.Unix(),
		})
	}
	_ = st.InsertSleepDrain(ctx, model.SleepDrainRecord{
		DeviceID: "rg40xxh", MeasuredAt: now.Add(-14 * time.Hour).Unix(), Site: "home",
		SleepDurationS: 28800, BatteryBeforePct: 84, BatteryAfterPct: 81, DrainPct: 3, DrainRatePctPerH: 0.38,
	})
	_ = st.InsertSleepDrain(ctx, model.SleepDrainRecord{
		DeviceID: "rg40xxh", MeasuredAt: now.Add(-38 * time.Hour).Unix(), Site: "home",
		SleepDurationS: 25200, BatteryBeforePct: 72, BatteryAfterPct: 69, DrainPct: 3, DrainRatePctPerH: 0.43,
	})

	seedStatus := func(base *muos.StatusPayload, uptimeOffset int64) *muos.StatusPayload {
		cp := *base
		cp.Epoch = time.Now().UTC().Unix()
		u := int64(3600) + uptimeOffset
		cp.Uptime = &u
		return &cp
	}

	detail.Epoch = now.Unix()
	if err := eng.IngestPush(ctx, "rg40xxh", "home", seedStatus(stPlaying, 0), detail, tracker); err != nil {
		return fmt.Errorf("seed demo data: %w", err)
	}

	displayAddr := *listen
	if strings.HasPrefix(displayAddr, "0.0.0.0:") {
		displayAddr = "localhost:" + strings.TrimPrefix(displayAddr, "0.0.0.0:")
	}
	fmt.Printf("muos-observer demo listening on http://%s\n", displayAddr)
	fmt.Printf("  Dashboard:      http://%s/\n", displayAddr)
	fmt.Printf("  Gaming Wrapped: http://%s/wrapped\n", displayAddr)
	fmt.Printf("  Wrapped SVG:    http://%s/wrapped/card.svg\n", displayAddr)
	fmt.Printf("  Prometheus:     http://%s/metrics\n", displayAddr)
	fmt.Println("Press Ctrl+C to stop.")

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	var tick int64
	for {
		select {
		case <-ctx.Done():
			shutCtx, shutCancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer shutCancel()
			_ = srv.Shutdown(shutCtx)
			return nil
		case <-ticker.C:
			tick++
			base := stPlaying
			if tick%3 == 0 {
				base = stIdle
			}
			_ = eng.IngestPush(ctx, "rg40xxh", "home", seedStatus(base, tick*15), nil, nil)
		}
	}
}
