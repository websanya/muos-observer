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
	"sync"
	"testing"
	"time"

	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/engine"
	"github.com/websanya/muos-observer/internal/model"
	"github.com/websanya/muos-observer/internal/muos"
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
	freshStatus, err := json.Marshal(statusObj)
	if err != nil {
		t.Fatalf("marshal status fixture: %v", err)
	}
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

func TestIngestClientVersionCompatibility(t *testing.T) {
	const token = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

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
      default_site: roaming
      freshness_limit: 180s
      max_clock_skew: 60s
      max_compressed_bytes: 1048576
      max_uncompressed_bytes: 65536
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
	eng, err := engine.New("1.3.1", cfg, st, nil, nil)
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}
	srv, err := New(cfg.Sinks.HTTP, cfg.Devices, eng, eng, st)
	if err != nil {
		t.Fatalf("new http server: %v", err)
	}

	var statusObj map[string]any
	if err := json.Unmarshal(loadFixture(t, "status_playing.json"), &statusObj); err != nil {
		t.Fatalf("unmarshal status fixture: %v", err)
	}
	statusObj["epoch"] = time.Now().UTC().Unix()
	freshStatus, err := json.Marshal(statusObj)
	if err != nil {
		t.Fatalf("marshal status fixture: %v", err)
	}

	postPush := func(extraField string) int {
		body := `{"site":"home",` + extraField + `"status":` + string(freshStatus) + `}`
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/ingest/rg40xxh", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		srv.Handler().ServeHTTP(rec, req)
		return rec.Code
	}

	// 1. Valid semver client_version -> accepted and exposed in DeviceSnapshot and GET /api/v1/status.
	if code := postPush(`"client_version":"1.3.1",`); code != http.StatusAccepted {
		t.Fatalf("valid client_version push expected 202, got %d", code)
	}
	if got := eng.LatestSnapshot().Devices["rg40xxh"].ClientVersion; got != "1.3.1" {
		t.Fatalf("expected client_version=1.3.1, got %q", got)
	}
	statusReq := httptest.NewRequest(http.MethodGet, "/api/v1/status", nil)
	statusRec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(statusRec, statusReq)
	if statusRec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/status expected 200, got %d", statusRec.Code)
	}
	if !strings.Contains(statusRec.Body.String(), `"client_version":"1.3.1"`) {
		t.Fatalf("expected client_version in /api/v1/status JSON, got: %s", statusRec.Body.String())
	}

	// 2. Leading "v" + prerelease -> normalized without "v".
	if code := postPush(`"client_version":"v1.3.2-rc.1",`); code != http.StatusAccepted {
		t.Fatalf("prefixed semver push expected 202, got %d", code)
	}
	if got := eng.LatestSnapshot().Devices["rg40xxh"].ClientVersion; got != "1.3.2-rc.1" {
		t.Fatalf("expected normalized client_version=1.3.2-rc.1, got %q", got)
	}

	// 3. Invalid string client_version -> telemetry still accepted, stale version cleared.
	if code := postPush(`"client_version":"bad<script>;1",`); code != http.StatusAccepted {
		t.Fatalf("invalid client_version push expected 202, got %d", code)
	}
	if got := eng.LatestSnapshot().Devices["rg40xxh"].ClientVersion; got != "" {
		t.Fatalf("expected invalid client_version to clear stale version, got %q", got)
	}

	// 4. Non-string JSON types (number, bool, object, array) and >32-char string -> never drop telemetry (202).
	for _, field := range []string{
		`"client_version":131,`,
		`"client_version":true,`,
		`"client_version":{},`,
		`"client_version":["1.3.1"],`,
		`"client_version":"1.3.1-012345678901234567890123456789",`,
	} {
		if code := postPush(field); code != http.StatusAccepted {
			t.Fatalf("soft-validation case %s expected 202, got %d", field, code)
		}
		if got := eng.LatestSnapshot().Devices["rg40xxh"].ClientVersion; got != "" {
			t.Fatalf("soft-validation case %s expected empty client_version, got %q", field, got)
		}
	}

	// 5. Rollback to legacy client without client_version -> accepted and clears previous version.
	if code := postPush(`"client_version":"1.3.1",`); code != http.StatusAccepted {
		t.Fatalf("re-seed valid client_version expected 202, got %d", code)
	}
	if code := postPush(""); code != http.StatusAccepted {
		t.Fatalf("legacy push expected 202, got %d", code)
	}
	if got := eng.LatestSnapshot().Devices["rg40xxh"].ClientVersion; got != "" {
		t.Fatalf("expected rollback to legacy client to clear client_version, got %q", got)
	}
}

