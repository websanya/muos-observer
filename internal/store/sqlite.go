package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "github.com/ncruces/go-sqlite3/driver"

	"github.com/websanya/muos-observer/internal/model"
)

type DeviceState struct {
	DeviceID              string
	LastSite              string
	LastSeenAt            int64
	LastUptimeS           int64
	LastBatteryPct        *int
	LastCharging          *int
	LastOSVersion         string
	LastPowerOffSig       string
	LastTrackerTotalS     int64
	PreSleepAt            int64
	PreSleepBatteryPct    *int
	PreSleepUptimeS       int64
	PreSleepTrackerTotalS int64
	UpdatedAt             int64
}

type ActiveSession struct {
	DeviceID     string
	LiveKey      string
	GameName     string
	System       string
	Core         string
	Process      string
	Site         string
	StartedAt    int64
	LastSeenAt   int64
	BatteryStart *int
	BatteryLast  *int
	ChargingSeen bool
}

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	if path != ":memory:" {
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return nil, fmt.Errorf("mkdir sqlite dir %q: %w", dir, err)
		}
	}

	dsn := path
	if path != ":memory:" {
		dsn = "file:" + path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)"
	}

	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %q: %w", path, err)
	}
	// Keep a single connection to avoid per-connection WASM memory overhead and SQLITE_BUSY.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	if path != ":memory:" {
		_ = os.Chmod(path, 0o600)
	}

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	_, _ = s.db.Exec(`PRAGMA wal_checkpoint(TRUNCATE);`)
	return s.db.Close()
}

func (s *Store) migrate() error {
	const ddl = `
CREATE TABLE IF NOT EXISTS device_state (
	device_id TEXT PRIMARY KEY,
	last_site TEXT NOT NULL DEFAULT '',
	last_seen_at INTEGER NOT NULL DEFAULT 0,
	last_uptime_s INTEGER NOT NULL DEFAULT 0,
	last_battery_pct INTEGER,
	last_charging INTEGER,
	last_os_version TEXT NOT NULL DEFAULT '',
	last_power_off_sig TEXT NOT NULL DEFAULT '',
	last_tracker_total_s INTEGER NOT NULL DEFAULT 0,
	pre_sleep_at INTEGER NOT NULL DEFAULT 0,
	pre_sleep_battery_pct INTEGER,
	pre_sleep_uptime_s INTEGER NOT NULL DEFAULT 0,
	pre_sleep_tracker_total_s INTEGER NOT NULL DEFAULT 0,
	updated_at INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS active_sessions (
	device_id TEXT PRIMARY KEY,
	live_key TEXT NOT NULL,
	game_name TEXT NOT NULL,
	system TEXT NOT NULL DEFAULT '',
	core TEXT NOT NULL DEFAULT '',
	process TEXT NOT NULL DEFAULT '',
	site TEXT NOT NULL DEFAULT '',
	started_at INTEGER NOT NULL,
	last_seen_at INTEGER NOT NULL,
	battery_start INTEGER,
	battery_last INTEGER,
	charging_seen INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS games (
	device_id TEXT NOT NULL,
	game_key TEXT NOT NULL,
	name TEXT NOT NULL,
	system TEXT NOT NULL DEFAULT '',
	path TEXT NOT NULL DEFAULT '',
	launches INTEGER NOT NULL DEFAULT 0,
	total_time_s INTEGER NOT NULL DEFAULT 0,
	first_played_at INTEGER NOT NULL DEFAULT 0,
	last_played_at INTEGER NOT NULL DEFAULT 0,
	last_session_s INTEGER NOT NULL DEFAULT 0,
	longest_session_s INTEGER NOT NULL DEFAULT 0,
	last_core TEXT NOT NULL DEFAULT '',
	last_runtime TEXT NOT NULL DEFAULT '',
	last_mode TEXT NOT NULL DEFAULT '',
	updated_at INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (device_id, game_key)
);

CREATE TABLE IF NOT EXISTS sessions (
	device_id TEXT NOT NULL,
	game_key TEXT NOT NULL,
	start_at INTEGER NOT NULL,
	game_name TEXT NOT NULL,
	system TEXT NOT NULL DEFAULT '',
	end_at INTEGER NOT NULL,
	length_s INTEGER NOT NULL,
	core TEXT NOT NULL DEFAULT '',
	runtime TEXT NOT NULL DEFAULT '',
	mode TEXT NOT NULL DEFAULT '',
	site TEXT NOT NULL DEFAULT '',
	battery_delta INTEGER,
	temperature_c REAL,
	governor TEXT NOT NULL DEFAULT '',
	suspends INTEGER NOT NULL DEFAULT 0,
	ended TEXT NOT NULL DEFAULT '',
	exit_code INTEGER,
	origin TEXT NOT NULL DEFAULT 'tracker',
	approximate INTEGER NOT NULL DEFAULT 0,
	recorded_at INTEGER NOT NULL,
	PRIMARY KEY (device_id, game_key, start_at)
);

CREATE TABLE IF NOT EXISTS sleep_drain_events (
	device_id TEXT NOT NULL,
	measured_at INTEGER NOT NULL,
	site TEXT NOT NULL DEFAULT '',
	sleep_duration_s INTEGER NOT NULL,
	battery_before_pct INTEGER NOT NULL,
	battery_after_pct INTEGER NOT NULL,
	drain_pct REAL NOT NULL,
	drain_rate_pct_per_h REAL NOT NULL,
	classification TEXT NOT NULL DEFAULT 'confirmed_sleep',
	confidence TEXT NOT NULL DEFAULT 'medium',
	reason TEXT NOT NULL DEFAULT '',
	excluded INTEGER NOT NULL DEFAULT 0,
	os_version TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (device_id, measured_at)
);

CREATE TABLE IF NOT EXISTS wake_trace_events (
	device_id TEXT NOT NULL,
	site TEXT NOT NULL DEFAULT '',
	logged_at INTEGER NOT NULL,
	logged_at_text TEXT NOT NULL,
	elapsed_s INTEGER NOT NULL,
	capacity_before_pct INTEGER NOT NULL DEFAULT -1,
	capacity_after_pct INTEGER NOT NULL DEFAULT -1,
	capacity_delta_pct INTEGER,
	average_current_ma REAL,
	voltage_before_mv INTEGER,
	voltage_after_mv INTEGER,
	suspend_resume_s REAL,
	kernel_residency_s REAL,
	sleep_mode TEXT NOT NULL DEFAULT 'unknown',
	wake_sources TEXT NOT NULL DEFAULT '',
	wake_irq TEXT NOT NULL DEFAULT '',
	fired_irqs TEXT NOT NULL DEFAULT '',
	recorded_at INTEGER NOT NULL DEFAULT 0,
	PRIMARY KEY (device_id, logged_at_text, elapsed_s, capacity_before_pct, capacity_after_pct)
);

CREATE TABLE IF NOT EXISTS ra_games (
	ra_game_id INTEGER PRIMARY KEY,
	console_id INTEGER NOT NULL,
	console_name TEXT NOT NULL DEFAULT '',
	canonical_system TEXT NOT NULL DEFAULT '',
	title TEXT NOT NULL,
	clean_title TEXT NOT NULL,
	is_subset INTEGER NOT NULL DEFAULT 0,
	image_icon TEXT NOT NULL DEFAULT '',
	image_box_art TEXT NOT NULL DEFAULT '',
	max_possible INTEGER NOT NULL DEFAULT 0,
	num_awarded INTEGER NOT NULL DEFAULT 0,
	num_awarded_hardcore INTEGER NOT NULL DEFAULT 0,
	score_achieved INTEGER NOT NULL DEFAULT 0,
	score_achieved_hardcore INTEGER NOT NULL DEFAULT 0,
	possible_score INTEGER NOT NULL DEFAULT 0,
	highest_award_kind TEXT NOT NULL DEFAULT '',
	highest_award_date TEXT NOT NULL DEFAULT '',
	most_recent_awarded_date TEXT NOT NULL DEFAULT '',
	last_played_at TEXT NOT NULL DEFAULT '',
	synced_at INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_sessions_start_desc ON sessions (device_id, start_at DESC);
CREATE INDEX IF NOT EXISTS idx_sessions_start_all ON sessions (start_at DESC);
CREATE INDEX IF NOT EXISTS idx_games_total_time ON games (device_id, total_time_s DESC);
CREATE INDEX IF NOT EXISTS idx_sleep_drain_at ON sleep_drain_events (measured_at DESC);
CREATE INDEX IF NOT EXISTS idx_wake_trace_at ON wake_trace_events (device_id, logged_at DESC, logged_at_text DESC);
CREATE INDEX IF NOT EXISTS idx_ra_games_console_clean ON ra_games (console_id, clean_title);
CREATE INDEX IF NOT EXISTS idx_ra_games_sys_clean ON ra_games (canonical_system, clean_title);
`
	if _, err := s.db.Exec(ddl); err != nil {
		return fmt.Errorf("migrate sqlite schema: %w", err)
	}
	// Backfill columns on pre-v1.2.3 databases without data loss.
	for _, col := range []struct {
		name string
		spec string
	}{
		{"classification", "TEXT NOT NULL DEFAULT 'confirmed_sleep'"},
		{"confidence", "TEXT NOT NULL DEFAULT 'medium'"},
		{"reason", "TEXT NOT NULL DEFAULT ''"},
		{"excluded", "INTEGER NOT NULL DEFAULT 0"},
		{"os_version", "TEXT NOT NULL DEFAULT ''"},
	} {
		if err := s.ensureColumn("sleep_drain_events", col.name, col.spec); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) ensureColumn(table, column, spec string) error {
	rows, err := s.db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return fmt.Errorf("inspect table %s: %w", table, err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var cid int
		var name, colType string
		var notNull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			return err
		}
		if name == column {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if _, err := s.db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, column, spec)); err != nil {
		return fmt.Errorf("add column %s.%s: %w", table, column, err)
	}
	return nil
}

