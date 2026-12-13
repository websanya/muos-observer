package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/websanya/muos-observer/internal/artwork"
	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/engine"
	"github.com/websanya/muos-observer/internal/integrations/retroachievements"
	"github.com/websanya/muos-observer/internal/muos"
	"github.com/websanya/muos-observer/internal/sink/filesnapshot"
	"github.com/websanya/muos-observer/internal/sink/httpserver"
	"github.com/websanya/muos-observer/internal/sink/jsonl"
	"github.com/websanya/muos-observer/internal/sink/lokihttp"
	mqttsink "github.com/websanya/muos-observer/internal/sink/mqtt"
	"github.com/websanya/muos-observer/internal/source/webdashboard"
	"github.com/websanya/muos-observer/internal/store"
)

var version = "1.2.2"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "run":
		err = cmdRun(os.Args[2:])
	case "demo":
		err = cmdDemo(os.Args[2:])
	case "pack-muxzip":
		err = cmdPackMuxzip(os.Args[2:])
	case "validate":
		err = cmdValidate(os.Args[2:])
	case "probe":
		err = cmdProbe(os.Args[2:])
	case "init":
		err = cmdInit(os.Args[2:])
	case "doctor":
		err = cmdDoctor(os.Args[2:])
	case "healthcheck":
		err = cmdHealthcheck(os.Args[2:])
	case "version", "-v", "--version":
		fmt.Println("muos-observer", version)
		return
	case "-h", "--help", "help":
		usage()
		return
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `muos-observer %s: self-hosted telemetry and Gaming Wrapped for muOS Andromeda handhelds

Usage:
  muos-observer run         -config <path>              Run the observer daemon
  muos-observer demo        [-listen 0.0.0.0:9477]      Run an in-memory live demo with sample fixtures
  muos-observer init        -url <http://ip>            Probe handheld and write a minimal ready-to-run config.yaml
  muos-observer doctor      -config <path>              Run end-to-end live diagnostics (DB, listener, handheld, schema)
  muos-observer healthcheck [-url http://127.0.0.1:9477/healthz]  Check /healthz (exit 0 on HTTP 200; for Docker HEALTHCHECK)
  muos-observer pack-muxzip -url <url> -token <tok>     Build a .muxzip Archive Manager installer
  muos-observer validate    -config <path>              Validate YAML configuration
  muos-observer probe       -url <http://ip>            Probe a handheld (add -dump-sanitized <dir> for bug reports)
  muos-observer version                                 Print version
`, version)
}

func cmdValidate(args []string) error {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	cfgPath := fs.String("config", "", "path to YAML config file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *cfgPath == "" {
		return errors.New("-config is required")
	}
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		return err
	}
	fmt.Printf("config OK: %d device(s), store=%s\n", len(cfg.Devices), cfg.Store.SQLitePath)
	return nil
}

