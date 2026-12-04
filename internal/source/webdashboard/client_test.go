package webdashboard

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/model"
)

func loadFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "andromeda", name))
	if err != nil {
		t.Fatalf("load fixture %s: %v", name, err)
	}
	return b
}

func TestProbeIdentityMismatchFallbackAndPriority(t *testing.T) {
	statusOK := loadFixture(t, "status_idle.json")
	detailOK := loadFixture(t, "detail.json")
	detailForeign := []byte(strings.ReplaceAll(string(detailOK), "0000000000000000001", "9999999999999999999"))

	// Site 1: another handheld with wrong serial
	foreignSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/state/status.json":
			_, _ = w.Write(statusOK)
		case "/state/detail.json":
			_, _ = w.Write(detailForeign)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer foreignSrv.Close()

	// Site 2: real handheld (higher priority than Site 3)
	realSrv1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(25 * time.Millisecond) // slower than realSrv2 to test deterministic priority
		switch r.URL.Path {
		case "/state/status.json":
			_, _ = w.Write(statusOK)
		case "/state/detail.json":
			_, _ = w.Write(detailOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer realSrv1.Close()

	// Site 3: also responds validly and faster, but lower priority
	realSrv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/state/status.json":
			_, _ = w.Write(statusOK)
		case "/state/detail.json":
			_, _ = w.Write(detailOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer realSrv2.Close()

	endpoints := []config.EndpointConfig{
		{Site: "foreign", URL: foreignSrv.URL},
		{Site: "office", URL: realSrv1.URL},
		{Site: "home", URL: realSrv2.URL},
	}

	c := NewClient(1*time.Second, 1<<20)
	res := c.Probe(context.Background(), endpoints, "foreign", config.IdentityConfig{
		Serial: "0000000000000000001",
	}, true)

	if !res.Found {
		t.Fatalf("expected probe to find device, got err=%v", res.ErrorClass)
	}
	if res.Site != "office" {
		t.Fatalf("expected deterministic priority winner 'office', got %q", res.Site)
	}
	if len(res.Mismatches) != 1 || res.Mismatches[0].Site != "foreign" {
		t.Fatalf("expected 1 mismatch on 'foreign', got %+v", res.Mismatches)
	}
}

func TestFetchBodyTooLarge(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("a", 512)))
	}))
	defer srv.Close()

	c := NewClient(1*time.Second, 100)
	_, ferr := c.FetchStatus(context.Background(), config.EndpointConfig{Site: "test", URL: srv.URL})
	if ferr == nil || ferr.Class != model.ErrorBodyTooLarge {
		t.Fatalf("expected ErrorBodyTooLarge, got %v", ferr)
	}
}
