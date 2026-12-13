package httpserver

import (
	"bytes"
	"compress/gzip"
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
	"github.com/websanya/muos-observer/internal/engine"
	"github.com/websanya/muos-observer/internal/store"
)

func loadFixture(t *testing.T, name string) json.RawMessage {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "andromeda", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return json.RawMessage(b)
}

func gzipBytes(t *testing.T, raw []byte) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(raw); err != nil {
		t.Fatalf("gzip write: %v", err)
	}
	if err := gz.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}
	return &buf
}

func TestIngestSecurityAndEndToEndPush(t *testing.T) {
	const token = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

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
      token: "` + token + `"
      default_site: roaming
      freshness_limit: 180s
      max_clock_skew: 60s
      max_compressed_bytes: 1048576
      max_uncompressed_bytes: 65536
      site_by_gateway:
        "192.0.2.1": home
sinks:
  http:
    enabled: true
    listen: 127.0.0.1:0
    api:
      enabled: true
    ingest:
      enabled: true
`))
	if err != nil {
		t.Fatalf("parse cfg: %v", err)
	}

	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer st.Close()

	eng, err := engine.New("0.3.0", cfg, st, nil, nil)
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}
	srv, err := New(cfg.Sinks.HTTP, cfg.Devices, eng, eng, st)
	if err != nil {
		t.Fatalf("new http server: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// Build a fresh status payload with current server epoch so it's not stale.
	var statusObj map[string]any
	if err := json.Unmarshal(loadFixture(t, "status_playing.json"), &statusObj); err != nil {
		t.Fatalf("unmarshal status fixture: %v", err)
	}
	statusObj["epoch"] = time.Now().UTC().Unix()
	freshStatus, _ := json.Marshal(statusObj)
	detailOK := loadFixture(t, "detail.json")
	trackerOK := loadFixture(t, "tracker.json")

	// 1. Missing/wrong token -> 401 + security headers
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/v1/ingest/rg40xxh", strings.NewReader(`{}`))
	req.Header.Set("Authorization", "Bearer wrong-token")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong token, got %d", resp.StatusCode)
	}
	if resp.Header.Get("X-Content-Type-Options") != "nosniff" || resp.Header.Get("X-Frame-Options") != "DENY" {
		t.Fatalf("missing security headers: %+v", resp.Header)
	}

	// 2. Gzip bomb exceeding max_uncompressed_bytes (64 KiB) -> 413
	bomb := bytes.Repeat([]byte("A"), 128*1024)
	req, _ = http.NewRequest(http.MethodPost, ts.URL+"/api/v1/ingest/rg40xxh", gzipBytes(t, bomb))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Encoding", "gzip")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("gzip bomb request failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413 for gzip bomb, got %d", resp.StatusCode)
	}

	// 3. Status-only before identity is confirmed -> 422
	bodyNoDetail, _ := json.Marshal(map[string]any{"status": json.RawMessage(freshStatus)})
	req, _ = http.NewRequest(http.MethodPost, ts.URL+"/api/v1/ingest/rg40xxh", bytes.NewReader(bodyNoDetail))
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("no-detail request failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 before identity confirmation, got %d", resp.StatusCode)
	}

	// 4. Spoofed serial in detail -> 403
	detailSpoof := []byte(strings.ReplaceAll(string(detailOK), "0000000000000000001", "9999999999999999999"))
	bodySpoof, _ := json.Marshal(map[string]any{
		"status": json.RawMessage(freshStatus),
		"detail": json.RawMessage(detailSpoof),
	})
	req, _ = http.NewRequest(http.MethodPost, ts.URL+"/api/v1/ingest/rg40xxh", bytes.NewReader(bodySpoof))
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("spoof request failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for identity mismatch, got %d", resp.StatusCode)
	}

	// 5. Valid gzipped push with status + detail + tracker -> 202, gateway maps site to "home"
	bodyValid, _ := json.Marshal(map[string]any{
		"site":    "roaming",
		"status":  json.RawMessage(freshStatus),
		"detail":  detailOK,
		"tracker": trackerOK,
	})
	req, _ = http.NewRequest(http.MethodPost, ts.URL+"/api/v1/ingest/rg40xxh", gzipBytes(t, bodyValid))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Encoding", "gzip")
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("valid push request failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("expected 202 for valid push, got %d", resp.StatusCode)
	}

	snap := eng.LatestSnapshot().Devices["rg40xxh"]
	if snap.Online != 1 || snap.Valid != 1 || snap.Site != "home" {
		t.Fatalf("expected online=1 valid=1 site='home' (from site_by_gateway), got %+v", snap)
	}
	wrapped, err := st.Wrapped(context.Background(), "rg40xxh")
	if err != nil {
		t.Fatalf("wrapped: %v", err)
	}
	if wrapped.TotalTitles != 3 || wrapped.SessionCount != 2 {
		t.Fatalf("expected 3 titles & 2 sessions from pushed tracker, got %+v", wrapped)
	}

	// 6. Subsequent status-only push now succeeds (identity already confirmed) and preserves gateway site when IP is unchanged.
	req, _ = http.NewRequest(http.MethodPost, ts.URL+"/api/v1/ingest/rg40xxh", gzipBytes(t, bodyNoDetail))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Encoding", "gzip")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("second push failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("expected 202 for status-only push after identity confirmation, got %d", resp.StatusCode)
	}
	snap = eng.LatestSnapshot().Devices["rg40xxh"]
	if snap.Site != "home" {
		t.Fatalf("expected sticky site='home' on status-only push with unchanged IP, got %q", snap.Site)
	}

	// 7. Status-only push from a different IP drops stale gateway site and falls back to default_site ("roaming").
	roamStatus := strings.Replace(string(freshStatus), `"192.0.2.50"`, `"198.51.100.42"`, 1)
	bodyRoam, _ := json.Marshal(map[string]any{"status": json.RawMessage(roamStatus)})
	req, _ = http.NewRequest(http.MethodPost, ts.URL+"/api/v1/ingest/rg40xxh", gzipBytes(t, bodyRoam))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Encoding", "gzip")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("roam push failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		t.Fatalf("expected 202 for roam push, got %d", resp.StatusCode)
	}
	snap = eng.LatestSnapshot().Devices["rg40xxh"]
	if snap.Site != "roaming" {
		t.Fatalf("expected site='roaming' after IP change on status-only push, got %q", snap.Site)
	}

	// 8. /api/v1/battery-lab and /api/v1/summary return 200 JSON.
	for _, path := range []string{"/api/v1/battery-lab", "/api/v1/summary"} {
		resp, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 on %s, got %d", path, resp.StatusCode)
		}
	}
}

func TestSeparateIngestListenerIsolatesUIAndAPI(t *testing.T) {
	const token = "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210"
	cfg, err := config.Parse([]byte(`
store:
  sqlite_path: ":memory:"
devices:
  - id: rg40xxh
    name: "Anbernic RG40XX H"
    model: rg40xx-h
    push:
      enabled: true
      token: "` + token + `"
sinks:
  http:
    enabled: true
    listen: 127.0.0.1:9477
    api:
      enabled: true
    ingest:
      enabled: true
      listen: 127.0.0.1:9478
`))
	if err != nil {
		t.Fatalf("parse cfg: %v", err)
	}
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer st.Close()
	eng, err := engine.New("test", cfg, st, nil, nil)
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}
	srv, err := New(cfg.Sinks.HTTP, cfg.Devices, eng, eng, st)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if srv.IngestHandler() == nil {
		t.Fatal("expected non-nil IngestHandler when sinks.http.ingest.listen is separate")
	}

	// Main handler must NOT expose /api/v1/ingest/{id}
	recMain := httptest.NewRecorder()
	reqMain := httptest.NewRequest(http.MethodPost, "/api/v1/ingest/rg40xxh", strings.NewReader(`{}`))
	reqMain.Header.Set("Authorization", "Bearer "+token)
	srv.Handler().ServeHTTP(recMain, reqMain)
	if recMain.Code != http.StatusNotFound && recMain.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected main listener to not serve ingest route, got %d", recMain.Code)
	}

	// Dedicated ingest handler must NOT expose / or /api/v1/status or /api/v1/games
	for _, p := range []string{"/", "/api/v1/status", "/api/v1/games", "/api/v1/summary", "/wrapped"} {
		rec := httptest.NewRecorder()
		srv.IngestHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected ingest listener to hide %s with 404, got %d", p, rec.Code)
		}
	}

	// Dedicated ingest handler MUST expose /healthz and /api/v1/ingest/{id}
	recHealth := httptest.NewRecorder()
	srv.IngestHandler().ServeHTTP(recHealth, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if recHealth.Code != http.StatusOK {
		t.Fatalf("expected 200 on ingest /healthz, got %d", recHealth.Code)
	}
	recIngest := httptest.NewRecorder()
	reqIngest := httptest.NewRequest(http.MethodPost, "/api/v1/ingest/rg40xxh", strings.NewReader(`{}`))
	reqIngest.Header.Set("Authorization", "Bearer wrong")
	srv.IngestHandler().ServeHTTP(recIngest, reqIngest)
	if recIngest.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on ingest route with wrong token, got %d", recIngest.Code)
	}
}
