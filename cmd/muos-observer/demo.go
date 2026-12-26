package main

import (
	"context"
	"flag"
	"fmt"
	"image"
	"image/color"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/websanya/muos-observer/internal/artwork"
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
	defer func() { _ = st.Close() }()

	eng, err := engine.New(version+"-demo", cfg, st, nil, logger)
	if err != nil {
		return err
	}

	artResolver, err := artwork.New(cfg.Artwork, "", logger)
	if err != nil {
		return err
	}
	defer func() { _ = artResolver.Close() }()
	seedDemoArtwork(artResolver)

	// Keep POST /api/v1/ingest disabled on the demo HTTP listener by passing nil ingester.
	httpCfg := cfg.Sinks.HTTP
	httpCfg.Listen = *listen
	httpCfg.Ingest.Enabled = false
	srv, err := httpserver.NewWithOptions(
		httpCfg,
		cfg.Devices,
		eng,
		nil,
		st,
		httpserver.WithArtwork(artResolver),
		httpserver.WithRAInfo(true, "demo-player"),
	)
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
		shift := now.Add(-6*time.Hour).Unix() - latestEnd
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
		Classification: model.SleepClassConfirmed, Confidence: model.SleepConfidenceHigh, OSVersion: "2606.0_ANDROMEDA",
	})
	_ = st.InsertSleepDrain(ctx, model.SleepDrainRecord{
		DeviceID: "rg40xxh", MeasuredAt: now.Add(-38 * time.Hour).Unix(), Site: "home",
		SleepDurationS: 25200, BatteryBeforePct: 72, BatteryAfterPct: 69, DrainPct: 3, DrainRatePctPerH: 0.43,
		Classification: model.SleepClassConfirmed, Confidence: model.SleepConfidenceHigh, OSVersion: "2606.0_ANDROMEDA",
	})
	_ = st.InsertSleepDrain(ctx, model.SleepDrainRecord{
		DeviceID: "rg40xxh", MeasuredAt: now.Add(-62 * time.Hour).Unix(), Site: "home",
		SleepDurationS: 14400, BatteryBeforePct: 65, BatteryAfterPct: 63, DrainPct: 2, DrainRatePctPerH: 0.50,
		Classification: model.SleepClassConfirmed, Confidence: model.SleepConfidenceMedium, OSVersion: "2606.0_ANDROMEDA",
	})
	_ = st.InsertSleepDrain(ctx, model.SleepDrainRecord{
		DeviceID: "rg40xxh", MeasuredAt: now.Add(-20 * time.Hour).Unix(), Site: "home",
		SleepDurationS: 5400, BatteryBeforePct: 50, BatteryAfterPct: 88,
		Classification: model.SleepClassChargingInterrupted, Reason: "charging detected or battery increased during offline interval",
		Excluded: true, OSVersion: "2606.0_ANDROMEDA",
	})

	// Parse the wake.trace fixture and shift its timestamps relative to now so
	// the latest wake lands 2h ago, preserving relative gaps between events.
	rawWake, err := andromeda.FS.ReadFile("wake.trace")
	if err != nil {
		return err
	}
	wakeEvents := muos.ParseWakeTraceRaw(string(rawWake))
	var latestWake int64
	for _, w := range wakeEvents {
		if w.LoggedAt > latestWake {
			latestWake = w.LoggedAt
		}
	}
	if latestWake > 0 {
		wakeShift := now.Add(-2*time.Hour).Unix() - latestWake
		for i := range wakeEvents {
			wakeEvents[i].LoggedAt += wakeShift
			wakeEvents[i].LoggedAtText = time.Unix(wakeEvents[i].LoggedAt, 0).UTC().Format("2006-01-02 15:04:05")
		}
	}
	for i := range wakeEvents {
		wakeEvents[i].DeviceID = "rg40xxh"
		wakeEvents[i].Site = "home"
	}

	_ = st.UpsertRAGames(ctx, []model.RAGameRecord{
		{
			RAGameID: 1201, ConsoleID: 5, ConsoleName: "Game Boy Advance", Title: "Metroid Fusion",
			MaxPossible: 52, NumAwarded: 38, NumAwardedHardcore: 38,
			ScoreAchieved: 310, ScoreAchievedHardcore: 310, PossibleScore: 420,
			HighestAwardKind: "beaten-hardcore", SyncedAt: now.Unix(),
		},
		{
			RAGameID: 1202, ConsoleID: 3, ConsoleName: "SNES", Title: "Chrono Trigger",
			MaxPossible: 60, NumAwarded: 60, NumAwardedHardcore: 60,
			ScoreAchieved: 550, ScoreAchievedHardcore: 550, PossibleScore: 550,
			HighestAwardKind: "mastered", SyncedAt: now.Unix(),
		},
		{
			RAGameID: 1203, ConsoleID: 12, ConsoleName: "PlayStation", Title: "Castlevania: Symphony of the Night",
			MaxPossible: 48, NumAwarded: 22, NumAwardedHardcore: 22,
			ScoreAchieved: 185, ScoreAchievedHardcore: 185, PossibleScore: 440,
			HighestAwardKind: "beaten-hardcore", SyncedAt: now.Unix(),
		},
		{
			RAGameID: 1204, ConsoleID: 7, ConsoleName: "NES", Title: "Sample Andromeda",
			MaxPossible: 24, NumAwarded: 14, NumAwardedHardcore: 14,
			ScoreAchieved: 95, ScoreAchievedHardcore: 95, PossibleScore: 200,
			HighestAwardKind: "", SyncedAt: now.Unix(),
		},
	})

	seedStatus := func(base *muos.StatusPayload, uptimeOffset int64) *muos.StatusPayload {
		cp := *base
		cp.Epoch = time.Now().UTC().Unix()
		u := int64(3600) + uptimeOffset
		cp.Uptime = &u
		return &cp
	}

	detail.Epoch = now.Unix()
	if err := eng.IngestPushWithWakeTrace(ctx, "rg40xxh", "home", "1.4.0", seedStatus(stPlaying, 0), detail, tracker, wakeEvents); err != nil {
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

func seedDemoArtwork(r *artwork.Resolver) {
	demos := []struct {
		sys, name string
		bg, bar   color.NRGBA
		accent    color.NRGBA
	}{
		{
			"Nintendo Game Boy Advance", "Metroid Fusion",
			color.NRGBA{22, 59, 92, 255}, color.NRGBA{45, 212, 191, 255}, color.NRGBA{244, 63, 94, 255},
		},
		{
			"Nintendo SNES - SFC", "Chrono Trigger",
			color.NRGBA{30, 58, 138, 255}, color.NRGBA{245, 158, 11, 255}, color.NRGBA{59, 130, 246, 255},
		},
		{
			"Sony PlayStation", "Castlevania: Symphony of the Night",
			color.NRGBA{30, 27, 75, 255}, color.NRGBA{239, 68, 68, 255}, color.NRGBA{248, 250, 252, 255},
		},
		{
			"Nintendo NES - Famicom", "Sample Andromeda (USA)",
			color.NRGBA{56, 21, 32, 255}, color.NRGBA{230, 77, 86, 255}, color.NRGBA{255, 210, 77, 255},
		},
		{
			"Nintendo NES - Famicom", "Sample Legacy (USA)",
			color.NRGBA{39, 32, 56, 255}, color.NRGBA{40, 168, 154, 255}, color.NRGBA{230, 77, 86, 255},
		},
	}
	for _, d := range demos {
		_, _ = r.RegisterGeneratedPNG(d.sys, d.name, makeDemoCartridgeArt(d.bg, d.bar, d.accent))
	}
}

// makeDemoCartridgeArt draws a 240x240 procedural retro cartridge cover for demo mode.
func makeDemoCartridgeArt(bg, bar, accent color.NRGBA) image.Image {
	const size = 240
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	shell := color.NRGBA{32, 27, 54, 255}
	frame := color.NRGBA{10, 8, 20, 255}
	hi := color.NRGBA{255, 255, 255, 48}

	fillRect := func(x0, y0, x1, y1 int, c color.NRGBA) {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				img.SetNRGBA(x, y, c)
			}
		}
	}

	fillRect(0, 0, size, size, shell)
	fillRect(8, 8, size-8, size-8, frame)
	fillRect(14, 14, size-14, size-14, bg)

	// Top cartridge grip ribs
	for rx := 22; rx < size-22; rx += 14 {
		fillRect(rx, 20, rx+8, 28, hi)
	}
	// Label header stripe
	fillRect(22, 42, size-22, 64, bar)
	// Geometric emblem in center
	fillRect(42, 84, size-42, 174, color.NRGBA{15, 23, 42, 255})
	fillRect(54, 96, 114, 156, accent)
	fillRect(126, 96, 186, 122, bar)
	fillRect(126, 134, 170, 156, color.NRGBA{246, 241, 230, 255})
	// Bottom accent trim
	fillRect(22, 192, size-22, 208, accent)
	return img
}
