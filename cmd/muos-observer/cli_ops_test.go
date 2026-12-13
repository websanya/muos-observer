package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/testdata/andromeda"
)

func TestHealthcheckSubcommand(t *testing.T) {
	okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer okSrv.Close()

	if err := runHealthcheck(context.Background(), okSrv.URL+"/healthz", 2*time.Second); err != nil {
		t.Fatalf("expected healthcheck OK, got: %v", err)
	}
	if err := runHealthcheck(context.Background(), okSrv.URL+"/missing", 2*time.Second); err == nil {
		t.Fatal("expected healthcheck failure on 404")
	}

	if got := listenAddrToHealthURL("0.0.0.0:9477"); got != "http://127.0.0.1:9477/healthz" {
		t.Fatalf("unexpected health URL from 0.0.0.0:9477: %q", got)
	}
}

func TestInitAndDoctorSubcommands(t *testing.T) {
	rawStatus, _ := andromeda.FS.ReadFile("status_idle.json")
	rawDetail, _ := andromeda.FS.ReadFile("detail.json")
	rawTracker, _ := andromeda.FS.ReadFile("tracker.json")

	// Refresh status epoch to current UTC so doctor clock skew check passes.
	var statusMap map[string]any
	_ = json.Unmarshal(rawStatus, &statusMap)
	statusMap["epoch"] = time.Now().UTC().Unix()
	freshStatus, _ := json.Marshal(statusMap)

	handheld := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/state/status.json":
			_, _ = w.Write(freshStatus)
		case "/state/detail.json":
			_, _ = w.Write(rawDetail)
		case "/state/tracker.json":
			_, _ = w.Write(rawTracker)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer handheld.Close()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	dbPath := filepath.Join(dir, "state.db")

	var initOut bytes.Buffer
	if err := runInit(context.Background(), &initOut, initOptions{
		URL:        handheld.URL,
		OutPath:    cfgPath,
		SQLitePath: dbPath,
		Timeout:    2 * time.Second,
	}); err != nil {
		t.Fatalf("runInit failed: %v", err)
	}
	if !strings.Contains(initOut.String(), "Temperature contract OK") {
		t.Errorf("expected temperature check in init output, got:\n%s", initOut.String())
	}

	// Refuses to overwrite without -force
	if err := runInit(context.Background(), &initOut, initOptions{
		URL:     handheld.URL,
		OutPath: cfgPath,
		Timeout: 2 * time.Second,
	}); err == nil {
		t.Fatal("expected init to refuse overwriting existing file without -force")
	}

	// Generated config must parse cleanly
	cfg, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("config.Load generated config: %v", err)
	}
	if len(cfg.Devices) != 1 || cfg.Devices[0].Identity.Serial != "0000000000000000001" {
		t.Fatalf("unexpected generated device config: %+v", cfg.Devices)
	}

	// Adjust listen port to ephemeral port :0 so doctor listener check never collides in parallel tests
	rawCfg, _ := os.ReadFile(cfgPath)
	rawCfg = append(rawCfg, []byte("    listen: \"127.0.0.1:0\"\n")...)
	if err := os.WriteFile(cfgPath, rawCfg, 0o600); err != nil {
		t.Fatalf("update cfgPath: %v", err)
	}

	var docOut bytes.Buffer
	if err := runDoctor(context.Background(), &docOut, cfgPath, 2*time.Second); err != nil {
		t.Fatalf("runDoctor failed: %v\noutput:\n%s", err, docOut.String())
	}
	outStr := docOut.String()
	for _, want := range []string{
		"Config", "OK",
		"SQLite writable",
		"Dashboard reachable",
		"Device identity", "MATCH",
		"Tracker schema",
		"Clock skew",
		"Temperature unit",
	} {
		if !strings.Contains(outStr, want) {
			t.Errorf("doctor output missing %q:\n%s", want, outStr)
		}
	}
}