func cmdProbe(args []string) error {
	fs := flag.NewFlagSet("probe", flag.ContinueOnError)
	rawURL := fs.String("url", "", "handheld Web Dashboard base URL (e.g. http://192.168.1.50)")
	timeout := fs.Duration("timeout", 3*time.Second, "per-request timeout")
	jsonOut := fs.Bool("json", false, "output raw structured probe summary as JSON")
	dumpDir := fs.String("dump-sanitized", "", "write redacted status.json, detail.json, and tracker.json into this directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*rawURL) == "" {
		return errors.New("-url is required")
	}

	ep := config.EndpointConfig{
		Site: "probe",
		URL:  strings.TrimRight(strings.TrimSpace(*rawURL), "/"),
	}
	ctx := context.Background()

	if dir := strings.TrimSpace(*dumpDir); dir != "" {
		return dumpSanitizedFixtures(ctx, ep, *timeout, dir)
	}

	client := webdashboard.NewClient(*timeout, 4<<20)

	status, ferr := client.FetchStatus(ctx, ep)
	if ferr != nil {
		return fmt.Errorf("status.json: %w", ferr)
	}
	detail, derr := client.FetchDetail(ctx, ep)
	if derr != nil {
		return fmt.Errorf("detail.json: %w", derr)
	}
	tracker, terr := client.FetchTracker(ctx, ep)
	trackerCount := 0
	sessionCount := 0
	if terr == nil {
		trackerCount = len(tracker)
		for _, e := range tracker {
			sessionCount += len(e.Sessions)
		}
	}

	tempReading := detail.ParseTemperature()
	summary := map[string]any{
		"url": ep.URL,
		"identity": map[string]any{
			"serial":   detail.System.Serial,
			"mac":      detail.Network.MAC,
			"hostname": detail.Network.Hostname,
			"device":   detail.System.Device,
		},
		"os": map[string]any{
			"name":    status.Device.Name,
			"version": status.Device.Version,
			"build":   status.Device.Build,
			"kernel":  status.Device.Kernel,
		},
		"battery": map[string]any{
			"capacity":   status.Battery.Capacity,
			"voltage_mv": status.Battery.Voltage,
			"charging":   status.Battery.Charging,
			"health":     detail.Battery.Health,
		},
		"temperature":      tempReading,
		"temp_c":           tempReading.TempC,
		"uptime_s":         status.Uptime,
		"running_process":  status.Running.Process,
		"active_content":   status.Running.Content,
		"tracker_titles":   trackerCount,
		"tracker_sessions": sessionCount,
	}

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(summary)
	}

	fmt.Printf("Connected to %s (%s %s)\n", status.Device.Name, status.Device.Version, status.Device.Build)
	fmt.Printf("Identity snippet for config:\n")
	fmt.Printf("  identity:\n")
	fmt.Printf("    serial: %q\n", detail.System.Serial)
	fmt.Printf("    mac: %q\n", detail.Network.MAC)
	fmt.Printf("    hostname: %q\n", detail.Network.Hostname)
	fmt.Printf("    device: %q\n", detail.System.Device)
	tempLabel := "unavailable"
	if tempReading.RawTemp != nil {
		if tempReading.TempValid && tempReading.TempC != nil {
			tempLabel = fmt.Sprintf("%.1fC (raw=%d, unit=%s)", *tempReading.TempC, *tempReading.RawTemp, tempReading.TempUnit)
		} else {
			tempLabel = fmt.Sprintf("invalid/null (raw=%d, unit=%s)", *tempReading.RawTemp, tempReading.TempUnit)
		}
	}
	if status.Battery.Capacity != nil && status.Battery.Charging != nil && status.Uptime != nil {
		fmt.Printf("Telemetry: battery=%d%% charging=%d temp=%s uptime=%ds tracker=%d titles (%d sessions)\n",
			*status.Battery.Capacity, *status.Battery.Charging, tempLabel, *status.Uptime, trackerCount, sessionCount)
	} else {
		fmt.Printf("Temperature: %s\n", tempLabel)
	}
	if tempReading.Warning != "" {
		fmt.Printf("WARNING: temperature check: %s\n", tempReading.Warning)
	}
	return nil
}

func dumpSanitizedFixtures(ctx context.Context, ep config.EndpointConfig, timeout time.Duration, dir string) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("create output directory %q: %w", dir, err)
	}
	// Use a 16 MiB cap so handhelds with large tracker.json histories dump cleanly.
	client := webdashboard.NewClient(timeout, 16<<20)

	rawStatus, ferr := client.FetchRaw(ctx, ep, "/state/status.json")
	if ferr != nil {
		return fmt.Errorf("fetch /state/status.json: %w", ferr)
	}
	cleanStatus, err := muos.SanitizeStatus(rawStatus)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "status.json"), cleanStatus, 0o600); err != nil {
		return err
	}

	rawDetail, derr := client.FetchRaw(ctx, ep, "/state/detail.json")
	if derr != nil {
		return fmt.Errorf("fetch /state/detail.json: %w", derr)
	}
	cleanDetail, err := muos.SanitizeDetail(rawDetail)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "detail.json"), cleanDetail, 0o600); err != nil {
		return err
	}

	wroteTracker := false
	if rawTracker, terr := client.FetchRaw(ctx, ep, "/state/tracker.json"); terr == nil {
		cleanTracker, err := muos.SanitizeTracker(rawTracker)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "tracker.json"), cleanTracker, 0o600); err != nil {
			return err
		}
		wroteTracker = true
	}

	fmt.Printf("Wrote sanitized fixtures to %s (status.json, detail.json", dir)
	if wroteTracker {
		fmt.Print(", tracker.json")
	}
	fmt.Println(").")
	fmt.Println("Review the files before posting publicly in case a newer muOS build adds extra private fields.")
	return nil
}