func (s *Store) GetDeviceState(ctx context.Context, deviceID string) (*DeviceState, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT device_id, last_site, last_seen_at, last_uptime_s, last_battery_pct, last_charging,
       last_os_version, last_power_off_sig, last_tracker_total_s,
       pre_sleep_at, pre_sleep_battery_pct, pre_sleep_uptime_s, pre_sleep_tracker_total_s, updated_at
FROM device_state WHERE device_id = ?`, deviceID)

	var st DeviceState
	var lastBat, lastChg, preBat sql.NullInt64
	err := row.Scan(
		&st.DeviceID, &st.LastSite, &st.LastSeenAt, &st.LastUptimeS, &lastBat, &lastChg,
		&st.LastOSVersion, &st.LastPowerOffSig, &st.LastTrackerTotalS,
		&st.PreSleepAt, &preBat, &st.PreSleepUptimeS, &st.PreSleepTrackerTotalS, &st.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	st.LastBatteryPct = nullIntPtr(lastBat)
	st.LastCharging = nullIntPtr(lastChg)
	st.PreSleepBatteryPct = nullIntPtr(preBat)
	return &st, nil
}

func (s *Store) SaveDeviceState(ctx context.Context, st DeviceState) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO device_state (
	device_id, last_site, last_seen_at, last_uptime_s, last_battery_pct, last_charging,
	last_os_version, last_power_off_sig, last_tracker_total_s,
	pre_sleep_at, pre_sleep_battery_pct, pre_sleep_uptime_s, pre_sleep_tracker_total_s, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(device_id) DO UPDATE SET
	last_site = excluded.last_site,
	last_seen_at = excluded.last_seen_at,
	last_uptime_s = excluded.last_uptime_s,
	last_battery_pct = excluded.last_battery_pct,
	last_charging = excluded.last_charging,
	last_os_version = excluded.last_os_version,
	last_power_off_sig = excluded.last_power_off_sig,
	last_tracker_total_s = excluded.last_tracker_total_s,
	pre_sleep_at = excluded.pre_sleep_at,
	pre_sleep_battery_pct = excluded.pre_sleep_battery_pct,
	pre_sleep_uptime_s = excluded.pre_sleep_uptime_s,
	pre_sleep_tracker_total_s = excluded.pre_sleep_tracker_total_s,
	updated_at = excluded.updated_at`,
		st.DeviceID, st.LastSite, st.LastSeenAt, st.LastUptimeS, intPtrSQL(st.LastBatteryPct), intPtrSQL(st.LastCharging),
		st.LastOSVersion, st.LastPowerOffSig, st.LastTrackerTotalS,
		st.PreSleepAt, intPtrSQL(st.PreSleepBatteryPct), st.PreSleepUptimeS, st.PreSleepTrackerTotalS, st.UpdatedAt,
	)
	return err
}

