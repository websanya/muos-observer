package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// Duration unmarshals human-readable durations such as "1500ms", "20s", "72h".
type Duration struct {
	time.Duration
}

func (d *Duration) UnmarshalYAML(value *yaml.Node) error {
	var raw string
	if err := value.Decode(&raw); err != nil {
		return err
	}
	parsed, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil {
		return fmt.Errorf("invalid duration %q: %w", raw, err)
	}
	d.Duration = parsed
	return nil
}

type Config struct {
	Log          LogConfig          `yaml:"log"`
	Store        StoreConfig        `yaml:"store"`
	Artwork      ArtworkConfig      `yaml:"artwork"`
	Integrations IntegrationsConfig `yaml:"integrations"`
	Devices      []DeviceConfig     `yaml:"devices"`
	Analytics    AnalyticsConfig    `yaml:"analytics"`
	Sinks        SinksConfig        `yaml:"sinks"`
}

type ArtworkConfig struct {
	Enabled          *bool  `yaml:"enabled"`
	LocalDir         string `yaml:"local_dir"`
	CacheDir         string `yaml:"cache_dir"`
	MaxDownloadBytes int64  `yaml:"max_download_bytes"`
	MaxDimension     int    `yaml:"max_dimension"`
	ThumbMaxEdge     int    `yaml:"thumb_max_edge"`
}

func (a ArtworkConfig) IsEnabled() bool {
	if a.Enabled == nil {
		return true
	}
	return *a.Enabled
}

type IntegrationsConfig struct {
	RetroAchievements RetroAchievementsConfig `yaml:"retroachievements"`
}

type RetroAchievementsConfig struct {
	Enabled         bool     `yaml:"enabled"`
	Username        string   `yaml:"username"`
	APIKey          string   `yaml:"api_key"`
	APIKeyFile      string   `yaml:"api_key_file"`
	APIKeyEnv       string   `yaml:"api_key_env"`
	SyncInterval    Duration `yaml:"sync_interval"`
	Timeout         Duration `yaml:"timeout"`
	BaseURL         string   `yaml:"base_url"`
	MediaBaseURL    string   `yaml:"media_base_url"`
	DownloadArtwork *bool    `yaml:"download_artwork"`
}

func (r RetroAchievementsConfig) ShouldDownloadArtwork() bool {
	if r.DownloadArtwork == nil {
		return true
	}
	return *r.DownloadArtwork
}

// ResolveAPIKey loads the RetroAchievements Web API key from api_key_file, api_key_env, or inline api_key.
func (r RetroAchievementsConfig) ResolveAPIKey() (string, error) {
	if r.APIKeyFile != "" {
		raw, err := os.ReadFile(r.APIKeyFile)
		if err != nil {
			return "", fmt.Errorf("read integrations.retroachievements.api_key_file %q: %w", r.APIKeyFile, err)
		}
		return strings.TrimSpace(string(raw)), nil
	}
	if r.APIKeyEnv != "" {
		return strings.TrimSpace(os.Getenv(r.APIKeyEnv)), nil
	}
	return strings.TrimSpace(r.APIKey), nil
}

type LogConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
}

type StoreConfig struct {
	SQLitePath string `yaml:"sqlite_path"`
}

type DeviceConfig struct {
	ID           string             `yaml:"id"`
	Name         string             `yaml:"name"`
	Model        string             `yaml:"model"`
	Identity     IdentityConfig     `yaml:"identity"`
	WebDashboard WebDashboardConfig `yaml:"web_dashboard"`
	Push         PushConfig         `yaml:"push"`
	SyncthingDir SyncthingDirConfig `yaml:"syncthing_dir"`
}

type PushConfig struct {
	Enabled              bool              `yaml:"enabled"`
	Token                string            `yaml:"token"`
	TokenFile            string            `yaml:"token_file"`
	TokenEnv             string            `yaml:"token_env"`
	DefaultSite          string            `yaml:"default_site"`
	FreshnessLimit       Duration          `yaml:"freshness_limit"`
	MaxClockSkew         Duration          `yaml:"max_clock_skew"`
	SessionGrace         Duration          `yaml:"session_grace"`
	ExposeSSID           bool              `yaml:"expose_ssid"`
	MaxCompressedBytes   int64             `yaml:"max_compressed_bytes"`
	MaxUncompressedBytes int64             `yaml:"max_uncompressed_bytes"`
	RateLimitPerMin      int               `yaml:"rate_limit_per_min"`
	SiteByGateway        map[string]string `yaml:"site_by_gateway"`
}

