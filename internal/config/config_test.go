package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseExampleConfig(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "configs", "muos-observer.example.yaml"))
	if err != nil {
		t.Fatalf("read example config: %v", err)
	}
	cfg, err := Parse(raw)
	if err != nil {
		t.Fatalf("parse example config: %v", err)
	}
	if len(cfg.Devices) != 1 || cfg.Devices[0].ID != "rg40xxh" {
		t.Fatalf("unexpected devices: %+v", cfg.Devices)
	}
	wd := cfg.Devices[0].WebDashboard
	if wd.MaxClockSkew.Duration != 60*time.Second {
		t.Fatalf("expected max_clock_skew=60s, got %v", wd.MaxClockSkew.Duration)
	}
	if wd.SessionGrace.Duration != 150*time.Second {
		t.Fatalf("expected session_grace=150s, got %v", wd.SessionGrace.Duration)
	}
	if cfg.Sinks.JSONLEvents.Mode != "0640" {
		t.Fatalf("expected jsonl mode 0640, got %q", cfg.Sinks.JSONLEvents.Mode)
	}
}

func TestParseRejectsUnknownFields(t *testing.T) {
	_, err := Parse([]byte(`
devices:
  - id: rg40xxh
    bogus_field: 123
    web_dashboard:
      enabled: true
      endpoints:
        - site: home
          url: http://192.0.2.50
`))
	if err == nil {
		t.Fatal("expected error for unknown YAML field, got nil")
	}
}

func TestParseRejectsDuplicateSite(t *testing.T) {
	_, err := Parse([]byte(`
devices:
  - id: rg40xxh
    web_dashboard:
      enabled: true
      endpoints:
        - site: home
          url: http://192.0.2.50
        - site: home
          url: http://192.0.2.51
`))
	if err == nil {
		t.Fatal("expected error for duplicate endpoint site, got nil")
	}
}

func TestParseRejectsUnimplementedSinksWhenEnabled(t *testing.T) {
	_, err := Parse([]byte(`
devices:
  - id: rg40xxh
    web_dashboard:
      enabled: true
      endpoints:
        - site: home
          url: http://192.0.2.50
sinks:
  mqtt:
    enabled: true
`))
	if err == nil {
		t.Fatal("expected error when enabling unimplemented mqtt sink, got nil")
	}
}