func (s *Store) GetActiveSession(ctx context.Context, deviceID string) (*ActiveSession, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT device_id, live_key, game_name, system, core, process, site,
       started_at, last_seen_at, battery_start, battery_last, charging_seen
FROM active_sessions WHERE device_id = ?`, deviceID)

	var a ActiveSession
	var batStart, batLast sql.NullInt64
	var chg int
	err := row.Scan(
		&a.DeviceID, &a.LiveKey, &a.GameName, &a.System, &a.Core, &a.Process, &a.Site,
		&a.StartedAt, &a.LastSeenAt, &batStart, &batLast, &chg,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	a.BatteryStart = nullIntPtr(batStart)
	a.BatteryLast = nullIntPtr(batLast)
	a.ChargingSeen = chg != 0
	return &a, nil
}

func (s *Store) SaveActiveSession(ctx context.Context, a ActiveSession) error {
	chg := 0
	if a.ChargingSeen {
		chg = 1
	}
	_, err := s.db.ExecContext(ctx, `
INSERT INTO active_sessions (
	device_id, live_key, game_name, system, core, process, site,
	started_at, last_seen_at, battery_start, battery_last, charging_seen
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(device_id) DO UPDATE SET
	live_key = excluded.live_key,
	game_name = excluded.game_name,
	system = excluded.system,
	core = excluded.core,
	process = excluded.process,
	site = excluded.site,
	started_at = excluded.started_at,
	last_seen_at = excluded.last_seen_at,
	battery_start = excluded.battery_start,
	battery_last = excluded.battery_last,
	charging_seen = excluded.charging_seen`,
		a.DeviceID, a.LiveKey, a.GameName, a.System, a.Core, a.Process, a.Site,
		a.StartedAt, a.LastSeenAt, intPtrSQL(a.BatteryStart), intPtrSQL(a.BatteryLast), chg,
	)
	return err
}

func (s *Store) DeleteActiveSession(ctx context.Context, deviceID string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM active_sessions WHERE device_id = ?`, deviceID)
	return err
}

func (s *Store) UpsertGame(ctx context.Context, g model.GameRecord) error {
	_, err := s.db.ExecContext(ctx, `
INSERT INTO games (
	device_id, game_key, name, system, path, launches, total_time_s,
	first_played_at, last_played_at, last_session_s, longest_session_s,
	last_core, last_runtime, last_mode, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(device_id, game_key) DO UPDATE SET
	name = excluded.name,
	system = excluded.system,
	path = excluded.path,
	launches = excluded.launches,
	total_time_s = excluded.total_time_s,
	first_played_at = excluded.first_played_at,
	last_played_at = excluded.last_played_at,
	last_session_s = excluded.last_session_s,
	longest_session_s = excluded.longest_session_s,
	last_core = excluded.last_core,
	last_runtime = excluded.last_runtime,
	last_mode = excluded.last_mode,
	updated_at = excluded.updated_at`,
		g.DeviceID, g.GameKey, g.Name, g.System, g.Path, g.Launches, g.TotalTimeS,
		g.FirstPlayedAt, g.LastPlayedAt, g.LastSessionS, g.LongestSessS,
		g.LastCore, g.LastRuntime, g.LastMode, g.UpdatedAt,
	)
	return err
}