// ResolveToken loads the device push bearer token from token_file, token_env, or inline token.
func (p PushConfig) ResolveToken() (string, error) {
	if p.TokenFile != "" {
		raw, err := os.ReadFile(p.TokenFile)
		if err != nil {
			return "", fmt.Errorf("read push.token_file %q: %w", p.TokenFile, err)
		}
		return strings.TrimSpace(string(raw)), nil
	}
	if p.TokenEnv != "" {
		return strings.TrimSpace(os.Getenv(p.TokenEnv)), nil
	}
	return strings.TrimSpace(p.Token), nil
}

type IdentityConfig struct {
	Serial   string `yaml:"serial"`
	MAC      string `yaml:"mac"`
	Hostname string `yaml:"hostname"`
	Device   string `yaml:"device"`
}

func (i IdentityConfig) HasConstraint() bool {
	return i.Serial != "" || i.MAC != "" || i.Hostname != "" || i.Device != ""
}

type WebDashboardConfig struct {
	Enabled         bool             `yaml:"enabled"`
	Timeout         Duration         `yaml:"timeout"`
	MaxBodyBytes    int64            `yaml:"max_body_bytes"`
	OnlineInterval  Duration         `yaml:"online_interval"`
	OfflineInterval Duration         `yaml:"offline_interval"`
	DetailInterval  Duration         `yaml:"detail_interval"`
	TrackerInterval Duration         `yaml:"tracker_interval"`
	FreshnessLimit  Duration         `yaml:"freshness_limit"`
	MaxClockSkew    Duration         `yaml:"max_clock_skew"`
	SessionGrace    Duration         `yaml:"session_grace"`
	ExposeSSID      bool             `yaml:"expose_ssid"`
	Endpoints       []EndpointConfig `yaml:"endpoints"`
}

type EndpointConfig struct {
	Site                  string            `yaml:"site"`
	URL                   string            `yaml:"url"`
	Headers               map[string]string `yaml:"headers,omitempty"`
	TLSInsecureSkipVerify bool              `yaml:"tls_insecure_skip_verify,omitempty"`
}

type SyncthingDirConfig struct {
	Enabled      bool     `yaml:"enabled"`
	Path         string   `yaml:"path"`
	ScanInterval Duration `yaml:"scan_interval"`
}

type AnalyticsConfig struct {
	SleepDrain             SleepDrainConfig       `yaml:"sleep_drain"`
	PlayDrain              PlayDrainConfig        `yaml:"play_drain"`
	TrackerReconcile       TrackerReconcileConfig `yaml:"tracker_reconcile"`
	NormalizeLegacySystems *bool                  `yaml:"normalize_legacy_systems"`
	SystemAliases          map[string]string      `yaml:"system_aliases"`
}

func (a AnalyticsConfig) ShouldNormalizeLegacySystems() bool {
	if a.NormalizeLegacySystems == nil {
		return true
	}
	return *a.NormalizeLegacySystems
}

type SleepDrainConfig struct {
	MinDuration Duration `yaml:"min_duration"`
	MaxDuration Duration `yaml:"max_duration"`
}

type PlayDrainConfig struct {
	MinSessionDuration Duration `yaml:"min_session_duration"`
}

type TrackerReconcileConfig struct {
	DeltaTolerance Duration `yaml:"delta_tolerance"`
}

type SinksConfig struct {
	FileSnapshot  FileSnapshotConfig  `yaml:"file_snapshot"`
	JSONLEvents   JSONLEventsConfig   `yaml:"jsonl_events"`
	HTTP          HTTPSinkConfig      `yaml:"http"`
	LokiHTTP      LokiHTTPConfig      `yaml:"loki_http"`
	ZabbixTrapper ZabbixTrapperConfig `yaml:"zabbix_trapper"`
	MQTT          MQTTConfig          `yaml:"mqtt"`
}

