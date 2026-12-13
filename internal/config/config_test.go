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
	if len(cfg.Devices[0].WebDashboard.Endpoints) != 1 || cfg.Devices[0].WebDashboard.Endpoints[0].Site != "home" {
		t.Fatalf("example config should only enable the single home endpoint by default, got %+v", cfg.Devices[0].WebDashboard.Endpoints)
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

func TestParseQuickstartConfigAndListenEnvOverride(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "configs", "quickstart.yaml"))
	if err != nil {
		t.Fatalf("read quickstart config: %v", err)
	}
	cfg, err := Parse(raw)
	if err != nil {
		t.Fatalf("parse quickstart config: %v", err)
	}
	if cfg.Sinks.HTTP.Listen != "127.0.0.1:9477" {
		t.Fatalf("expected default listen 127.0.0.1:9477, got %q", cfg.Sinks.HTTP.Listen)
	}

	t.Setenv("MUOS_OBSERVER_LISTEN", "0.0.0.0:9477")
	cfgDocker, err := Parse(raw)
	if err != nil {
		t.Fatalf("parse quickstart with MUOS_OBSERVER_LISTEN: %v", err)
	}
	if cfgDocker.Sinks.HTTP.Listen != "0.0.0.0:9477" {
		t.Fatalf("expected MUOS_OBSERVER_LISTEN override 0.0.0.0:9477, got %q", cfgDocker.Sinks.HTTP.Listen)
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
  zabbix_trapper:
    enabled: true
`))
	if err == nil {
		t.Fatal("expected error when enabling unimplemented zabbix_trapper sink, got nil")
	}

	_, err = Parse([]byte(`
devices:
  - id: rg40xxh
    syncthing_dir:
      enabled: true
    web_dashboard:
      enabled: true
      endpoints:
        - site: home
          url: http://192.0.2.50
`))
	if err == nil {
		t.Fatal("expected error when enabling unimplemented syncthing_dir source, got nil")
	}
}

func TestParseMQTTAndSeparateIngestListenValidation(t *testing.T) {
	cfg, err := Parse([]byte(`
devices:
  - id: rg40xxh
    web_dashboard:
      enabled: true
      endpoints:
        - site: home
          url: http://192.0.2.50
sinks:
  http:
    enabled: true
    listen: 127.0.0.1:9477
    ingest:
      enabled: true
      listen: 127.0.0.1:9478
  mqtt:
    enabled: true
    broker: tcp://127.0.0.1:1883
`))
	if err != nil {
		t.Fatalf("expected valid mqtt + ingest.listen config, got: %v", err)
	}
	if cfg.Sinks.MQTT.PublishGameTitle {
		t.Fatal("expected publish_game_title default false")
	}
	if cfg.Sinks.MQTT.TopicPrefix != "muos_observer" || cfg.Sinks.MQTT.DiscoveryPrefix != "homeassistant" {
		t.Fatalf("unexpected mqtt defaults: %+v", cfg.Sinks.MQTT)
	}

	// Reject invalid MQTT broker scheme
	_, err = Parse([]byte(`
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
    broker: http://127.0.0.1:1883
`))
	if err == nil {
		t.Fatal("expected validation error for unsupported mqtt scheme")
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