// InsertSessionIfNew persists a session idempotently using natural key (device_id, game_key, start_at).
// Returns true if a new row was inserted.
func (s *Store) InsertSessionIfNew(ctx context.Context, rec model.SessionRecord) (bool, error) {
	approx := 0
	if rec.Approximate {
		approx = 1
	}
	res, err := s.db.ExecContext(ctx, `
INSERT OR IGNORE INTO sessions (
	device_id, game_key, start_at, game_name, system, end_at, length_s,
	core, runtime, mode, site, battery_delta, temperature_c, governor,
	suspends, ended, exit_code, origin, approximate, recorded_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rec.DeviceID, rec.GameKey, rec.StartAt, rec.GameName, rec.System, rec.EndAt, rec.LengthS,
		rec.Core, rec.Runtime, rec.Mode, rec.Site, intPtrSQL(rec.BatteryDelta), floatPtrSQL(rec.TemperatureC), rec.Governor,
		rec.Suspends, rec.Ended, intPtrSQL(rec.ExitCode), rec.Origin, approx, rec.RecordedAt,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (s *Store) ListGames(ctx context.Context, deviceID string, limit int) ([]model.GameRecord, error) {
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	var rows *sql.Rows
	var err error
	if deviceID != "" {
		rows, err = s.db.QueryContext(ctx, `
SELECT device_id, game_key, name, system, path, launches, total_time_s,
       first_played_at, last_played_at, last_session_s, longest_session_s,
       last_core, last_runtime, last_mode, updated_at
FROM games WHERE device_id = ? ORDER BY total_time_s DESC, last_played_at DESC LIMIT ?`, deviceID, limit)
	} else {
		rows, err = s.db.QueryContext(ctx, `
SELECT device_id, game_key, name, system, path, launches, total_time_s,
       first_played_at, last_played_at, last_session_s, longest_session_s,
       last_core, last_runtime, last_mode, updated_at
FROM games ORDER BY total_time_s DESC, last_played_at DESC LIMIT ?`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]model.GameRecord, 0)
	for rows.Next() {
		var g model.GameRecord
		if err := rows.Scan(
			&g.DeviceID, &g.GameKey, &g.Name, &g.System, &g.Path, &g.Launches, &g.TotalTimeS,
			&g.FirstPlayedAt, &g.LastPlayedAt, &g.LastSessionS, &g.LongestSessS,
			&g.LastCore, &g.LastRuntime, &g.LastMode, &g.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.AttachGameAchievements(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) ListSessions(ctx context.Context, deviceID string, limit int) ([]model.SessionRecord, error) {
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	var rows *sql.Rows
	var err error
	if deviceID != "" {
		rows, err = s.db.QueryContext(ctx, `
SELECT device_id, game_key, start_at, game_name, system, end_at, length_s,
       core, runtime, mode, site, battery_delta, temperature_c, governor,
       suspends, ended, exit_code, origin, approximate, recorded_at
FROM sessions WHERE device_id = ? ORDER BY start_at DESC LIMIT ?`, deviceID, limit)
	} else {
		rows, err = s.db.QueryContext(ctx, `
SELECT device_id, game_key, start_at, game_name, system, end_at, length_s,
       core, runtime, mode, site, battery_delta, temperature_c, governor,
       suspends, ended, exit_code, origin, approximate, recorded_at
FROM sessions ORDER BY start_at DESC LIMIT ?`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]model.SessionRecord, 0)
	for rows.Next() {
		var r model.SessionRecord
		var bat, exitCode sql.NullInt64
		var temp sql.NullFloat64
		var approx int
		if err := rows.Scan(
			&r.DeviceID, &r.GameKey, &r.StartAt, &r.GameName, &r.System, &r.EndAt, &r.LengthS,
			&r.Core, &r.Runtime, &r.Mode, &r.Site, &bat, &temp, &r.Governor,
			&r.Suspends, &r.Ended, &exitCode, &r.Origin, &approx, &r.RecordedAt,
		); err != nil {
			return nil, err
		}
		r.BatteryDelta = nullIntPtr(bat)
		r.TemperatureC = nullFloatPtr(temp)
		r.ExitCode = nullIntPtr(exitCode)
		r.Approximate = approx != 0
		out = append(out, r)
	}
	return out, rows.Err()
}

// WrappedFilter scopes a Wrapped query by optional device and [From, To) Unix timestamp range.
type WrappedFilter struct {
	DeviceID string
	Period   string
	From     int64
	To       int64
}

func (s *Store) InsertSleepDrain(ctx context.Context, r model.SleepDrainRecord) error {
	classification := r.Classification
	if classification == "" {
		if r.Excluded {
			classification = model.SleepClassOfflineUnknown
		} else {
			classification = model.SleepClassConfirmed
		}
	}
	confidence := r.Confidence
	if confidence == "" && !r.Excluded {
		confidence = model.SleepConfidenceMedium
	}
	excl := 0
	if r.Excluded {
		excl = 1
	}
	_, err := s.db.ExecContext(ctx, `
INSERT OR IGNORE INTO sleep_drain_events (
	device_id, measured_at, site, sleep_duration_s,
	battery_before_pct, battery_after_pct, drain_pct, drain_rate_pct_per_h,
	classification, confidence, reason, excluded, os_version
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.DeviceID, r.MeasuredAt, r.Site, r.SleepDurationS,
		r.BatteryBeforePct, r.BatteryAfterPct, r.DrainPct, r.DrainRatePctPerH,
		classification, confidence, r.Reason, excl, r.OSVersion,
	)
	return err
}

// wakeCapPK maps a nullable capacity percent to the -1 primary-key sentinel
// used by wake_trace_events so Go and SQLite ON CONFLICT matching stay exact
// even when capacity is unknown (avoiding distinct NULL keys).
func wakeCapPK(p *int) int {
	if p == nil {
		return -1
	}
	return *p
}

// wakeCapPtr maps a stored capacity percent back to a nullable pointer,
// treating the -1 sentinel as unknown.
func wakeCapPtr(v sql.NullInt64) *int {
	if !v.Valid || v.Int64 == -1 {
		return nil
	}
	i := int(v.Int64)
	return &i
}

// wakeMedian returns the median of a sorted float slice rounded to 2 decimals.
func wakeMedian(sorted []float64) float64 {
	mid := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return math.Round(sorted[mid]*100) / 100
	}
	return math.Round((sorted[mid-1]+sorted[mid])/2.0*100) / 100
}

// UpsertWakeTrace stores a parsed wake.trace record. Wake/irq details and site
// are backfilled only when the stored row has them empty. Returns true when a
// new row was inserted. Atomicity comes from the engine serializing per-device
// ingest (dr.mu) plus the PRIMARY KEY conflict handling in SQLite itself, not
// from the single-connection pool; the existence pre-check only feeds the
// returned "is new" flag.
func (s *Store) UpsertWakeTrace(ctx context.Context, r model.WakeTraceRecord) (bool, error) {
	if r.SleepMode == "" {
		r.SleepMode = model.SleepModeUnknown
	}
	capBefore, capAfter := wakeCapPK(r.CapacityBeforePct), wakeCapPK(r.CapacityAfterPct)
	fired := strings.Join(r.FiredIRQs, " ")
	site := r.Site

	var existing int
	scanErr := s.db.QueryRowContext(ctx, `
SELECT 1 FROM wake_trace_events
WHERE device_id = ? AND logged_at_text = ? AND elapsed_s = ? AND capacity_before_pct = ? AND capacity_after_pct = ?`,
		r.DeviceID, r.LoggedAtText, r.ElapsedS, capBefore, capAfter).Scan(&existing)
	if scanErr != nil && !errors.Is(scanErr, sql.ErrNoRows) {
		return false, scanErr
	}
	isNew := errors.Is(scanErr, sql.ErrNoRows)

	_, err := s.db.ExecContext(ctx, `
INSERT INTO wake_trace_events (
	device_id, site, logged_at, logged_at_text, elapsed_s,
	capacity_before_pct, capacity_after_pct, capacity_delta_pct,
	average_current_ma, voltage_before_mv, voltage_after_mv,
	suspend_resume_s, kernel_residency_s, sleep_mode,
	wake_sources, wake_irq, fired_irqs, recorded_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(device_id, logged_at_text, elapsed_s, capacity_before_pct, capacity_after_pct) DO UPDATE SET
	wake_sources = CASE WHEN wake_trace_events.wake_sources = '' AND excluded.wake_sources <> '' THEN excluded.wake_sources ELSE wake_trace_events.wake_sources END,
	wake_irq = CASE WHEN wake_trace_events.wake_irq = '' AND excluded.wake_irq <> '' THEN excluded.wake_irq ELSE wake_trace_events.wake_irq END,
	fired_irqs = CASE WHEN wake_trace_events.fired_irqs = '' AND excluded.fired_irqs <> '' THEN excluded.fired_irqs ELSE wake_trace_events.fired_irqs END,
	site = CASE WHEN wake_trace_events.site = '' AND excluded.site <> '' THEN excluded.site ELSE wake_trace_events.site END
WHERE (wake_trace_events.wake_sources = '' AND excluded.wake_sources <> '')
   OR (wake_trace_events.wake_irq = '' AND excluded.wake_irq <> '')
   OR (wake_trace_events.fired_irqs = '' AND excluded.fired_irqs <> '')
   OR (wake_trace_events.site = '' AND excluded.site <> '')`,
		r.DeviceID, site, r.LoggedAt, r.LoggedAtText, r.ElapsedS,
		capBefore, capAfter, intPtrSQL(r.CapacityDeltaPct),
		floatPtrSQL(r.AverageCurrentMA), intPtrSQL(r.VoltageBeforeMV), intPtrSQL(r.VoltageAfterMV),
		floatPtrSQL(r.SuspendResumeS), floatPtrSQL(r.KernelResidencyS),
		r.SleepMode, r.WakeSources, r.WakeIRQ, fired, r.RecordedAt,
	)
	if err != nil {
		return isNew, err
	}
	return isNew, nil
}

