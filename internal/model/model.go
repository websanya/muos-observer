package model

import "time"

const SchemaVersion = 1

// ErrorClass is a bounded enum of normalized collection errors.
type ErrorClass string

const (
	ErrorNone              ErrorClass = ""
	ErrorOfflineTimeout    ErrorClass = "offline_timeout"
	ErrorConnectionRefused ErrorClass = "connection_refused"
	ErrorHTTPStatus        ErrorClass = "http_status"
	ErrorDecode            ErrorClass = "decode_error"
	ErrorBodyTooLarge      ErrorClass = "body_too_large"
	ErrorIdentityMismatch  ErrorClass = "identity_mismatch"
	ErrorStaleSource       ErrorClass = "stale_source"
)

// FleetSnapshot is the atomic multi-device JSON snapshot written for Zabbix Agent 2 + LLD.
type FleetSnapshot struct {
	SchemaVersion int                       `json:"schema_version"`
	At            int64                     `json:"at"`
	Observer      ObserverInfo              `json:"observer"`
	LLDDevices    []LLDDevice               `json:"lld_devices"`
	Devices       map[string]DeviceSnapshot `json:"devices"`
}

type ObserverInfo struct {
	OK      int    `json:"ok"`
	Version string `json:"version"`
}

type LLDDevice struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Model string `json:"model"`
}

type DeviceSnapshot struct {
	ID               string             `json:"id"`
	Name             string             `json:"name"`
	Model            string             `json:"model"`
	Online           int                `json:"online"`
	Valid            int                `json:"valid"`
	SourceClockValid int                `json:"source_clock_valid"`
	ClockSkewS       *int64             `json:"clock_skew_s"`
	FreshnessLimitS  int64              `json:"freshness_limit_s"`
	SourceAt         *int64             `json:"source_at"`
	DetailSourceAt   *int64             `json:"detail_source_at"`
	LastSeenAt       *int64             `json:"last_seen_at"`
	Site             string             `json:"site"`
	LastSite         string             `json:"last_site"`
	ClientVersion    string             `json:"client_version,omitempty"`
	Error            *string            `json:"error"`
	Values           DeviceValues       `json:"values"`
	FieldValid       map[string]int     `json:"field_valid"`
	Storage          []StorageSnapshot  `json:"storage,omitempty"`
	Integrity        *IntegritySnapshot `json:"integrity,omitempty"`
	Activity         *ActivitySummary   `json:"activity,omitempty"`
}

// DeviceValues holds scalar metrics. Pointer fields serialize as JSON null when unknown.
type DeviceValues struct {
	OSVersion             *string           `json:"os_version"`
	OSBuild               *string           `json:"os_build"`
	Kernel                *string           `json:"kernel"`
	Hostname              *string           `json:"hostname"`
	DeviceIP              *string           `json:"device_ip"`
	BatteryPercent        *int              `json:"battery_percent"`
	BatteryVoltageMV      *int              `json:"battery_voltage_mv"`
	BatteryCharging       *int              `json:"battery_charging"`
	BatteryStatus         *string           `json:"battery_status"`
	BatteryHealth         *string           `json:"battery_health"`
	BatteryDesignMAH      *int              `json:"battery_design_mah"`
	UptimeS                  *int64            `json:"uptime_s"`
	CPUTempC                 *float64          `json:"cpu_temp_c"`
	CPUTempRaw               *int64            `json:"cpu_temp_raw,omitempty"`
	CPUTempUnit              *string           `json:"cpu_temp_unit,omitempty"`
	CPUTempValid             *bool             `json:"cpu_temp_valid,omitempty"`
	CPUFreqKHz               *int64            `json:"cpu_freq_khz"`
	CPUGovernor           *string           `json:"cpu_governor"`
	GPUFreqHz             *int64            `json:"gpu_freq_hz"`
	GPUGovernor           *string           `json:"gpu_governor"`
	Load1                 *float64          `json:"load_1"`
	Load5                 *float64          `json:"load_5"`
	Load15                *float64          `json:"load_15"`
	Tasks                 *int              `json:"tasks"`
	MemTotalBytes         *int64            `json:"mem_total_bytes"`
	MemAvailableBytes     *int64            `json:"mem_available_bytes"`
	MemUsedPercent        *float64          `json:"mem_used_percent"`
	SwapTotalBytes        *int64            `json:"swap_total_bytes"`
	SwapFreeBytes         *int64            `json:"swap_free_bytes"`
	WiFiSignalDBM         *int              `json:"wifi_signal_dbm"`
	WiFiFreqMHz           *int              `json:"wifi_freq_mhz"`
	WiFiSSID              *string           `json:"wifi_ssid"`
	TrafficRxBytes        *int64            `json:"traffic_rx_bytes"`
	TrafficTxBytes        *int64            `json:"traffic_tx_bytes"`
	RunningProcess        *string           `json:"running_process"`
	RunningModule         *string           `json:"running_module"`
	Playing               *int              `json:"playing"`
	ActiveGame            *string           `json:"active_game"`
	ActiveSystem          *string           `json:"active_system"`
	ActiveCore               *string           `json:"active_core"`
	ActiveSessionDurationS   *int64            `json:"active_session_duration_s,omitempty"`
	ActiveArtworkID          *string           `json:"active_artwork_id,omitempty"`
	ActiveAchievements    *GameAchievements `json:"active_achievements,omitempty"`
	Theme                 *string           `json:"theme"`
	PowerLastChargedAt    *int64            `json:"power_last_charged_at"`
	PowerTimeOnBatteryS   *int64            `json:"power_time_on_battery_s"`
	PowerOffDurationS     *int64            `json:"power_off_duration_s"`
	PowerOffDeltaPct      *int              `json:"power_off_delta_pct"`
	SleepDrainPct            *float64          `json:"sleep_drain_pct"`
	SleepDrainRatePctPerH    *float64          `json:"sleep_drain_rate_pct_per_h"`
	SleepDrainConfidence     *string           `json:"sleep_drain_confidence,omitempty"`
	SleepDrainClassification *string           `json:"sleep_drain_classification,omitempty"`
	PlayDrainRatePctPerH     *float64          `json:"play_drain_rate_pct_per_h"`
	LastWakeMode             *string           `json:"last_wake_mode,omitempty"`
	LastWakeResidencyS       *float64          `json:"last_wake_residency_s,omitempty"`
	LastWakeCurrentMA        *float64          `json:"last_wake_current_ma,omitempty"`
}

