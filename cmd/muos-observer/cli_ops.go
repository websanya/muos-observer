package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/muos"
	"github.com/websanya/muos-observer/internal/source/webdashboard"
	"github.com/websanya/muos-observer/internal/store"
)

func defaultHealthcheckURL() string {
	listen := strings.TrimSpace(os.Getenv("MUOS_OBSERVER_LISTEN"))
	if listen == "" {
		listen = "127.0.0.1:9477"
	}
	return listenAddrToHealthURL(listen)
}

func listenAddrToHealthURL(listen string) string {
	host, port, err := net.SplitHostPort(strings.TrimSpace(listen))
	if err != nil || port == "" {
		return "http://127.0.0.1:9477/healthz"
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port) + "/healthz"
}

func cmdHealthcheck(args []string) error {
	fs := flag.NewFlagSet("healthcheck", flag.ContinueOnError)
	targetURL := fs.String("url", defaultHealthcheckURL(), "healthcheck URL (defaults to local /healthz)")
	timeout := fs.Duration("timeout", 3*time.Second, "HTTP request timeout")
	if err := fs.Parse(args); err != nil {
		return err
	}
	return runHealthcheck(context.Background(), strings.TrimSpace(*targetURL), *timeout)
}

func runHealthcheck(ctx context.Context, rawURL string, timeout time.Duration) error {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("invalid healthcheck URL %q", rawURL)
	}
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, u.String(), nil)
	if err != nil {
		return fmt.Errorf("build healthcheck request: %w", err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("healthcheck %s failed: %w", u.String(), err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthcheck %s returned HTTP %d", u.String(), resp.StatusCode)
	}
	return nil
}

func cmdInit(args []string) error {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	rawURL := fs.String("url", "", "handheld Web Dashboard base URL (e.g. http://192.168.1.50)")
	deviceID := fs.String("id", "", "short device ID for config (auto-detected if omitted)")
	deviceName := fs.String("name", "", "display name for device (auto-detected if omitted)")
	outPath := fs.String("out", "config.yaml", "path to write generated YAML config")
	sqlitePath := fs.String("sqlite", "./state.db", "SQLite database path written to config")
	timeout := fs.Duration("timeout", 3*time.Second, "per-request probe timeout")
	force := fs.Bool("force", false, "overwrite existing output file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*rawURL) == "" {
		return errors.New("-url is required (e.g. muos-observer init -url http://192.168.1.50)")
	}
	return runInit(context.Background(), os.Stdout, initOptions{
		URL:        strings.TrimRight(strings.TrimSpace(*rawURL), "/"),
		DeviceID:   strings.TrimSpace(*deviceID),
		DeviceName: strings.TrimSpace(*deviceName),
		OutPath:    strings.TrimSpace(*outPath),
		SQLitePath: strings.TrimSpace(*sqlitePath),
		Timeout:    *timeout,
		Force:      *force,
	})
}

type initOptions struct {
	URL        string
	DeviceID   string
	DeviceName string
	OutPath    string
	SQLitePath string
	Timeout    time.Duration
	Force      bool
}

func runInit(ctx context.Context, out io.Writer, opts initOptions) error {
	u, err := url.Parse(opts.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("invalid -url %q (expected http://... or https://...)", opts.URL)
	}
	if opts.OutPath == "" {
		opts.OutPath = "config.yaml"
	}
	if !opts.Force {
		if _, err := os.Stat(opts.OutPath); err == nil {
			return fmt.Errorf("output file %q already exists (pass -force to overwrite)", opts.OutPath)
		}
	}

	ep := config.EndpointConfig{Site: "home", URL: opts.URL}
	client := webdashboard.NewClient(opts.Timeout, 4<<20)

	status, ferr := client.FetchStatus(ctx, ep)
	if ferr != nil {
		return fmt.Errorf("probe status.json at %s: %w", opts.URL, ferr)
	}
	detail, derr := client.FetchDetail(ctx, ep)
	if derr != nil {
		return fmt.Errorf("probe detail.json at %s: %w", opts.URL, derr)
	}

	id := opts.DeviceID
	if id == "" {
		id = slugifyID(detail.System.Device)
	}
	name := opts.DeviceName
	if name == "" {
		name = strings.TrimSpace(status.Device.Name)
		if name == "" {
			name = detail.System.Device
		}
	}
	modelStr := strings.TrimSpace(detail.System.Device)
	if modelStr == "" {
		modelStr = id
	}
	sqlitePath := opts.SQLitePath
	if sqlitePath == "" {
		sqlitePath = "./state.db"
	}

	var b strings.Builder
	b.WriteString("# Generated by muos-observer init\n")
	b.WriteString("# Store state.db on local storage (do not place SQLite on NFS/SMB).\n\n")
	b.WriteString("log:\n  level: info\n  format: text\n\n")
	fmt.Fprintf(&b, "store:\n  sqlite_path: %q\n\n", sqlitePath)
	b.WriteString("devices:\n")
	fmt.Fprintf(&b, "  - id: %q\n", id)
	fmt.Fprintf(&b, "    name: %q\n", name)
	fmt.Fprintf(&b, "    model: %q\n", modelStr)
	b.WriteString("    identity:\n")
	if s := strings.TrimSpace(detail.System.Serial); s != "" {
		fmt.Fprintf(&b, "      serial: %q\n", s)
	}
	if m := strings.TrimSpace(detail.Network.MAC); m != "" {
		fmt.Fprintf(&b, "      mac: %q\n", m)
	}
	if h := strings.TrimSpace(detail.Network.Hostname); h != "" {
		fmt.Fprintf(&b, "      hostname: %q\n", h)
	}
	if d := strings.TrimSpace(detail.System.Device); d != "" {
		fmt.Fprintf(&b, "      device: %q\n", d)
	}
	b.WriteString("    web_dashboard:\n")
	b.WriteString("      enabled: true\n")
	b.WriteString("      endpoints:\n")
	b.WriteString("        - site: home\n")
	fmt.Fprintf(&b, "          url: %q\n\n", opts.URL)
	b.WriteString("sinks:\n")
	b.WriteString("  http:\n")
	b.WriteString("    enabled: true\n")
	b.WriteString("    # Defaults to 127.0.0.1:9477 natively, or 0.0.0.0:9477 inside Docker (MUOS_OBSERVER_LISTEN).\n")
	b.WriteString("    api:\n")
	b.WriteString("      enabled: true\n")
	b.WriteString("    metrics:\n")
	b.WriteString("      enabled: false\n")

	rendered := []byte(b.String())
	if _, err := config.Parse(rendered); err != nil {
		return fmt.Errorf("generated config failed validation: %w", err)
	}
	if dir := filepath.Dir(opts.OutPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return fmt.Errorf("create directory %q: %w", dir, err)
		}
	}
	if err := os.WriteFile(opts.OutPath, rendered, 0o600); err != nil {
		return fmt.Errorf("write %q: %w", opts.OutPath, err)
	}

	temp := detail.ParseTemperature()
	_, _ = fmt.Fprintf(out, "Detected %s (%s %s) -> wrote %s\n", name, status.Device.Version, status.Device.Build, opts.OutPath)
	if temp.Warning != "" {
		_, _ = fmt.Fprintf(out, "WARNING: temperature check: %s\n", temp.Warning)
	} else if temp.TempValid && temp.TempC != nil {
		_, _ = fmt.Fprintf(out, "Temperature contract OK: %.1f C (raw=%d, unit=%s)\n", *temp.TempC, *temp.RawTemp, temp.TempUnit)
	}
	_, _ = fmt.Fprintf(out, "Next steps:\n  muos-observer doctor -config %s\n  muos-observer run -config %s\n", opts.OutPath, opts.OutPath)
	return nil
}