// LatestWakeTrace returns the most recent wake trace record for a device,
// or nil when the device has none.
func (s *Store) LatestWakeTrace(ctx context.Context, deviceID string) (*model.WakeTraceRecord, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT device_id, site, logged_at, logged_at_text, elapsed_s,
       capacity_before_pct, capacity_after_pct, capacity_delta_pct,
       average_current_ma, voltage_before_mv, voltage_after_mv,
       suspend_resume_s, kernel_residency_s, sleep_mode,
       wake_sources, wake_irq, fired_irqs, recorded_at
FROM wake_trace_events
WHERE device_id = ?
ORDER BY logged_at DESC, logged_at_text DESC
LIMIT 1`, deviceID)

	var r model.WakeTraceRecord
	var capBefore, capAfter, capDelta, voltBefore, voltAfter sql.NullInt64
	var currentMA, suspendResume, kernelResidency sql.NullFloat64
	var fired string
	if err := row.Scan(
		&r.DeviceID, &r.Site, &r.LoggedAt, &r.LoggedAtText, &r.ElapsedS,
		&capBefore, &capAfter, &capDelta, &currentMA, &voltBefore, &voltAfter,
		&suspendResume, &kernelResidency, &r.SleepMode,
		&r.WakeSources, &r.WakeIRQ, &fired, &r.RecordedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	r.CapacityBeforePct = wakeCapPtr(capBefore)
	r.CapacityAfterPct = wakeCapPtr(capAfter)
	r.CapacityDeltaPct = nullIntPtr(capDelta)
	r.AverageCurrentMA = nullFloatPtr(currentMA)
	r.VoltageBeforeMV = nullIntPtr(voltBefore)
	r.VoltageAfterMV = nullIntPtr(voltAfter)
	r.SuspendResumeS = nullFloatPtr(suspendResume)
	r.KernelResidencyS = nullFloatPtr(kernelResidency)
	r.FiredIRQs = strings.Fields(fired)
	return &r, nil
}

// SleepWakes returns the fields needed to correlate S3 events with one
// observation gap. Upserts preserve the first server receipt time.
func (s *Store) SleepWakes(ctx context.Context, deviceID string, since, until int64, limit int) ([]model.WakeTraceRecord, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT logged_at, elapsed_s, kernel_residency_s, capacity_before_pct, capacity_after_pct
FROM wake_trace_events
WHERE device_id = ? AND sleep_mode = ? AND recorded_at >= ? AND recorded_at < ?
LIMIT ?`, deviceID, model.SleepModeKernelS3, since, until, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var records []model.WakeTraceRecord
	for rows.Next() {
		var r model.WakeTraceRecord
		var before, after sql.NullInt64
		if err := rows.Scan(&r.LoggedAt, &r.ElapsedS, &r.KernelResidencyS, &before, &after); err != nil {
			return nil, err
		}
		r.CapacityBeforePct, r.CapacityAfterPct = wakeCapPtr(before), wakeCapPtr(after)
		records = append(records, r)
	}
	return records, rows.Err()
}

