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

func TestParseArtworkAndRetroAchievementsValidation(t *testing.T) {
	cfg, err := Parse([]byte(`
store:
  sqlite_path: /var/lib/muos-observer/state.db
artwork:
  local_dir: /srv/muos/catalogue
integrations:
  retroachievements:
    enabled: true
    username: demo_user
    api_key: secret-demo-key
devices:
  - id: rg40xxh
    web_dashboard:
      enabled: true
      endpoints:
        - site: home
          url: http://192.0.2.50
`))
	if err != nil {
		t.Fatalf("expected valid artwork + RA config, got: %v", err)
	}
	if cfg.Artwork.CacheDir != "/var/lib/muos-observer/artwork-cache" {
		t.Fatalf("unexpected default artwork.cache_dir: %q", cfg.Artwork.CacheDir)
	}
	if !cfg.Artwork.IsEnabled() || !cfg.Integrations.RetroAchievements.ShouldDownloadArtwork() {
		t.Fatal("expected artwork and RA download_artwork defaults to be true")
	}
	if cfg.Integrations.RetroAchievements.SyncInterval.Duration != 30*time.Minute {
		t.Fatalf("expected default sync_interval=30m, got %v", cfg.Integrations.RetroAchievements.SyncInterval.Duration)
	}

	// Missing API key when enabled must fail.
	_, err = Parse([]byte(`
integrations:
  retroachievements:
    enabled: true
    username: demo_user
devices:
  - id: rg40xxh
    web_dashboard:
      enabled: true
      endpoints:
        - site: home
          url: http://192.0.2.50
`))
	if err == nil {
		t.Fatal("expected validation error when retroachievements enabled without api key")
	}

	// Invalid media_base_url with query must fail.
	_, err = Parse([]byte(`
integrations:
  retroachievements:
    enabled: true
    username: demo_user
    api_key: secret
    media_base_url: https://media.retroachievements.org?bad=1
devices:
  - id: rg40xxh
    web_dashboard:
      enabled: true
      endpoints:
        - site: home
          url: http://192.0.2.50
`))
	if err == nil {
		t.Fatal("expected validation error for media_base_url with query")
	}
}