type FileSnapshotConfig struct {
	Enabled     bool   `yaml:"enabled"`
	Path        string `yaml:"path"`
	WrappedPath string `yaml:"wrapped_path"`
	Mode        string `yaml:"mode"`
}

type JSONLEventsConfig struct {
	Enabled bool   `yaml:"enabled"`
	Path    string `yaml:"path"`
	Mode    string `yaml:"mode"`
}

type HTTPSinkConfig struct {
	Enabled bool              `yaml:"enabled"`
	Listen  string            `yaml:"listen"`
	API     HTTPFeatureConfig `yaml:"api"`
	Ingest  HTTPIngestConfig  `yaml:"ingest"`
	Metrics HTTPFeatureConfig `yaml:"metrics"`
}

type HTTPFeatureConfig struct {
	Enabled bool `yaml:"enabled"`
}

type HTTPIngestConfig struct {
	Enabled bool   `yaml:"enabled"`
	Listen  string `yaml:"listen,omitempty"`
}

type LokiHTTPConfig struct {
	Enabled            bool              `yaml:"enabled"`
	URL                string            `yaml:"url"`
	TenantID           string            `yaml:"tenant_id"`
	Timeout            Duration          `yaml:"timeout"`
	StructuredMetadata bool              `yaml:"structured_metadata"`
	StaticLabels       map[string]string `yaml:"static_labels"`
}

type ZabbixTrapperConfig struct {
	Enabled bool              `yaml:"enabled"`
	Server  string            `yaml:"server"`
	Timeout Duration          `yaml:"timeout"`
	HostMap map[string]string `yaml:"host_map"`
}

type MQTTConfig struct {
	Enabled               bool     `yaml:"enabled"`
	Broker                string   `yaml:"broker"`
	ClientID              string   `yaml:"client_id"`
	DiscoveryPrefix       string   `yaml:"discovery_prefix"`
	TopicPrefix           string   `yaml:"topic_prefix"`
	Username              string   `yaml:"username"`
	Password              string   `yaml:"password"`
	PasswordFile          string   `yaml:"password_file"`
	PasswordEnv           string   `yaml:"password_env"`
	TLSInsecureSkipVerify bool     `yaml:"tls_insecure_skip_verify"`
	Keepalive             Duration `yaml:"keepalive"`
	ConnectTimeout        Duration `yaml:"connect_timeout"`
	ExpireAfter           Duration `yaml:"expire_after"`
	PublishGameTitle      bool     `yaml:"publish_game_title"`
}

// ResolvePassword loads the MQTT broker password from password_file, password_env, or inline password.
func (m MQTTConfig) ResolvePassword() (string, error) {
	if m.PasswordFile != "" {
		raw, err := os.ReadFile(m.PasswordFile)
		if err != nil {
			return "", fmt.Errorf("read sinks.mqtt.password_file %q: %w", m.PasswordFile, err)
		}
		return strings.TrimSpace(string(raw)), nil
	}
	if m.PasswordEnv != "" {
		return strings.TrimSpace(os.Getenv(m.PasswordEnv)), nil
	}
	return strings.TrimSpace(m.Password), nil
}

// Load reads, applies defaults to, and validates a YAML config file.
func Load(path string) (*Config, error) {
	// #nosec G304 -- local CLI -config file path supplied by operator
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}
	return Parse(raw)
}