func cmdRun(args []string) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	cfgPath := fs.String("config", "", "path to YAML config file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *cfgPath == "" {
		return errors.New("-config is required")
	}

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		return err
	}
	logger := buildLogger(cfg.Log)

	st, err := store.Open(cfg.Store.SQLitePath)
	if err != nil {
		return err
	}
	defer func() { _ = st.Close() }()

	var sinks []engine.Sink
	var jsonlSink *jsonl.Sink

	if cfg.Sinks.FileSnapshot.Enabled {
		mode, err := config.ParseFileMode(cfg.Sinks.FileSnapshot.Mode)
		if err != nil {
			return err
		}
		fsSink, err := filesnapshot.New(cfg.Sinks.FileSnapshot.Path, mode)
		if err != nil {
			return err
		}
		if strings.TrimSpace(cfg.Sinks.FileSnapshot.WrappedPath) != "" {
			if err := fsSink.SetWrappedExport(strings.TrimSpace(cfg.Sinks.FileSnapshot.WrappedPath), st); err != nil {
				return err
			}
		}
		sinks = append(sinks, fsSink)
	}

	if cfg.Sinks.JSONLEvents.Enabled {
		mode, err := config.ParseFileMode(cfg.Sinks.JSONLEvents.Mode)
		if err != nil {
			return err
		}
		js, err := jsonl.New(cfg.Sinks.JSONLEvents.Path, mode)
		if err != nil {
			return err
		}
		jsonlSink = js
		sinks = append(sinks, js)
	}

	if cfg.Sinks.LokiHTTP.Enabled {
		sinks = append(sinks, lokihttp.New(cfg.Sinks.LokiHTTP))
	}

	if cfg.Sinks.MQTT.Enabled {
		mqSink, err := mqttsink.New(cfg.Sinks.MQTT, cfg.Devices, logger)
		if err != nil {
			return fmt.Errorf("init mqtt sink: %w", err)
		}
		sinks = append(sinks, mqSink)
	}

	defer func() {
		for _, s := range sinks {
			_ = s.Close()
		}
	}()

	eng, err := engine.New(version, cfg, st, sinks, logger)
	if err != nil {
		return err
	}

	var artResolver *artwork.Resolver
	if cfg.Artwork.IsEnabled() {
		artResolver, err = artwork.New(cfg.Artwork, cfg.Artwork.CacheDir, logger)
		if err != nil {
			return fmt.Errorf("init artwork resolver: %w", err)
		}
		defer func() { _ = artResolver.Close() }()
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	var bgWG sync.WaitGroup
	raCfg := cfg.Integrations.RetroAchievements
	if raCfg.Enabled {
		apiKey, err := raCfg.ResolveAPIKey()
		if err != nil {
			return err
		}
		syncer, err := retroachievements.NewSyncer(raCfg, apiKey, st, artResolver, logger)
		if err != nil {
			return fmt.Errorf("init retroachievements syncer: %w", err)
		}
		bgWG.Add(1)
		go func() {
			defer bgWG.Done()
			syncer.Run(ctx)
		}()
	}

	var httpSrv *httpserver.Server
	if cfg.Sinks.HTTP.Enabled {
		httpSrv, err = httpserver.NewWithOptions(
			cfg.Sinks.HTTP,
			cfg.Devices,
			eng,
			eng,
			st,
			httpserver.WithArtwork(artResolver),
			httpserver.WithRAInfo(raCfg.Enabled, raCfg.Username),
		)
		if err != nil {
			return fmt.Errorf("init http server: %w", err)
		}
		if err := httpSrv.Start(); err != nil {
			return fmt.Errorf("start http server on %s: %w", cfg.Sinks.HTTP.Listen, err)
		}
		logger.Info("http server listening",
			"addr", cfg.Sinks.HTTP.Listen,
			"ingest_addr", cfg.Sinks.HTTP.Ingest.Listen,
			"api", cfg.Sinks.HTTP.API.Enabled,
			"ingest", cfg.Sinks.HTTP.Ingest.Enabled,
			"metrics", cfg.Sinks.HTTP.Metrics.Enabled,
		)
	}

	sighup := make(chan os.Signal, 1)
	signal.Notify(sighup, syscall.SIGHUP)
	defer signal.Stop(sighup)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-sighup:
				if jsonlSink != nil {
					if err := jsonlSink.Reopen(); err != nil {
						logger.Error("reopen jsonl log failed", "err", err)
					} else {
						logger.Info("reopened jsonl event log on SIGHUP")
					}
				}
			}
		}
	}()

	logger.Info("muos-observer started", "version", version, "devices", len(cfg.Devices), "sinks", len(sinks))
	if err := eng.Run(ctx); err != nil {
		return err
	}

	cancel()
	bgWG.Wait()

	if httpSrv != nil {
		shutCtx, shutCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutCancel()
		_ = httpSrv.Shutdown(shutCtx)
	}
	logger.Info("muos-observer stopped cleanly")
	return nil
}

func buildLogger(cfg config.LogConfig) *slog.Logger {
	var level slog.Level
	switch strings.ToLower(cfg.Level) {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}
	opts := &slog.HandlerOptions{Level: level}
	if strings.EqualFold(cfg.Format, "text") {
		return slog.New(slog.NewTextHandler(os.Stderr, opts))
	}
	return slog.New(slog.NewJSONHandler(os.Stderr, opts))
}
