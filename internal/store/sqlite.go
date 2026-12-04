package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/ncruces/go-sqlite3/driver"

	"github.com/websanya/muos-observer/internal/model"
)

type DeviceState struct {
	DeviceID               string
	LastSite               string
	LastSeenAt             int64
	LastUptimeS            int64
	LastBatteryPct         *int
	LastCharging           *int
	LastOSVersion          string
	LastPowerOffSig        string
	LastTrackerTotalS      int64
	PreSleepAt             int64
	PreSleepBatteryPct     *int
	PreSleepUptimeS        int64
	PreSleepTrackerTotalS  int64
	UpdatedAt              int64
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

CREATE INDEX IF NOT EXISTS idx_sessions_start_desc ON sessions (device_id, start_at DESC);
CREATE INDEX IF NOT EXISTS idx_games_total_time ON games (device_id, total_time_s DESC);
`
	if _, err := s.db.Exec(ddl); err != nil {
		return fmt.Errorf("migrate sqlite schema: %w", err)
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
	defer rows.Close()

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
	return out, rows.Err()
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
	defer rows.Close()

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

func (s *Store) Wrapped(ctx context.Context, deviceID string) (*model.WrappedSummary, error) {
	out := &model.WrappedSummary{
		GeneratedAt: time.Now().UTC().Unix(),
		DeviceID:    deviceID,
		BySystem:    make([]model.BreakdownItem, 0),
		ByCore:      make([]model.BreakdownItem, 0),
		ByRuntime:   make([]model.BreakdownItem, 0),
	}

	where := ""
	var args []any
	if deviceID != "" {
		where = " WHERE device_id = ?"
		args = append(args, deviceID)
	}

	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*), COALESCE(SUM(launches),0), COALESCE(SUM(total_time_s),0) FROM games`+where, args...,
	).Scan(&out.TotalTitles, &out.TotalLaunches, &out.TotalPlaytimeS); err != nil {
		return nil, err
	}

	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sessions`+where, args...,
	).Scan(&out.SessionCount); err != nil {
		return nil, err
	}

	var err error
	if out.BySystem, err = s.breakdown(ctx, "system", where, args); err != nil {
		return nil, err
	}
	if out.ByCore, err = s.breakdown(ctx, "last_core", where, args); err != nil {
		return nil, err
	}
	if out.ByRuntime, err = s.breakdown(ctx, "last_runtime", where, args); err != nil {
		return nil, err
	}
	if out.TopGames, err = s.ListGames(ctx, deviceID, 25); err != nil {
		return nil, err
	}
	if out.RecentSessions, err = s.ListSessions(ctx, deviceID, 50); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) breakdown(ctx context.Context, col, where string, args []any) ([]model.BreakdownItem, error) {
	q := fmt.Sprintf(`
SELECT COALESCE(NULLIF(%s, ''), 'unknown') AS grp,
       COALESCE(SUM(total_time_s), 0),
       COALESCE(SUM(launches), 0),
       COUNT(*)
FROM games%s
GROUP BY grp
ORDER BY SUM(total_time_s) DESC, grp ASC`, col, where)

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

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
	sysItems, err := s.breakdown(ctx, "system", " WHERE device_id = ?", []any{deviceID})
	if err != nil {
		return nil, nil, err
	}
	for _, it := range sysItems {
		bySystem[it.Name] = it.TimeS
	}
	coreItems, err := s.breakdown(ctx, "last_core", " WHERE device_id = ?", []any{deviceID})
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