// Parse decodes YAML bytes strictly, applies defaults, and validates.
func Parse(raw []byte) (*Config, error) {
	var cfg Config
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("decode config yaml: %w", err)
	}
	cfg.applyDefaults()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) applyDefaults() {
	if c.Log.Level == "" {
		c.Log.Level = "info"
	}
	if c.Log.Format == "" {
		c.Log.Format = "json"
	}
	if c.Store.SQLitePath == "" {
		c.Store.SQLitePath = "/var/lib/muos-observer/state.db"
	}
	if c.Artwork.MaxDownloadBytes == 0 {
		c.Artwork.MaxDownloadBytes = 4 << 20 // 4 MiB
	}
	if c.Artwork.MaxDimension == 0 {
		c.Artwork.MaxDimension = 4096
	}
	if c.Artwork.ThumbMaxEdge == 0 {
		c.Artwork.ThumbMaxEdge = 240
	}
	c.Artwork.LocalDir = strings.TrimSpace(c.Artwork.LocalDir)
	c.Artwork.CacheDir = strings.TrimSpace(c.Artwork.CacheDir)
	if c.Artwork.CacheDir == "" && c.Store.SQLitePath != ":memory:" {
		c.Artwork.CacheDir = filepath.Join(filepath.Dir(c.Store.SQLitePath), "artwork-cache")
	}

	ra := &c.Integrations.RetroAchievements
	ra.Username = strings.TrimSpace(ra.Username)
	if ra.SyncInterval.Duration == 0 {
		ra.SyncInterval.Duration = 30 * time.Minute
	}
	if ra.Timeout.Duration == 0 {
		ra.Timeout.Duration = 15 * time.Second
	}
	if strings.TrimSpace(ra.BaseURL) == "" {
		ra.BaseURL = "https://retroachievements.org"
	}
	ra.BaseURL = strings.TrimRight(strings.TrimSpace(ra.BaseURL), "/")
	if strings.TrimSpace(ra.MediaBaseURL) == "" {
		ra.MediaBaseURL = "https://media.retroachievements.org"
	}
	ra.MediaBaseURL = strings.TrimRight(strings.TrimSpace(ra.MediaBaseURL), "/")
	if c.Analytics.SleepDrain.MinDuration.Duration == 0 {
		c.Analytics.SleepDrain.MinDuration.Duration = 30 * time.Minute
	}
	if c.Analytics.SleepDrain.MaxDuration.Duration == 0 {
		c.Analytics.SleepDrain.MaxDuration.Duration = 72 * time.Hour
	}
	if c.Analytics.PlayDrain.MinSessionDuration.Duration == 0 {
		c.Analytics.PlayDrain.MinSessionDuration.Duration = 5 * time.Minute
	}
	if c.Analytics.TrackerReconcile.DeltaTolerance.Duration == 0 {
		c.Analytics.TrackerReconcile.DeltaTolerance.Duration = 60 * time.Second
	}

	for i := range c.Devices {
		wd := &c.Devices[i].WebDashboard
		if wd.Timeout.Duration == 0 {
			wd.Timeout.Duration = 1500 * time.Millisecond
		}
		if wd.MaxBodyBytes == 0 {
			wd.MaxBodyBytes = 2 << 20 // 2 MiB
		}
		if wd.OnlineInterval.Duration == 0 {
			wd.OnlineInterval.Duration = 20 * time.Second
		}
		if wd.OfflineInterval.Duration == 0 {
			wd.OfflineInterval.Duration = 60 * time.Second
		}
		if wd.DetailInterval.Duration == 0 {
			wd.DetailInterval.Duration = 60 * time.Second
		}
		if wd.TrackerInterval.Duration == 0 {
			wd.TrackerInterval.Duration = 5 * time.Minute
		}
		if wd.FreshnessLimit.Duration == 0 {
			wd.FreshnessLimit.Duration = 180 * time.Second
		}
		if wd.MaxClockSkew.Duration == 0 {
			wd.MaxClockSkew.Duration = 60 * time.Second
		}
		if wd.SessionGrace.Duration == 0 {
			wd.SessionGrace.Duration = 150 * time.Second
		}
		for j := range wd.Endpoints {
			wd.Endpoints[j].URL = strings.TrimRight(strings.TrimSpace(wd.Endpoints[j].URL), "/")
		}

		p := &c.Devices[i].Push
		if p.DefaultSite == "" {
			p.DefaultSite = "roaming"
		}
		if p.FreshnessLimit.Duration == 0 {
			p.FreshnessLimit.Duration = wd.FreshnessLimit.Duration
		}
		if p.MaxClockSkew.Duration == 0 {
			p.MaxClockSkew.Duration = wd.MaxClockSkew.Duration
		}
		if p.SessionGrace.Duration == 0 {
			p.SessionGrace.Duration = wd.SessionGrace.Duration
		}
		if p.MaxCompressedBytes == 0 {
			p.MaxCompressedBytes = 1 << 20 // 1 MiB compressed cap
		}
		if p.MaxUncompressedBytes == 0 {
			p.MaxUncompressedBytes = 4 << 20 // 4 MiB uncompressed cap (anti gzip-bomb)
		}
		if p.RateLimitPerMin == 0 {
			p.RateLimitPerMin = 30
		}
	}

	if c.Sinks.FileSnapshot.Mode == "" {
		c.Sinks.FileSnapshot.Mode = "0644"
	}
	if c.Sinks.JSONLEvents.Mode == "" {
		c.Sinks.JSONLEvents.Mode = "0640"
	}
	if envListen := strings.TrimSpace(os.Getenv("MUOS_OBSERVER_LISTEN")); envListen != "" {
		if strings.TrimSpace(c.Sinks.HTTP.Listen) == "" || strings.TrimSpace(c.Sinks.HTTP.Listen) == "127.0.0.1:9477" {
			c.Sinks.HTTP.Listen = envListen
		}
	}
	if strings.TrimSpace(c.Sinks.HTTP.Listen) == "" {
		c.Sinks.HTTP.Listen = "127.0.0.1:9477"
	}
	c.Sinks.HTTP.Ingest.Listen = strings.TrimSpace(c.Sinks.HTTP.Ingest.Listen)
	if c.Sinks.LokiHTTP.Timeout.Duration == 0 {
		c.Sinks.LokiHTTP.Timeout.Duration = 5 * time.Second
	}

	mq := &c.Sinks.MQTT
	mq.Broker = strings.TrimSpace(mq.Broker)
	mq.ClientID = strings.TrimSpace(mq.ClientID)
	if mq.ClientID == "" {
		mq.ClientID = "muos-observer"
	}
	mq.DiscoveryPrefix = strings.TrimSpace(mq.DiscoveryPrefix)
	if mq.DiscoveryPrefix == "" {
		mq.DiscoveryPrefix = "homeassistant"
	}
	mq.TopicPrefix = strings.TrimSpace(mq.TopicPrefix)
	if mq.TopicPrefix == "" {
		mq.TopicPrefix = "muos_observer"
	}
	if mq.Keepalive.Duration == 0 {
		mq.Keepalive.Duration = 30 * time.Second
	}
	if mq.ConnectTimeout.Duration == 0 {
		mq.ConnectTimeout.Duration = 5 * time.Second
	}
	if mq.ExpireAfter.Duration == 0 {
		mq.ExpireAfter.Duration = 300 * time.Second
	}
}