func slugifyID(raw string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(raw)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "handheld"
	}
	return b.String()
}

type doctorCheck struct {
	Name   string
	Status string // "OK" | "WARNING" | "FAIL"
	Detail string
	Action string
}

func cmdDoctor(args []string) error {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	cfgPath := fs.String("config", "", "path to YAML config file")
	timeout := fs.Duration("timeout", 3*time.Second, "per-request probe timeout")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*cfgPath) == "" {
		return errors.New("-config is required")
	}
	return runDoctor(context.Background(), os.Stdout, *cfgPath, *timeout)
}

func runDoctor(ctx context.Context, out io.Writer, cfgPath string, timeout time.Duration) error {
	var checks []doctorCheck
	add := func(name, status, detail, action string) {
		checks = append(checks, doctorCheck{Name: name, Status: status, Detail: detail, Action: action})
	}
	printChecks := func() error {
		fails := 0
		for _, c := range checks {
			_, _ = fmt.Fprintf(out, "%-24s %-8s %s\n", c.Name, c.Status, c.Detail)
			if c.Action != "" {
				_, _ = fmt.Fprintf(out, "  -> %s\n", c.Action)
			}
			if c.Status == "FAIL" {
				fails++
			}
		}
		if fails > 0 {
			return fmt.Errorf("doctor found %d failing check(s)", fails)
		}
		return nil
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		add("Config", "FAIL", err.Error(), "Fix the YAML syntax or validation error and re-run doctor.")
		return printChecks()
	}
	add("Config", "OK", fmt.Sprintf("%d device(s), store=%s", len(cfg.Devices), cfg.Store.SQLitePath), "")

	// SQLite check
	var st *store.Store
	if cfg.Store.SQLitePath == ":memory:" {
		add("SQLite writable", "WARNING", "using in-memory database (:memory:)", "Set store.sqlite_path to a local file path to persist history across restarts.")
	} else {
		dbDir := filepath.Dir(cfg.Store.SQLitePath)
		if err := verifyDirWritable(dbDir); err != nil {
			add("SQLite writable", "FAIL", fmt.Sprintf("%s: %v", dbDir, err), "Create the directory or run Docker with --user \"$(id -u):$(id -g)\" and a writable local bind mount.")
		} else if opened, oerr := store.Open(cfg.Store.SQLitePath); oerr != nil {
			add("SQLite writable", "FAIL", oerr.Error(), "Ensure SQLite is on local storage (not NFS/SMB) and permissions allow read/write.")
		} else {
			st = opened
			defer func() { _ = st.Close() }()
			add("SQLite writable", "OK", cfg.Store.SQLitePath, "")
		}
	}

	// Artwork cache check
	if cfg.Artwork.IsEnabled() {
		if cfg.Artwork.CacheDir != "" {
			if err := verifyDirWritable(cfg.Artwork.CacheDir); err != nil {
				add("Artwork cache", "FAIL", fmt.Sprintf("%s: %v", cfg.Artwork.CacheDir, err), "Make artwork.cache_dir writable or set artwork.enabled: false.")
			} else {
				add("Artwork cache", "OK", cfg.Artwork.CacheDir, "")
			}
		}
		if cfg.Artwork.LocalDir != "" {
			if info, err := os.Stat(cfg.Artwork.LocalDir); err != nil || !info.IsDir() {
				add("Artwork local_dir", "WARNING", fmt.Sprintf("%s not accessible", cfg.Artwork.LocalDir), "Verify artwork.local_dir points to a readable muOS catalogue directory.")
			} else {
				add("Artwork local_dir", "OK", cfg.Artwork.LocalDir, "")
			}
		}
	}

	// HTTP listener check
	if cfg.Sinks.HTTP.Enabled {
		checkHTTPListener("HTTP listener", cfg.Sinks.HTTP.Listen, timeout, add)
		if cfg.Sinks.HTTP.Ingest.Enabled && cfg.Sinks.HTTP.Ingest.Listen != "" && cfg.Sinks.HTTP.Ingest.Listen != cfg.Sinks.HTTP.Listen {
			checkHTTPListener("Ingest listener", cfg.Sinks.HTTP.Ingest.Listen, timeout, add)
		}
	}

	// Per-device checks
	for _, dev := range cfg.Devices {
		prefix := ""
		if len(cfg.Devices) > 1 {
			prefix = dev.ID + ": "
		}

		if st != nil {
			if ds, derr := st.GetDeviceState(ctx, dev.ID); derr == nil && ds != nil && ds.LastSeenAt > 0 {
				age := time.Since(time.Unix(ds.LastSeenAt, 0)).Round(time.Second)
				add(prefix+"Last valid sample", "OK", fmt.Sprintf("%s ago (site=%s)", age, ds.LastSite), "")
			} else {
				add(prefix+"Last valid sample", "WARNING", "none recorded yet", "Start muos-observer run and wake the handheld on Wi-Fi.")
			}
		}

		if dev.Push.Enabled {
			tok, terr := dev.Push.ResolveToken()
			if terr != nil || len(tok) < 32 {
				add(prefix+"Push token", "FAIL", "token unreadable or shorter than 32 chars", "Verify push.token_file is mounted read-only inside the config directory.")
			} else {
				add(prefix+"Push token", "OK", "present (len>=32)", "")
			}
		}

		if dev.WebDashboard.Enabled {
			client := webdashboard.NewClient(timeout, dev.WebDashboard.MaxBodyBytes)
			probe := client.Probe(ctx, dev.WebDashboard.Endpoints, "", dev.Identity, true)
			if !probe.Found {
				if len(probe.Mismatches) > 0 {
					mm := probe.Mismatches[0]
					add(prefix+"Dashboard reachable", "OK", fmt.Sprintf("responded on site=%s", mm.Site), "")
					add(prefix+"Device identity", "FAIL", fmt.Sprintf("MISMATCH (serial=%q mac=%q host=%q)", mm.ObservedSerial, mm.ObservedMAC, mm.ObservedHost), "Run muos-observer probe -url <handheld-ip> and update identity fields in config.yaml.")
				} else {
					add(prefix+"Dashboard reachable", "WARNING", fmt.Sprintf("unreachable (%s)", probe.ErrorClass), "Wake the handheld on Wi-Fi and verify Web Dashboard is enabled in muOS Configuration.")
				}
				continue
			}

			add(prefix+"Dashboard reachable", "OK", fmt.Sprintf("%s (%s)", probe.Endpoint.URL, probe.Site), "")
			if dev.Identity.HasConstraint() {
				add(prefix+"Device identity", "OK", "MATCH", "")
			} else {
				add(prefix+"Device identity", "WARNING", "no serial/mac identity constraint configured", "Add identity.serial and identity.mac from muos-observer probe to prevent foreign IP mixing.")
			}

			// Tracker schema check
			if entries, terr := client.FetchTracker(ctx, probe.Endpoint); terr != nil {
				add(prefix+"Tracker schema", "WARNING", fmt.Sprintf("fetch failed (%s)", terr.Class), "Play a game once or verify /state/tracker.json is served by muOS Web Dashboard.")
			} else {
				sessCount := 0
				for _, e := range entries {
					sessCount += len(e.Sessions)
				}
				add(prefix+"Tracker schema", "OK", fmt.Sprintf("%d title(s), %d session(s)", len(entries), sessCount), "")
			}

			// Clock skew check
			nowUnix := time.Now().UTC().Unix()
			skew := probe.Status.Epoch - nowUnix
			maxSkew := int64(dev.WebDashboard.MaxClockSkew.Duration.Seconds())
			if absInt64(skew) > maxSkew {
				add(prefix+"Clock skew", "WARNING", fmt.Sprintf("%+ds (exceeds max_clock_skew=%ds)", skew, maxSkew), "Handheld clock is out of sync (common on boards without RTC before NTP); monotonic uptime fallback will protect telemetry.")
			} else {
				add(prefix+"Clock skew", "OK", fmt.Sprintf("%+ds", skew), "")
			}

			// Temperature contract check
			detail := probe.Detail
			if detail == nil {
				detail, _ = client.FetchDetail(ctx, probe.Endpoint)
			}
			if detail != nil {
				tr := detail.ParseTemperature()
				if tr.TempValid && tr.TempC != nil {
					add(prefix+"Temperature unit", "OK", fmt.Sprintf("%.1f C (raw=%d, %s)", *tr.TempC, *tr.RawTemp, tr.TempUnit), "")
				} else if tr.RawTemp != nil {
					add(prefix+"Temperature unit", "WARNING", fmt.Sprintf("UNKNOWN (raw=%d): %s", *tr.RawTemp, tr.Warning), "Capture sanitized fixtures with muos-observer probe -dump-sanitized and open a device compatibility issue.")
				} else {
					add(prefix+"Temperature unit", "WARNING", "runtime.temperature missing from detail.json", "")
				}
			}
		}
	}

	// MQTT broker reachability check
	if cfg.Sinks.MQTT.Enabled {
		u, err := url.Parse(cfg.Sinks.MQTT.Broker)
		if err == nil && u.Host != "" {
			hostPort := u.Host
			if _, _, serr := net.SplitHostPort(hostPort); serr != nil {
				if strings.EqualFold(u.Scheme, "tls") || strings.EqualFold(u.Scheme, "ssl") || strings.EqualFold(u.Scheme, "mqtts") {
					hostPort = net.JoinHostPort(hostPort, "8883")
				} else {
					hostPort = net.JoinHostPort(hostPort, "1883")
				}
			}
			conn, derr := net.DialTimeout("tcp", hostPort, timeout)
			if derr != nil {
				add("MQTT broker", "WARNING", fmt.Sprintf("%s unreachable: %v", hostPort, derr), "Verify your MQTT broker is running and reachable from muos-observer.")
			} else {
				_ = conn.Close()
				add("MQTT broker", "OK", hostPort, "")
			}
		}
	}

	return printChecks()
}

func checkHTTPListener(label, addr string, timeout time.Duration, add func(name, status, detail, action string)) {
	healthURL := listenAddrToHealthURL(addr)
	if err := runHealthcheck(context.Background(), healthURL, timeout); err == nil {
		add(label, "OK", fmt.Sprintf("%s (running, /healthz 200)", addr), "")
		return
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		add(label, "FAIL", fmt.Sprintf("cannot bind %s: %v", addr, err), "Check if another process uses this port or change sinks.http.listen.")
		return
	}
	_ = ln.Close()
	add(label, "OK", fmt.Sprintf("%s (available to bind)", addr), "")
}

func verifyDirWritable(dir string) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".muos-observer-writecheck-*")
	if err != nil {
		return err
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return nil
}

func absInt64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// Keep unused import check satisfied in case muos types are referenced only indirectly.
var _ = muos.TempUnitMillidegreesC