// BatteryLab aggregates recent valid sleep intervals (last 7 nights) and excluded offline intervals.
func (s *Store) BatteryLab(ctx context.Context, deviceID string) (*model.BatteryLabSummary, error) {
	out := &model.BatteryLabSummary{
		GeneratedAt:       time.Now().UTC().Unix(),
		DeviceID:          deviceID,
		Last7Nights:       make([]model.SleepDrainRecord, 0),
		ExcludedIntervals: make([]model.SleepDrainRecord, 0),
		WakeEvents:        make([]model.WakeTraceRecord, 0),
	}

	validRows, err := s.db.QueryContext(ctx, `
SELECT device_id, measured_at, site, sleep_duration_s,
       battery_before_pct, battery_after_pct, drain_pct, drain_rate_pct_per_h,
       classification, confidence, reason, excluded, os_version
FROM sleep_drain_events
WHERE (? = '' OR device_id = ?) AND excluded = 0
ORDER BY measured_at DESC
LIMIT 7`, deviceID, deviceID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = validRows.Close() }()

	var rates []float64
	for validRows.Next() {
		var r model.SleepDrainRecord
		var excl int
		if err := validRows.Scan(
			&r.DeviceID, &r.MeasuredAt, &r.Site, &r.SleepDurationS,
			&r.BatteryBeforePct, &r.BatteryAfterPct, &r.DrainPct, &r.DrainRatePctPerH,
			&r.Classification, &r.Confidence, &r.Reason, &excl, &r.OSVersion,
		); err != nil {
			return nil, err
		}
		r.Excluded = excl != 0
		out.Last7Nights = append(out.Last7Nights, r)
		out.TotalValidSleepS += r.SleepDurationS
		rates = append(rates, r.DrainRatePctPerH)

		cp := r
		if out.BestNight == nil || r.DrainRatePctPerH < out.BestNight.DrainRatePctPerH {
			out.BestNight = &cp
		}
		cpWorst := r
		if out.WorstNight == nil || r.DrainRatePctPerH > out.WorstNight.DrainRatePctPerH {
			out.WorstNight = &cpWorst
		}
	}
	if err := validRows.Err(); err != nil {
		return nil, err
	}

	out.ValidSamples = len(out.Last7Nights)
	if len(rates) > 0 {
		sort.Float64s(rates)
		var med float64
		mid := len(rates) / 2
		if len(rates)%2 == 1 {
			med = rates[mid]
		} else {
			med = (rates[mid-1] + rates[mid]) / 2.0
		}
		med = math.Round(med*100) / 100
		out.MedianSleepDrainPctPerH = &med
	}

	exclRows, err := s.db.QueryContext(ctx, `
SELECT device_id, measured_at, site, sleep_duration_s,
       battery_before_pct, battery_after_pct, drain_pct, drain_rate_pct_per_h,
       classification, confidence, reason, excluded, os_version
FROM sleep_drain_events
WHERE (? = '' OR device_id = ?) AND excluded = 1
ORDER BY measured_at DESC
LIMIT 15`, deviceID, deviceID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = exclRows.Close() }()

	for exclRows.Next() {
		var r model.SleepDrainRecord
		var excl int
		if err := exclRows.Scan(
			&r.DeviceID, &r.MeasuredAt, &r.Site, &r.SleepDurationS,
			&r.BatteryBeforePct, &r.BatteryAfterPct, &r.DrainPct, &r.DrainRatePctPerH,
			&r.Classification, &r.Confidence, &r.Reason, &excl, &r.OSVersion,
		); err != nil {
			return nil, err
		}
		r.Excluded = excl != 0
		out.ExcludedIntervals = append(out.ExcludedIntervals, r)
	}
	if err := exclRows.Err(); err != nil {
		return nil, err
	}

	wakeRows, err := s.db.QueryContext(ctx, `
SELECT device_id, site, logged_at, logged_at_text, elapsed_s,
       capacity_before_pct, capacity_after_pct, capacity_delta_pct,
       average_current_ma, voltage_before_mv, voltage_after_mv,
       suspend_resume_s, kernel_residency_s, sleep_mode,
       wake_sources, wake_irq, fired_irqs, recorded_at
FROM wake_trace_events
WHERE (? = '' OR device_id = ?)
ORDER BY logged_at DESC, logged_at_text DESC
LIMIT 20`, deviceID, deviceID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = wakeRows.Close() }()

	var wakeCurrents []float64
	for wakeRows.Next() {
		var r model.WakeTraceRecord
		var capBefore, capAfter, capDelta, voltBefore, voltAfter sql.NullInt64
		var currentMA, suspendResume, kernelResidency sql.NullFloat64
		var fired string
		if err := wakeRows.Scan(
			&r.DeviceID, &r.Site, &r.LoggedAt, &r.LoggedAtText, &r.ElapsedS,
			&capBefore, &capAfter, &capDelta, &currentMA, &voltBefore, &voltAfter,
			&suspendResume, &kernelResidency, &r.SleepMode,
			&r.WakeSources, &r.WakeIRQ, &fired, &r.RecordedAt,
		); err != nil {
			return nil, err
		}
		r.CapacityBeforePct = wakeCapPtr(capBefore)
		r.CapacityAfterPct = wakeCapPtr(capAfter)
		r.CapacityDeltaPct = nullIntPtr(capDelta)
		r.AverageCurrentMA = nullFloatPtr(currentMA)
		r.VoltageBeforeMV = nullIntPtr(voltBefore)
		r.VoltageAfterMV = nullIntPtr(voltAfter)
		r.SuspendResumeS = nullFloatPtr(suspendResume)
		r.KernelResidencyS = nullFloatPtr(kernelResidency)
		r.FiredIRQs = strings.Fields(fired)
		// Median wake current counts only meaningful userspace draw: kernel S3
		// rows quantize to 0uA and sub-minute intervals average poorly.
		if r.SleepMode == model.SleepModeUserspace && r.ElapsedS >= 60 && r.AverageCurrentMA != nil && *r.AverageCurrentMA > 0 {
			wakeCurrents = append(wakeCurrents, *r.AverageCurrentMA)
		}
		out.WakeEvents = append(out.WakeEvents, r)
	}
	if err := wakeRows.Err(); err != nil {
		return nil, err
	}

	// Session totals reflect ALL stored wake rows for the device, not just the
	// latest 20 shown in the UI table above.
	modeRows, err := s.db.QueryContext(ctx, `
SELECT sleep_mode, COUNT(*) FROM wake_trace_events
WHERE (? = '' OR device_id = ?) GROUP BY sleep_mode`, deviceID, deviceID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = modeRows.Close() }()
	for modeRows.Next() {
		var mode string
		var n int
		if err := modeRows.Scan(&mode, &n); err != nil {
			return nil, err
		}
		switch mode {
		case model.SleepModeKernelS3:
			out.KernelS3Sessions += n
		case model.SleepModeUserspace:
			out.UserspaceSessions += n
		}
	}
	if err := modeRows.Err(); err != nil {
		return nil, err
	}
	if len(wakeCurrents) > 0 {
		sort.Float64s(wakeCurrents)
		med := wakeMedian(wakeCurrents)
		out.MedianWakeCurrentMA = &med
	}

	return out, nil
}

func (s *Store) Wrapped(ctx context.Context, deviceID string) (*model.WrappedSummary, error) {
	return s.WrappedFiltered(ctx, WrappedFilter{DeviceID: deviceID, Period: "all"})
}

