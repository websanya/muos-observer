package lokihttp

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/model"
)

func TestLokiPushGzipAndStructuredMetadata(t *testing.T) {
	var gotTenant string
	var gotStreams int
	var gotTupleLen int

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotTenant = r.Header.Get("X-Scope-OrgID")
		if r.Header.Get("Content-Encoding") != "gzip" {
			t.Errorf("expected gzip encoding, got %q", r.Header.Get("Content-Encoding"))
		}
		gr, err := gzip.NewReader(r.Body)
		if err != nil {
			t.Fatalf("gzip reader: %v", err)
		}
		defer gr.Close()

		var body struct {
			Streams []struct {
				Stream map[string]string `json:"stream"`
				Values [][]any           `json:"values"`
			} `json:"streams"`
		}
		if err := json.NewDecoder(gr).Decode(&body); err != nil {
			t.Fatalf("decode loki body: %v", err)
		}
		gotStreams = len(body.Streams)
		if gotStreams > 0 && len(body.Streams[0].Values) > 0 {
			gotTupleLen = len(body.Streams[0].Values[0])
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	sink := New(config.LokiHTTPConfig{
		Enabled:            true,
		URL:                srv.URL,
		TenantID:           "default",
		Timeout:            config.Duration{Duration: 2 * time.Second},
		StructuredMetadata: true,
		StaticLabels:       map[string]string{"job": "muos", "source": "observer"},
	})
	err := sink.PublishEvents(context.Background(), []model.Event{{
		TS:       time.Unix(1796376080, 0).UTC(),
		Event:    "session_recorded",
		DeviceID: "rg40xxh",
		Site:     "home",
	}})
	if err != nil {
		t.Fatalf("publish loki events: %v", err)
	}
	if gotTenant != "default" || gotStreams != 1 || gotTupleLen != 3 {
		t.Fatalf("unexpected loki request: tenant=%q streams=%d tupleLen=%d", gotTenant, gotStreams, gotTupleLen)
	}
}