type StorageSnapshot struct {
	Label       string  `json:"label"`
	Mount       string  `json:"mount"`
	TotalBytes  int64   `json:"total_bytes"`
	UsedBytes   int64   `json:"used_bytes"`
	UsedPercent float64 `json:"used_percent"`
}

type IntegritySnapshot struct {
	Signature     bool `json:"signature"`
	Provenance    bool `json:"provenance"`
	Scripts       bool `json:"scripts"`
	Frontend      bool `json:"frontend"`
	Device        bool `json:"device"`
	Kernel        bool `json:"kernel"`
	Modules       bool `json:"modules"`
	DTB           bool `json:"dtb"`
	Ramdisk       bool `json:"ramdisk"`
	Bootloader    bool `json:"bootloader"`
	BootResources bool `json:"boot_resources"`
	PassedCount   int  `json:"passed_count"`
	TotalCount    int  `json:"total_count"`
}

type ActivitySummary struct {
	Titles         int              `json:"titles"`
	Launches       int              `json:"launches"`
	TotalTimeS     int64            `json:"total_time_s"`
	PlaytimeBySys  map[string]int64 `json:"playtime_by_system,omitempty"`
	PlaytimeByCore map[string]int64 `json:"playtime_by_core,omitempty"`
}

// Event is an immutable structured record emitted to JSONL / Loki.
// TS is always server emission time (UTC) to remain safe under short Loki retention.
type Event struct {
	TS         time.Time      `json:"ts"`
	Event      string         `json:"event"`
	DeviceID   string         `json:"device_id"`
	DeviceName string         `json:"device_name,omitempty"`
	Site       string         `json:"site,omitempty"`
	Payload    map[string]any `json:"payload,omitempty"`
}

// GameAchievements summarizes matched RetroAchievements progress for a game.
type GameAchievements struct {
	RAGameID         int    `json:"ra_game_id"`
	Unlocked         int    `json:"unlocked"`
	UnlockedHardcore int    `json:"unlocked_hardcore"`
	Total            int    `json:"total"`
	PointsEarned     int    `json:"points_earned,omitempty"`
	PointsTotal      int    `json:"points_total,omitempty"`
	HighestAwardKind string `json:"highest_award_kind,omitempty"`
	HighestAwardAt   string `json:"highest_award_at,omitempty"`
	LastAwardAt      string `json:"last_award_at,omitempty"`
}

// WrappedAchievements summarizes RetroAchievements totals across matched titles in a Wrapped view.
type WrappedAchievements struct {
	Enabled          bool   `json:"enabled"`
	Username         string `json:"username,omitempty"`
	MatchedGames     int    `json:"matched_games"`
	UnlockedTotal    int    `json:"unlocked_total"`
	UnlockedHardcore int    `json:"unlocked_hardcore"`
	PossibleTotal    int    `json:"possible_total"`
	MasteredGames    int    `json:"mastered_games"`
	BeatenGames      int    `json:"beaten_games"`
	LastSyncAt       int64  `json:"last_sync_at,omitempty"`
}