// wakeTraceStubIngester captures parsed wake.trace records passed through the
// optional WakeTracePushIngester extension.
type wakeTraceStubIngester struct {
	mu          sync.Mutex
	wakeRecords []model.WakeTraceRecord
}

func (s *wakeTraceStubIngester) IngestPushWithMeta(_ context.Context, _ string, _ string, _ string,
	_ *muos.StatusPayload, _ *muos.DetailPayload, _ []muos.TrackerEntry) error {
	return nil
}

func (s *wakeTraceStubIngester) IngestPushWithWakeTrace(_ context.Context, _ string, _ string, _ string,
	_ *muos.StatusPayload, _ *muos.DetailPayload, _ []muos.TrackerEntry, wakeRecords []model.WakeTraceRecord) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.wakeRecords = wakeRecords
	return nil
}

func TestIngestPushWakeTrace(t *testing.T) {
	const token = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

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
      default_site: home
sinks:
  http:
    enabled: true
    listen: 127.0.0.1:0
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

	stub := &wakeTraceStubIngester{}
	srv, err := New(cfg.Sinks.HTTP, cfg.Devices, nil, stub, st)
	if err != nil {
		t.Fatalf("new http server: %v", err)
	}

	var statusObj map[string]any
	if err := json.Unmarshal(loadFixture(t, "status_playing.json"), &statusObj); err != nil {
		t.Fatalf("unmarshal status fixture: %v", err)
	}
	statusObj["epoch"] = time.Now().UTC().Unix()
	freshStatus, err := json.Marshal(statusObj)
	if err != nil {
		t.Fatalf("marshal status fixture: %v", err)
	}

	post := func(wakeTrace json.RawMessage) *httptest.ResponseRecorder {
		body, err := json.Marshal(map[string]any{
			"site":       "home",
			"status":     json.RawMessage(freshStatus),
			"wake_trace": wakeTrace,
		})
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/ingest/rg40xxh", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		srv.Handler().ServeHTTP(rec, req)
		return rec
	}

	// Real paired RG 40XX H wake.trace lines.
	metricsLine := "2026-12-26 10:58:15 Suspend metrics: elapsed=29s capacity=58->58(delta=0) charge=1856000->1856000(delta=0) average_current=0uA voltage=3810000->3808000 residency=2.115457945 24.439159728"
	resumeLine := "2026-12-26 10:58:15 Woke from sleep: no counted source (irq unknown unnamed) fired: rtc"

	// Case A: JSON array of lines -> one parsed kernel_s3 record with wake IRQ and fired IRQ.
	recA := post(json.RawMessage(mustJSONWakeTrace(t, []string{metricsLine, resumeLine})))
	if recA.Code != http.StatusAccepted {
		t.Fatalf("case A expected 202, got %d", recA.Code)
	}
	if len(stub.wakeRecords) != 1 {
		t.Fatalf("case A expected 1 wake record, got %d", len(stub.wakeRecords))
	}
	if gotA := stub.wakeRecords[0]; gotA.SleepMode != "kernel_s3" || gotA.WakeIRQ == "" || len(gotA.FiredIRQs) != 1 || gotA.FiredIRQs[0] != "rtc" {
		t.Fatalf("case A expected sleep_mode=kernel_s3 with wake_irq and fired_irqs=[rtc], got %+v", gotA)
	}

	// Case B: single raw string with the same pair -> parsed identically.
	recB := post(json.RawMessage(mustJSONWakeTrace(t, metricsLine+"\n"+resumeLine)))
	if recB.Code != http.StatusAccepted {
		t.Fatalf("case B expected 202, got %d", recB.Code)
	}
	if len(stub.wakeRecords) != 1 || stub.wakeRecords[0].SleepMode != "kernel_s3" {
		t.Fatalf("case B expected 1 kernel_s3 record, got %+v", stub.wakeRecords)
	}

	// Case C: malformed wake_trace payloads are soft-ignored -> still 202, no records.
	for _, bad := range []string{`12345`, `{"bad":true}`} {
		stub.wakeRecords = nil
		recC := post(json.RawMessage(bad))
		if recC.Code != http.StatusAccepted {
			t.Fatalf("case C (%s) expected 202, got %d", bad, recC.Code)
		}
		if len(stub.wakeRecords) != 0 {
			t.Fatalf("case C (%s) expected 0 wake records, got %d", bad, len(stub.wakeRecords))
		}
	}
}

func mustJSONWakeTrace(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal wake_trace: %v", err)
	}
	return string(b)
}