func (s *Store) WrappedFiltered(ctx context.Context, f WrappedFilter) (*model.WrappedSummary, error) {
	period := f.Period
	if period == "" {
		period = "all"
	}
	filtered := f.From > 0 || f.To > 0

	out := &model.WrappedSummary{
		GeneratedAt:        time.Now().UTC().Unix(),
		DeviceID:           f.DeviceID,
		Period:             period,
		From:               f.From,
		To:                 f.To,
		SessionHistoryOnly: filtered,
		BySystem:           make([]model.BreakdownItem, 0),
		ByCore:             make([]model.BreakdownItem, 0),
		ByRuntime:          make([]model.BreakdownItem, 0),
		BySite:             make([]model.BreakdownItem, 0),
		TopGames:           make([]model.GameRecord, 0),
		RecentSessions:     make([]model.SessionRecord, 0),
	}

	var sessCount int
	var sessLongest int64
	var sessSuspends int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*), COALESCE(MAX(length_s), 0), COALESCE(SUM(suspends), 0)
		 FROM sessions
		 WHERE (? = '' OR device_id = ?) AND (? = 0 OR start_at >= ?) AND (? = 0 OR start_at < ?)`,
		f.DeviceID, f.DeviceID, f.From, f.From, f.To, f.To,
	).Scan(&sessCount, &sessLongest, &sessSuspends); err != nil {
		return nil, err
	}
	out.SessionCount = sessCount
	out.LongestSessionS = sessLongest
	out.TotalSuspends = sessSuspends

	var err error
	if !filtered {
		var gameLongest int64
		if err := s.db.QueryRowContext(ctx,
			`SELECT COUNT(*), COALESCE(SUM(launches),0), COALESCE(SUM(total_time_s),0), COALESCE(MAX(longest_session_s),0)
			 FROM games
			 WHERE (? = '' OR device_id = ?)`,
			f.DeviceID, f.DeviceID,
		).Scan(&out.TotalTitles, &out.TotalLaunches, &out.TotalPlaytimeS, &gameLongest); err != nil {
			return nil, err
		}
		if gameLongest > out.LongestSessionS {
			out.LongestSessionS = gameLongest
		}
		if out.BySystem, err = s.breakdown(ctx, "system", f.DeviceID); err != nil {
			return nil, err
		}
		if out.ByCore, err = s.breakdown(ctx, "last_core", f.DeviceID); err != nil {
			return nil, err
		}
		if out.ByRuntime, err = s.breakdown(ctx, "last_runtime", f.DeviceID); err != nil {
			return nil, err
		}
		if out.TopGames, err = s.ListGames(ctx, f.DeviceID, 25); err != nil {
			return nil, err
		}
	} else {
		if err := s.db.QueryRowContext(ctx,
			`SELECT COUNT(DISTINCT game_key), COUNT(*), COALESCE(SUM(length_s), 0)
			 FROM sessions
			 WHERE (? = '' OR device_id = ?) AND (? = 0 OR start_at >= ?) AND (? = 0 OR start_at < ?)`,
			f.DeviceID, f.DeviceID, f.From, f.From, f.To, f.To,
		).Scan(&out.TotalTitles, &out.TotalLaunches, &out.TotalPlaytimeS); err != nil {
			return nil, err
		}
		if out.BySystem, err = s.sessionBreakdown(ctx, "system", f); err != nil {
			return nil, err
		}
		if out.ByCore, err = s.sessionBreakdown(ctx, "core", f); err != nil {
			return nil, err
		}
		if out.ByRuntime, err = s.sessionBreakdown(ctx, "runtime", f); err != nil {
			return nil, err
		}
		if out.TopGames, err = s.topGamesFromSessions(ctx, f, 25); err != nil {
			return nil, err
		}
	}

	if out.BySite, err = s.sessionBreakdown(ctx, "site", f); err != nil {
		return nil, err
	}
	for _, b := range out.BySite {
		if b.Name != "" && b.Name != "unknown" {
			out.FavoriteSite = b.Name
			break
		}
	}

	if out.RecentSessions, err = s.listSessionsFiltered(ctx, f, 50); err != nil {
		return nil, err
	}

	var drainSamples int
	var avgDrain sql.NullFloat64
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*), AVG(drain_rate_pct_per_h)
		 FROM sleep_drain_events
		 WHERE excluded = 0 AND (? = '' OR device_id = ?) AND (? = 0 OR measured_at >= ?) AND (? = 0 OR measured_at < ?)`,
		f.DeviceID, f.DeviceID, f.From, f.From, f.To, f.To,
	).Scan(&drainSamples, &avgDrain); err != nil {
		return nil, err
	}
	out.SleepDrainSamples = drainSamples
	if avgDrain.Valid && drainSamples > 0 {
		v := float64(int64(avgDrain.Float64*100+0.5)) / 100
		out.AvgSleepDrainPctPerH = &v
	}

	if err := s.attachWrappedAchievements(ctx, f, filtered, out); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) sessionBreakdown(ctx context.Context, col string, f WrappedFilter) ([]model.BreakdownItem, error) {
	var q string
	switch col {
	case "system":
		q = `
SELECT COALESCE(NULLIF(system, ''), 'unknown') AS grp,
       COALESCE(SUM(length_s), 0),
       COUNT(*),
       COUNT(DISTINCT game_key)
FROM sessions
WHERE (? = '' OR device_id = ?) AND (? = 0 OR start_at >= ?) AND (? = 0 OR start_at < ?)
GROUP BY grp
ORDER BY SUM(length_s) DESC, grp ASC`
	case "core":
		q = `
SELECT COALESCE(NULLIF(core, ''), 'unknown') AS grp,
       COALESCE(SUM(length_s), 0),
       COUNT(*),
       COUNT(DISTINCT game_key)
FROM sessions
WHERE (? = '' OR device_id = ?) AND (? = 0 OR start_at >= ?) AND (? = 0 OR start_at < ?)
GROUP BY grp
ORDER BY SUM(length_s) DESC, grp ASC`
	case "runtime":
		q = `
SELECT COALESCE(NULLIF(runtime, ''), 'unknown') AS grp,
       COALESCE(SUM(length_s), 0),
       COUNT(*),
       COUNT(DISTINCT game_key)
FROM sessions
WHERE (? = '' OR device_id = ?) AND (? = 0 OR start_at >= ?) AND (? = 0 OR start_at < ?)
GROUP BY grp
ORDER BY SUM(length_s) DESC, grp ASC`
	case "site":
		q = `
SELECT COALESCE(NULLIF(site, ''), 'unknown') AS grp,
       COALESCE(SUM(length_s), 0),
       COUNT(*),
       COUNT(DISTINCT game_key)
FROM sessions
WHERE (? = '' OR device_id = ?) AND (? = 0 OR start_at >= ?) AND (? = 0 OR start_at < ?)
GROUP BY grp
ORDER BY SUM(length_s) DESC, grp ASC`
	default:
		return nil, fmt.Errorf("unsupported session breakdown column %q", col)
	}

	rows, err := s.db.QueryContext(ctx, q, f.DeviceID, f.DeviceID, f.From, f.From, f.To, f.To)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]model.BreakdownItem, 0)
	for rows.Next() {
		var item model.BreakdownItem
		if err := rows.Scan(&item.Name, &item.TimeS, &item.Launches, &item.Titles); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) topGamesFromSessions(ctx context.Context, f WrappedFilter, limit int) ([]model.GameRecord, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT device_id, game_key, MAX(game_name), MAX(system), COUNT(*),
       COALESCE(SUM(length_s), 0), MIN(start_at), MAX(end_at),
       MAX(length_s), MAX(core), MAX(runtime), MAX(mode), MAX(recorded_at)
FROM sessions
WHERE (? = '' OR device_id = ?) AND (? = 0 OR start_at >= ?) AND (? = 0 OR start_at < ?)
GROUP BY device_id, game_key
ORDER BY SUM(length_s) DESC, MAX(end_at) DESC
LIMIT ?`, f.DeviceID, f.DeviceID, f.From, f.From, f.To, f.To, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]model.GameRecord, 0)
	for rows.Next() {
		var g model.GameRecord
		if err := rows.Scan(
			&g.DeviceID, &g.GameKey, &g.Name, &g.System, &g.Launches,
			&g.TotalTimeS, &g.FirstPlayedAt, &g.LastPlayedAt,
			&g.LongestSessS, &g.LastCore, &g.LastRuntime, &g.LastMode, &g.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s *Store) listSessionsFiltered(ctx context.Context, f WrappedFilter, limit int) ([]model.SessionRecord, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT device_id, game_key, game_name, system, start_at, end_at, length_s,
       core, runtime, mode, site, battery_delta, temperature_c, governor,
       suspends, ended, exit_code, origin, approximate, recorded_at
FROM sessions
WHERE (? = '' OR device_id = ?) AND (? = 0 OR start_at >= ?) AND (? = 0 OR start_at < ?)
ORDER BY start_at DESC
LIMIT ?`, f.DeviceID, f.DeviceID, f.From, f.From, f.To, f.To, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]model.SessionRecord, 0)
	for rows.Next() {
		var r model.SessionRecord
		var bat, exitCode sql.NullInt64
		var temp sql.NullFloat64
		var approx int
		if err := rows.Scan(
			&r.DeviceID, &r.GameKey, &r.GameName, &r.System, &r.StartAt, &r.EndAt, &r.LengthS,
			&r.Core, &r.Runtime, &r.Mode, &r.Site, &bat, &temp, &r.Governor,
			&r.Suspends, &r.Ended, &exitCode, &r.Origin, &approx, &r.RecordedAt,
		); err != nil {
			return nil, err
		}
		r.BatteryDelta = nullIntPtr(bat)
		r.TemperatureC = nullFloatPtr(temp)
		r.ExitCode = nullIntPtr(exitCode)
		r.Approximate = approx != 0
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) breakdown(ctx context.Context, col, deviceID string) ([]model.BreakdownItem, error) {
	var q string
	switch col {
	case "system":
		q = `
SELECT COALESCE(NULLIF(system, ''), 'unknown') AS grp,
       COALESCE(SUM(total_time_s), 0),
       COALESCE(SUM(launches), 0),
       COUNT(*)
FROM games
WHERE (? = '' OR device_id = ?)
GROUP BY grp
ORDER BY SUM(total_time_s) DESC, grp ASC`
	case "last_core":
		q = `
SELECT COALESCE(NULLIF(last_core, ''), 'unknown') AS grp,
       COALESCE(SUM(total_time_s), 0),
       COALESCE(SUM(launches), 0),
       COUNT(*)
FROM games
WHERE (? = '' OR device_id = ?)
GROUP BY grp
ORDER BY SUM(total_time_s) DESC, grp ASC`
	case "last_runtime":
		q = `
SELECT COALESCE(NULLIF(last_runtime, ''), 'unknown') AS grp,
       COALESCE(SUM(total_time_s), 0),
       COALESCE(SUM(launches), 0),
       COUNT(*)
FROM games
WHERE (? = '' OR device_id = ?)
GROUP BY grp
ORDER BY SUM(total_time_s) DESC, grp ASC`
	default:
		return nil, fmt.Errorf("unsupported breakdown column %q", col)
	}

	rows, err := s.db.QueryContext(ctx, q, deviceID, deviceID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]model.BreakdownItem, 0)
	for rows.Next() {
		var item model.BreakdownItem
		if err := rows.Scan(&item.Name, &item.TimeS, &item.Launches, &item.Titles); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) PlaytimeAggregates(ctx context.Context, deviceID string) (bySystem map[string]int64, byCore map[string]int64, err error) {
	bySystem = make(map[string]int64)
	byCore = make(map[string]int64)
	sysItems, err := s.breakdown(ctx, "system", deviceID)
	if err != nil {
		return nil, nil, err
	}
	for _, it := range sysItems {
		bySystem[it.Name] = it.TimeS
	}
	coreItems, err := s.breakdown(ctx, "last_core", deviceID)
	if err != nil {
		return nil, nil, err
	}
	for _, it := range coreItems {
		byCore[it.Name] = it.TimeS
	}
	return bySystem, byCore, nil
}

func intPtrSQL(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}

func floatPtrSQL(p *float64) any {
	if p == nil {
		return nil
	}
	return *p
}

func nullIntPtr(v sql.NullInt64) *int {
	if !v.Valid {
		return nil
	}
	i := int(v.Int64)
	return &i
}

func nullFloatPtr(v sql.NullFloat64) *float64 {
	if !v.Valid {
		return nil
	}
	f := v.Float64
	return &f
}