// RAGameRecord persists a RetroAchievements game completion record in SQLite.
type RAGameRecord struct {
	RAGameID              int    `json:"ra_game_id"`
	ConsoleID             int    `json:"console_id"`
	ConsoleName           string `json:"console_name"`
	CanonicalSystem       string `json:"canonical_system"`
	Title                 string `json:"title"`
	CleanTitle            string `json:"clean_title"`
	IsSubset              bool   `json:"is_subset"`
	ImageIcon             string `json:"image_icon,omitempty"`
	ImageBoxArt           string `json:"image_box_art,omitempty"`
	MaxPossible           int    `json:"max_possible"`
	NumAwarded            int    `json:"num_awarded"`
	NumAwardedHardcore    int    `json:"num_awarded_hardcore"`
	ScoreAchieved         int    `json:"score_achieved,omitempty"`
	ScoreAchievedHardcore int    `json:"score_achieved_hardcore,omitempty"`
	PossibleScore         int    `json:"possible_score,omitempty"`
	HighestAwardKind      string `json:"highest_award_kind,omitempty"`
	HighestAwardDate      string `json:"highest_award_date,omitempty"`
	MostRecentAwardedDate string `json:"most_recent_awarded_date,omitempty"`
	LastPlayedAt          string `json:"last_played_at,omitempty"`
	SyncedAt              int64  `json:"synced_at"`
}

// GameRecord represents durable cumulative per-game statistics stored in SQLite.
type GameRecord struct {
	DeviceID      string            `json:"device_id"`
	GameKey       string            `json:"game_key"`
	Name          string            `json:"name"`
	System        string            `json:"system"`
	Path          string            `json:"path,omitempty"`
	Launches      int               `json:"launches"`
	TotalTimeS    int64             `json:"total_time_s"`
	FirstPlayedAt int64             `json:"first_played_at"`
	LastPlayedAt  int64             `json:"last_played_at"`
	LastSessionS  int64             `json:"last_session_s"`
	LongestSessS  int64             `json:"longest_session_s"`
	LastCore      string            `json:"last_core"`
	LastRuntime   string            `json:"last_runtime"`
	LastMode      string            `json:"last_mode"`
	UpdatedAt     int64             `json:"updated_at"`
	ArtworkID     string            `json:"artwork_id,omitempty"`
	Achievements  *GameAchievements `json:"achievements,omitempty"`
}

// SessionRecord represents an individual play session persisted in SQLite.
type SessionRecord struct {
	DeviceID     string   `json:"device_id"`
	GameKey      string   `json:"game_key"`
	GameName     string   `json:"game_name"`
	System       string   `json:"system"`
	StartAt      int64    `json:"start_at"`
	EndAt        int64    `json:"end_at"`
	LengthS      int64    `json:"length_s"`
	Core         string   `json:"core"`
	Runtime      string   `json:"runtime"`
	Mode         string   `json:"mode"`
	Site         string   `json:"site,omitempty"`
	BatteryDelta *int     `json:"battery_delta"`
	TemperatureC *float64 `json:"temperature_c"`
	Governor     string   `json:"governor,omitempty"`
	Suspends     int      `json:"suspends"`
	Ended        string   `json:"ended,omitempty"`
	ExitCode     *int     `json:"exit_code"`
	Origin       string   `json:"origin"` // "tracker" | "live"
	Approximate  bool     `json:"approximate"`
	RecordedAt   int64    `json:"recorded_at"`
}

const (
	SleepClassConfirmed           = "confirmed_sleep"
	SleepClassProbable            = "probable_sleep"
	SleepClassOfflineUnknown      = "offline_unknown"
	SleepClassReboot              = "reboot"
	SleepClassChargingInterrupted = "charging_interrupted"
	SleepClassInsufficientData    = "insufficient_data"

	SleepConfidenceLow    = "low"
	SleepConfidenceMedium = "medium"
	SleepConfidenceHigh   = "high"
)

// Sleep modes classified from wake.trace residency fields.
const (
	SleepModeKernelS3  = "kernel_s3"
	SleepModeUserspace = "userspace"
	SleepModeUnknown   = "unknown"
)