func (c *Config) Validate() error {
	switch strings.ToLower(c.Log.Level) {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("invalid log.level %q", c.Log.Level)
	}
	switch strings.ToLower(c.Log.Format) {
	case "json", "text":
	default:
		return fmt.Errorf("invalid log.format %q", c.Log.Format)
	}
	if strings.TrimSpace(c.Store.SQLitePath) == "" {
		return errors.New("store.sqlite_path must not be empty")
	}
	if strings.ContainsRune(c.Artwork.LocalDir, '\x00') || strings.ContainsRune(c.Artwork.CacheDir, '\x00') {
		return errors.New("artwork directories must not contain NUL bytes")
	}
	if c.Artwork.MaxDownloadBytes <= 0 {
		return errors.New("artwork.max_download_bytes must be positive")
	}
	if c.Artwork.MaxDimension <= 0 || c.Artwork.MaxDimension > 16384 {
		return errors.New("artwork.max_dimension must be between 1 and 16384")
	}
	if c.Artwork.ThumbMaxEdge < 32 || c.Artwork.ThumbMaxEdge > 1024 {
		return errors.New("artwork.thumb_max_edge must be between 32 and 1024")
	}

	if ra := c.Integrations.RetroAchievements; ra.Enabled {
		if ra.Username == "" {
			return errors.New("integrations.retroachievements.username must not be empty when enabled")
		}
		key, err := ra.ResolveAPIKey()
		if err != nil {
			return err
		}
		if key == "" {
			return errors.New("integrations.retroachievements api key must not be empty (use api_key_file, api_key_env, or api_key)")
		}
		if ra.SyncInterval.Duration <= 0 {
			return errors.New("integrations.retroachievements.sync_interval must be positive")
		}
		if ra.Timeout.Duration <= 0 {
			return errors.New("integrations.retroachievements.timeout must be positive")
		}
		for _, field := range []struct {
			name string
			raw  string
		}{
			{"integrations.retroachievements.base_url", ra.BaseURL},
			{"integrations.retroachievements.media_base_url", ra.MediaBaseURL},
		} {
			u, err := url.Parse(field.raw)
			if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.RawQuery != "" || u.Fragment != "" {
				return fmt.Errorf("%s %q must be a valid http/https base URL without query or fragment", field.name, field.raw)
			}
		}
	}
	if len(c.Devices) == 0 {
		return errors.New("at least one device must be configured")
	}

	seenIDs := make(map[string]struct{}, len(c.Devices))
	for i, d := range c.Devices {
		if strings.TrimSpace(d.ID) == "" {
			return fmt.Errorf("devices[%d].id must not be empty", i)
		}
		if _, dup := seenIDs[d.ID]; dup {
			return fmt.Errorf("duplicate device id %q", d.ID)
		}
		seenIDs[d.ID] = struct{}{}

		if d.SyncthingDir.Enabled {
			return fmt.Errorf("device %q: syncthing_dir source is planned but not yet implemented", d.ID)
		}
		if !d.WebDashboard.Enabled && !d.Push.Enabled {
			return fmt.Errorf("device %q: at least one source (web_dashboard or push) must be enabled", d.ID)
		}
		if d.Push.Enabled {
			if !c.Sinks.HTTP.Enabled || !c.Sinks.HTTP.Ingest.Enabled {
				return fmt.Errorf("device %q: push.enabled requires sinks.http.enabled and sinks.http.ingest.enabled", d.ID)
			}
			tok, err := d.Push.ResolveToken()
			if err != nil {
				return fmt.Errorf("device %q: %w", d.ID, err)
			}
			if len(tok) < 32 {
				return fmt.Errorf("device %q: push bearer token must be at least 32 characters (use token_file, token_env, or token)", d.ID)
			}
			if d.Push.MaxCompressedBytes <= 0 || d.Push.MaxUncompressedBytes <= 0 {
				return fmt.Errorf("device %q: push body limits must be positive", d.ID)
			}
		}
		if d.WebDashboard.Enabled {
			if len(d.WebDashboard.Endpoints) == 0 {
				return fmt.Errorf("device %q: web_dashboard.endpoints must not be empty", d.ID)
			}
			if d.WebDashboard.Timeout.Duration <= 0 {
				return fmt.Errorf("device %q: web_dashboard.timeout must be positive", d.ID)
			}
			if d.WebDashboard.MaxBodyBytes <= 0 {
				return fmt.Errorf("device %q: web_dashboard.max_body_bytes must be positive", d.ID)
			}
			seenSites := make(map[string]struct{}, len(d.WebDashboard.Endpoints))
			for j, ep := range d.WebDashboard.Endpoints {
				if strings.TrimSpace(ep.Site) == "" {
					return fmt.Errorf("device %q: endpoints[%d].site must not be empty", d.ID, j)
				}
				if _, dup := seenSites[ep.Site]; dup {
					return fmt.Errorf("device %q: duplicate endpoint site %q", d.ID, ep.Site)
				}
				seenSites[ep.Site] = struct{}{}
				u, err := url.Parse(ep.URL)
				if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
					return fmt.Errorf("device %q: endpoints[%d].url %q must be a valid http/https URL", d.ID, j, ep.URL)
				}
			}
		}
	}

	if c.Analytics.SleepDrain.MinDuration.Duration >= c.Analytics.SleepDrain.MaxDuration.Duration {
		return errors.New("analytics.sleep_drain.min_duration must be less than max_duration")
	}

	if c.Sinks.FileSnapshot.Enabled {
		if strings.TrimSpace(c.Sinks.FileSnapshot.Path) == "" {
			return errors.New("sinks.file_snapshot.path must not be empty when enabled")
		}
		if _, err := ParseFileMode(c.Sinks.FileSnapshot.Mode); err != nil {
			return fmt.Errorf("sinks.file_snapshot.mode: %w", err)
		}
	}
	if c.Sinks.JSONLEvents.Enabled {
		if strings.TrimSpace(c.Sinks.JSONLEvents.Path) == "" {
			return errors.New("sinks.jsonl_events.path must not be empty when enabled")
		}
		if _, err := ParseFileMode(c.Sinks.JSONLEvents.Mode); err != nil {
			return fmt.Errorf("sinks.jsonl_events.mode: %w", err)
		}
	}
	if c.Sinks.LokiHTTP.Enabled {
		u, err := url.Parse(c.Sinks.LokiHTTP.URL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return fmt.Errorf("sinks.loki_http.url %q must be a valid http/https URL", c.Sinks.LokiHTTP.URL)
		}
	}
	if c.Sinks.HTTP.Enabled {
		if _, _, err := net.SplitHostPort(c.Sinks.HTTP.Listen); err != nil {
			return fmt.Errorf("sinks.http.listen %q must be a valid host:port: %w", c.Sinks.HTTP.Listen, err)
		}
		if c.Sinks.HTTP.Ingest.Listen != "" {
			if _, _, err := net.SplitHostPort(c.Sinks.HTTP.Ingest.Listen); err != nil {
				return fmt.Errorf("sinks.http.ingest.listen %q must be a valid host:port: %w", c.Sinks.HTTP.Ingest.Listen, err)
			}
		}
	}
	if c.Sinks.ZabbixTrapper.Enabled {
		return errors.New("sinks.zabbix_trapper is planned but not yet implemented")
	}
	if c.Sinks.MQTT.Enabled {
		mq := c.Sinks.MQTT
		u, err := url.Parse(mq.Broker)
		if err != nil || u.Host == "" {
			return fmt.Errorf("sinks.mqtt.broker %q must be a valid broker URL (e.g. tcp://127.0.0.1:1883 or tls://broker:8883)", mq.Broker)
		}
		switch strings.ToLower(u.Scheme) {
		case "tcp", "mqtt", "ssl", "tls", "mqtts":
		default:
			return fmt.Errorf("sinks.mqtt.broker %q has unsupported scheme %q (use tcp, mqtt, tls, ssl, or mqtts)", mq.Broker, u.Scheme)
		}
		if err := validateMQTTPrefix("sinks.mqtt.topic_prefix", mq.TopicPrefix); err != nil {
			return err
		}
		if err := validateMQTTPrefix("sinks.mqtt.discovery_prefix", mq.DiscoveryPrefix); err != nil {
			return err
		}
		if _, err := mq.ResolvePassword(); err != nil {
			return err
		}
		if mq.Keepalive.Duration < 10*time.Second || mq.Keepalive.Duration > time.Hour {
			return errors.New("sinks.mqtt.keepalive must be between 10s and 1h")
		}
		if mq.ConnectTimeout.Duration <= 0 {
			return errors.New("sinks.mqtt.connect_timeout must be positive")
		}
		if mq.ExpireAfter.Duration < 30*time.Second {
			return errors.New("sinks.mqtt.expire_after must be at least 30s")
		}
	}
	return nil
}

func validateMQTTPrefix(field, prefix string) error {
	if prefix == "" || strings.HasPrefix(prefix, "/") || strings.HasSuffix(prefix, "/") ||
		strings.ContainsAny(prefix, "#+ \t\r\n") {
		return fmt.Errorf("%s %q must be a non-empty MQTT topic prefix without leading/trailing slashes, wildcards, or whitespace", field, prefix)
	}
	return nil
}

// ParseFileMode parses an octal permission string such as "0644" or "0640".
func ParseFileMode(s string) (os.FileMode, error) {
	v, err := strconv.ParseUint(strings.TrimSpace(s), 8, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid octal file mode %q: %w", s, err)
	}
	if v > 0o777 {
		return 0, fmt.Errorf("file mode %q out of range", s)
	}
	return os.FileMode(v), nil
}