// WakeTraceRecord is one parsed /opt/muos/log/wake.trace suspend/wake cycle.
// Pointer fields are nil when the device logged "unavailable".
type WakeTraceRecord struct {
	DeviceID          string   `json:"device_id"`
	Site              string   `json:"site,omitempty"`
	LoggedAtText      string   `json:"logged_at_text"`
	LoggedAt          int64    `json:"logged_at"`
	ElapsedS          int64    `json:"elapsed_s"`
	CapacityBeforePct *int     `json:"capacity_before_pct"`
	CapacityAfterPct  *int     `json:"capacity_after_pct"`
	CapacityDeltaPct  *int     `json:"capacity_delta_pct"`
	AverageCurrentMA  *float64 `json:"average_current_ma"`
	VoltageBeforeMV   *int     `json:"voltage_before_mv"`
	VoltageAfterMV    *int     `json:"voltage_after_mv"`
	SuspendResumeS    *float64 `json:"suspend_resume_s"`
	KernelResidencyS  *float64 `json:"kernel_residency_s"`
	SleepMode         string   `json:"sleep_mode"`
	WakeSources       string   `json:"wake_sources,omitempty"`
	WakeIRQ           string   `json:"wake_irq,omitempty"`
	FiredIRQs         []string `json:"fired_irqs,omitempty"`
	RecordedAt        int64    `json:"recorded_at"`
}

// SleepDrainRecord stores a classified sleep or offline interval evaluation in SQLite.
type SleepDrainRecord struct {
	DeviceID         string  `json:"device_id"`
	MeasuredAt       int64   `json:"measured_at"`
	Site             string  `json:"site,omitempty"`
	SleepDurationS   int64   `json:"sleep_duration_s"`
	BatteryBeforePct int     `json:"battery_before_pct"`
	BatteryAfterPct  int     `json:"battery_after_pct"`
	DrainPct         float64 `json:"drain_pct"`
	DrainRatePctPerH float64 `json:"drain_rate_pct_per_h"`
	Classification   string  `json:"classification,omitempty"`
	Confidence       string  `json:"confidence,omitempty"`
	Reason           string  `json:"reason,omitempty"`
	Excluded         bool    `json:"excluded,omitempty"`
	OSVersion        string  `json:"os_version,omitempty"`
}

// BatteryLabSummary aggregates recent valid sleep nights and excluded offline intervals.
type BatteryLabSummary struct {
	GeneratedAt             int64              `json:"generated_at"`
	DeviceID                string             `json:"device_id,omitempty"`
	Last7Nights             []SleepDrainRecord `json:"last_7_nights"`
	MedianSleepDrainPctPerH *float64           `json:"median_sleep_drain_pct_per_h,omitempty"`
	BestNight               *SleepDrainRecord  `json:"best_night,omitempty"`
	WorstNight              *SleepDrainRecord  `json:"worst_night,omitempty"`
	TotalValidSleepS        int64              `json:"total_valid_sleep_s"`
	ValidSamples            int                `json:"valid_samples"`
	ExcludedIntervals       []SleepDrainRecord `json:"excluded_intervals"`
	WakeEvents              []WakeTraceRecord  `json:"wake_events,omitempty"`
	KernelS3Sessions        int                `json:"kernel_s3_sessions"`
	UserspaceSessions       int                `json:"userspace_sessions"`
	MedianWakeCurrentMA     *float64           `json:"median_wake_current_ma,omitempty"`
}

// WrappedSummary is returned by GET /api/v1/wrapped and rendered on /wrapped.
type WrappedSummary struct {
	GeneratedAt          int64                `json:"generated_at"`
	DeviceID             string               `json:"device_id,omitempty"`
	Period               string               `json:"period,omitempty"`
	From                 int64                `json:"from,omitempty"`
	To                   int64                `json:"to,omitempty"`
	SessionHistoryOnly   bool                 `json:"session_history_only,omitempty"`
	TotalTitles          int                  `json:"total_titles"`
	TotalLaunches        int                  `json:"total_launches"`
	TotalPlaytimeS       int64                `json:"total_playtime_s"`
	SessionCount         int                  `json:"session_count"`
	LongestSessionS      int64                `json:"longest_session_s,omitempty"`
	TotalSuspends        int                  `json:"total_suspends,omitempty"`
	FavoriteSite         string               `json:"favorite_site,omitempty"`
	AvgSleepDrainPctPerH *float64             `json:"avg_sleep_drain_pct_per_h,omitempty"`
	SleepDrainSamples    int                  `json:"sleep_drain_samples,omitempty"`
	Achievements         *WrappedAchievements `json:"achievements,omitempty"`
	BySystem             []BreakdownItem      `json:"by_system"`
	ByCore               []BreakdownItem      `json:"by_core"`
	ByRuntime            []BreakdownItem      `json:"by_runtime"`
	BySite               []BreakdownItem      `json:"by_site,omitempty"`
	TopGames             []GameRecord         `json:"top_games"`
	RecentSessions       []SessionRecord      `json:"recent_sessions"`
}

type BreakdownItem struct {
	Name     string `json:"name"`
	TimeS    int64  `json:"time_s"`
	Launches int    `json:"launches"`
	Titles   int    `json:"titles"`
}
