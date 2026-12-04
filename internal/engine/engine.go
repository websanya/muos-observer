package engine

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/model"
	"github.com/websanya/muos-observer/internal/muos"
	"github.com/websanya/muos-observer/internal/source/webdashboard"
	"github.com/websanya/muos-observer/internal/store"
)

var (
	ErrUnknownDevice    = errors.New("unknown device")
	ErrPushDisabled     = errors.New("push ingest disabled for device")
	ErrIdentityRequired = errors.New("detail payload required to verify device identity")
	ErrIdentityMismatch = errors.New("device identity mismatch")
)

type deviceRuntime struct {
	cfg               config.DeviceConfig
	client            *webdashboard.Client
	mu                sync.Mutex
	state             store.DeviceState
	activeSession     *store.ActiveSession
	wasOnline         bool
	identityConfirmed bool
	lastPushAt        time.Time
	lastDetail        *muos.DetailPayload
	lastDetailAt      time.Time
	lastTrackerAt     time.Time
	lastMismatchEvent map[string]time.Time
	prevUptime        *int64
	sameUptimeSince   time.Time
	lastSleepDrain    *float64
	lastSleepRate     *float64
	lastPlayRate      *float64
	lastSnapshot      model.DeviceSnapshot
}

type Engine struct {
	version string
	cfg     *config.Config
	store   *store.Store
	sinks   []Sink
	logger  *slog.Logger
	nowFn   func() time.Time

	devices map[string]*deviceRuntime
	order   []string

	snapMu      sync.RWMutex
	lastFleet   model.FleetSnapshot
	publishLock sync.Mutex
}

func New(version string, cfg *config.Config, st *store.Store, sinks []Sink, logger *slog.Logger) (*Engine, error) {
	if logger == nil {
		logger = slog.Default()
	}
	e := &Engine{
		version: version,
		cfg:     cfg,
		store:   st,
		sinks:   sinks,
		logger:  logger,
		nowFn:   func() time.Time { return time.Now().UTC() },
		devices: make(map[string]*deviceRuntime, len(cfg.Devices)),
		order:   make([]string, 0, len(cfg.Devices)),
	}

	ctx := context.Background()
	for _, d := range cfg.Devices {
		dr := &deviceRuntime{
			cfg:               d,
			client:            webdashboard.NewClient(d.WebDashboard.Timeout.Duration, d.WebDashboard.MaxBodyBytes),
			lastMismatchEvent: make(map[string]time.Time),
		}
		persisted, err := st.GetDeviceState(ctx, d.ID)
		if err != nil {
			return nil, fmt.Errorf("load state for device %q: %w", d.ID, err)
		}
		if persisted != nil {
			dr.state = *persisted
		} else {
			dr.state = store.DeviceState{DeviceID: d.ID}
		}
		active, err := st.GetActiveSession(ctx, d.ID)
		if err != nil {
			return nil, fmt.Errorf("load active session for device %q: %w", d.ID, err)
		}
		dr.activeSession = active
		dr.lastSnapshot = e.offlineSnapshot(dr, e.nowFn().Unix(), model.ErrorNone)

		e.devices[d.ID] = dr
		e.order = append(e.order, d.ID)
	}

	e.lastFleet = e.buildFleetSnapshot(e.nowFn().Unix())
	return e, nil
}

// LatestSnapshot returns the most recent fleet snapshot for read-only consumers (e.g. HTTP API).
func (e *Engine) LatestSnapshot() model.FleetSnapshot {
	e.snapMu.RLock()
	defer e.snapMu.RUnlock()
	return e.lastFleet
}

// Run executes single-flight polling loops and push offline watchdogs until ctx is cancelled.
func (e *Engine) Run(ctx context.Context) error {
	var wg sync.WaitGroup
	for _, id := range e.order {
		dr := e.devices[id]
		if dr.cfg.WebDashboard.Enabled {
			wg.Add(1)
			go func(dr *deviceRuntime) {
				defer wg.Done()
				e.runDeviceLoop(ctx, dr)
			}(dr)
		} else if dr.cfg.Push.Enabled {
			wg.Add(1)
			go func(dr *deviceRuntime) {
				defer wg.Done()
				e.runPushWatchdog(ctx, dr)
			}(dr)
		}
	}
	<-ctx.Done()
	wg.Wait()
	return nil
}

func (e *Engine) runDeviceLoop(ctx context.Context, dr *deviceRuntime) {
	for {
		online := e.PollDevice(ctx, dr.cfg.ID)

		interval := dr.cfg.WebDashboard.OfflineInterval.Duration
		if online {
			interval = dr.cfg.WebDashboard.OnlineInterval.Duration
		}
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (e *Engine) runPushWatchdog(ctx context.Context, dr *deviceRuntime) {
	// Emit an initial snapshot immediately so Zabbix sees observer.ok=1 & lld_devices right away.
	e.publish(ctx, e.nowFn().Unix(), nil)

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			e.CheckPushExpiry(ctx, dr.cfg.ID)
		}
	}
}

// CheckPushExpiry transitions a push-sourced device to offline once freshness_limit elapses without a push,
// and refreshes the fleet snapshot timestamp (`at`) so observer liveness stays green.
func (e *Engine) CheckPushExpiry(ctx context.Context, deviceID string) {
	dr, ok := e.devices[deviceID]
	if !ok {
		return
	}
	dr.mu.Lock()
	now := e.nowFn()
	nowUnix := now.Unix()
	var events []model.Event

	limit := dr.cfg.Push.FreshnessLimit.Duration
	if dr.lastPushAt.IsZero() || now.Sub(dr.lastPushAt) > limit {
		events = append(events, e.handleOffline(ctx, dr, now, model.ErrorOfflineTimeout)...)
		dr.lastSnapshot = e.offlineSnapshot(dr, nowUnix, model.ErrorOfflineTimeout)
	}
	dr.mu.Unlock()

	e.publish(ctx, nowUnix, events)
}

// IngestPush processes an authenticated HTTPS push observation from a roaming handheld.
func (e *Engine) IngestPush(
	ctx context.Context,
	deviceID string,
	clientSite string,
	status *muos.StatusPayload,
	detail *muos.DetailPayload,
	tracker []muos.TrackerEntry,
) error {
	dr, ok := e.devices[deviceID]
	if !ok {
		return ErrUnknownDevice
	}
	if !dr.cfg.Push.Enabled {
		return ErrPushDisabled
	}

	dr.mu.Lock()
	now := e.nowFn()
	nowUnix := now.Unix()
	var events []model.Event

	// Enforce device identity constraints on push payloads.
	if dr.cfg.Identity.HasConstraint() {
		if detail != nil {
			if !detail.MatchesIdentity(dr.cfg.Identity) {
				if last, seen := dr.lastMismatchEvent["push"]; !seen || now.Sub(last) >= 5*time.Minute {
					dr.lastMismatchEvent["push"] = now
					events = append(events, model.Event{
						TS:         now,
						Event:      "push_identity_mismatch",
						DeviceID:   dr.cfg.ID,
						DeviceName: dr.cfg.Name,
						Site:       dr.cfg.Push.DefaultSite,
						Payload: map[string]any{
							"observed_serial": detail.System.Serial,
							"observed_mac":    detail.Network.MAC,
							"observed_host":   detail.Network.Hostname,
						},
					})
				}
				dr.mu.Unlock()
				if len(events) > 0 {
					e.publish(ctx, nowUnix, events)
				}
				return ErrIdentityMismatch
			}
			dr.identityConfirmed = true
		} else if !dr.identityConfirmed {
			dr.mu.Unlock()
			return ErrIdentityRequired
		}
	}

	if detail != nil {
		dr.lastDetail = detail
		dr.lastDetailAt = now
	}
	dr.lastPushAt = now

	// Resolve site: gateway mapping (fresh detail, or cached detail when IP is unchanged)
	// > client-supplied site > default_site ("roaming").
	site := strings.TrimSpace(clientSite)
	gwDetail := detail
	if gwDetail == nil && dr.lastDetail != nil && dr.lastDetail.Network != nil {
		statusIP := strings.TrimSpace(status.Address)
		detailIP := strings.TrimSpace(dr.lastDetail.Network.IP)
		if statusIP == "" || detailIP == "" || statusIP == detailIP {
			gwDetail = dr.lastDetail
		}
	}
	if gwDetail != nil && gwDetail.Network != nil && gwDetail.Network.Gateway != "" {
		if mapped, found := dr.cfg.Push.SiteByGateway[strings.TrimSpace(gwDetail.Network.Gateway)]; found && strings.TrimSpace(mapped) != "" {
			site = strings.TrimSpace(mapped)
		}
	}
	if site == "" {
		site = dr.cfg.Push.DefaultSite
	}

	events = append(events, e.applyOnlineLocked(ctx, dr, now, site, status, detail, func(_ bool) ([]muos.TrackerEntry, bool) {
		if tracker != nil {
			return tracker, true
		}
		return nil, false
	}, dr.cfg.Push.MaxClockSkew.Duration, dr.cfg.Push.FreshnessLimit.Duration)...)
	dr.mu.Unlock()

	e.publish(ctx, nowUnix, events)
	return nil
}

// PollOnce synchronously polls every configured device once (useful in tests and one-shot checks).
func (e *Engine) PollOnce(ctx context.Context) {
	for _, id := range e.order {
		e.PollDevice(ctx, id)
	}
}

// PollDevice performs a single-flight poll cycle for one device and publishes snapshot + events.
func (e *Engine) PollDevice(ctx context.Context, deviceID string) bool {
	dr, ok := e.devices[deviceID]
	if !ok {
		return false
	}

	dr.mu.Lock()
	now := e.nowFn()
	nowUnix := now.Unix()
	var events []model.Event

	confirmIdentity := !dr.identityConfirmed
	probe := dr.client.Probe(ctx, dr.cfg.WebDashboard.Endpoints, dr.state.LastSite, dr.cfg.Identity, confirmIdentity)

	// Emit rate-limited mismatch alerts for any foreign endpoints seen during roaming.
	for _, mm := range probe.Mismatches {
		if last, seen := dr.lastMismatchEvent[mm.Site]; !seen || now.Sub(last) >= 5*time.Minute {
			dr.lastMismatchEvent[mm.Site] = now
			events = append(events, model.Event{
				TS:         now,
				Event:      "endpoint_identity_mismatch",
				DeviceID:   dr.cfg.ID,
				DeviceName: dr.cfg.Name,
				Site:       mm.Site,
				Payload: map[string]any{
					"observed_serial": mm.ObservedSerial,
					"observed_mac":    mm.ObservedMAC,
					"observed_host":   mm.ObservedHost,
				},
			})
		}
	}

	// In hybrid mode (both pull and push enabled), skip marking offline if a fresh push arrived recently.
	if !probe.Found {
		if dr.cfg.Push.Enabled && !dr.lastPushAt.IsZero() && now.Sub(dr.lastPushAt) <= dr.cfg.Push.FreshnessLimit.Duration {
			dr.mu.Unlock()
			e.publish(ctx, nowUnix, events)
			return true
		}
		events = append(events, e.handleOffline(ctx, dr, now, probe.ErrorClass)...)
		dr.lastSnapshot = e.offlineSnapshot(dr, nowUnix, probe.ErrorClass)
		dr.mu.Unlock()
		e.publish(ctx, nowUnix, events)
		return false
	}

	// Online path.
	status := probe.Status
	site := probe.Site
	siteChanged := dr.state.LastSite != "" && dr.state.LastSite != site

	// Refresh detail.json if returned by probe, on site switch, or when detail_interval elapsed.
	detail := probe.Detail
	if detail == nil && (siteChanged || dr.lastDetail == nil || now.Sub(dr.lastDetailAt) >= dr.cfg.WebDashboard.DetailInterval.Duration) {
		fetched, derr := dr.client.FetchDetail(ctx, probe.Endpoint)
		if derr == nil {
			if !fetched.MatchesIdentity(dr.cfg.Identity) {
				dr.identityConfirmed = false
				events = append(events, model.Event{
					TS:         now,
					Event:      "endpoint_identity_mismatch",
					DeviceID:   dr.cfg.ID,
					DeviceName: dr.cfg.Name,
					Site:       site,
					Payload: map[string]any{
						"observed_serial": fetched.System.Serial,
						"observed_mac":    fetched.Network.MAC,
						"observed_host":   fetched.Network.Hostname,
					},
				})
				events = append(events, e.handleOffline(ctx, dr, now, model.ErrorIdentityMismatch)...)
				dr.lastSnapshot = e.offlineSnapshot(dr, nowUnix, model.ErrorIdentityMismatch)
				dr.mu.Unlock()
				e.publish(ctx, nowUnix, events)
				return false
			}
			detail = fetched
		}
	}
	if detail != nil {
		dr.lastDetail = detail
		dr.lastDetailAt = now
		dr.identityConfirmed = true
	}

	events = append(events, e.applyOnlineLocked(ctx, dr, now, site, status, detail, func(needTracker bool) ([]muos.TrackerEntry, bool) {
		if !needTracker {
			return nil, false
		}
		entries, terr := dr.client.FetchTracker(ctx, probe.Endpoint)
		if terr != nil {
			e.logger.Warn("tracker fetch failed", "device", dr.cfg.ID, "error_class", terr.Class)
			return nil, false
		}
		return entries, true
	}, dr.cfg.WebDashboard.MaxClockSkew.Duration, dr.cfg.WebDashboard.FreshnessLimit.Duration)...)
	dr.mu.Unlock()

	e.publish(ctx, nowUnix, events)
	return true
}

func (e *Engine) applyOnlineLocked(
	ctx context.Context,
	dr *deviceRuntime,
	now time.Time,
	site string,
	status *muos.StatusPayload,
	detail *muos.DetailPayload,
	getTracker func(needTracker bool) ([]muos.TrackerEntry, bool),
	maxSkewDur time.Duration,
	freshLimitDur time.Duration,
) []model.Event {
	nowUnix := now.Unix()
	var events []model.Event
	siteChanged := dr.state.LastSite != "" && dr.state.LastSite != site

	// Symmetric clock-skew guard and stalled-source detection.
	skew := status.Epoch - nowUnix
	maxSkew := int64(maxSkewDur.Seconds())
	freshLimit := int64(freshLimitDur.Seconds())
	sourceClockValid := abs64(skew) <= maxSkew

	stale := false
	if sourceClockValid {
		if nowUnix-status.Epoch > freshLimit {
			stale = true
		}
	} else if status.Uptime != nil {
		if dr.prevUptime != nil && *dr.prevUptime == *status.Uptime {
			if !dr.sameUptimeSince.IsZero() && now.Sub(dr.sameUptimeSince) > freshLimitDur {
				stale = true
			}
		} else {
			u := *status.Uptime
			dr.prevUptime = &u
			dr.sameUptimeSince = now
		}
	}
	if status.Uptime != nil && (dr.prevUptime == nil || *dr.prevUptime != *status.Uptime) {
		u := *status.Uptime
		dr.prevUptime = &u
		dr.sameUptimeSince = now
	}

	if stale {
		dr.lastSnapshot = e.offlineSnapshot(dr, nowUnix, model.ErrorStaleSource)
		dr.lastSnapshot.Online = 1
		dr.lastSnapshot.Site = site
		return events
	}

	wokeUp := !dr.wasOnline
	dr.wasOnline = true

	if wokeUp {
		events = append(events, model.Event{
			TS:         now,
			Event:      "device_online",
			DeviceID:   dr.cfg.ID,
			DeviceName: dr.cfg.Name,
			Site:       site,
			Payload: map[string]any{
				"battery_percent": intPtrVal(status.Battery.Capacity),
				"charging":        intPtrVal(status.Battery.Charging),
				"uptime_s":        int64PtrVal(status.Uptime),
			},
		})
	}
	if siteChanged {
		events = append(events, model.Event{
			TS:         now,
			Event:      "site_changed",
			DeviceID:   dr.cfg.ID,
			DeviceName: dr.cfg.Name,
			Site:       site,
			Payload: map[string]any{
				"previous_site": dr.state.LastSite,
				"new_site":      site,
			},
		})
	}

	// OS version change detection.
	if status.Device != nil && status.Device.Version != "" {
		if dr.state.LastOSVersion != "" && dr.state.LastOSVersion != status.Device.Version {
			events = append(events, model.Event{
				TS:         now,
				Event:      "os_version_changed",
				DeviceID:   dr.cfg.ID,
				DeviceName: dr.cfg.Name,
				Site:       site,
				Payload: map[string]any{
					"previous_version": dr.state.LastOSVersion,
					"new_version":      status.Device.Version,
					"build":            status.Device.Build,
				},
			})
		}
		dr.state.LastOSVersion = status.Device.Version
	}

	// OS-native power.off_delta tracking (shutdown -> boot drain measured by muOS).
	if detail != nil && detail.Power != nil && detail.Power.OffDuration != nil && detail.Power.OffDelta != nil {
		sig := fmt.Sprintf("%d:%d:%d:%d",
			int64PtrVal(detail.Power.OffDuration),
			intPtrVal(detail.Power.OffDelta),
			intPtrVal(detail.Power.Shutdown),
			intPtrVal(detail.Power.Boot),
		)
		if sig != dr.state.LastPowerOffSig && *detail.Power.OffDuration > 0 {
			if dr.state.LastPowerOffSig != "" {
				events = append(events, model.Event{
					TS:         now,
					Event:      "power_off_drain_measured",
					DeviceID:   dr.cfg.ID,
					DeviceName: dr.cfg.Name,
					Site:       site,
					Payload: map[string]any{
						"off_duration_s": *detail.Power.OffDuration,
						"off_delta_pct":  *detail.Power.OffDelta,
						"shutdown_pct":   intPtrVal(detail.Power.Shutdown),
						"boot_pct":       intPtrVal(detail.Power.Boot),
					},
				})
			}
			dr.state.LastPowerOffSig = sig
		}
	}

	// Live gaming session tracking (with seamless grace recovery across restarts / blips).
	sessionChanged, liveEvs := e.updateLiveSession(ctx, dr, now, site, status)
	events = append(events, liveEvs...)

	// Sync tracker.json on wake, on game switch/stop, every tracker_interval, or whenever pushed.
	needTracker := wokeUp || sessionChanged || dr.lastTrackerAt.IsZero() || now.Sub(dr.lastTrackerAt) >= dr.cfg.WebDashboard.TrackerInterval.Duration
	var trackerTotalS int64 = dr.state.LastTrackerTotalS
	if entries, ok := getTracker(needTracker); ok {
		dr.lastTrackerAt = now
		total, trEvs := e.ingestTracker(ctx, dr, now, site, entries)
		trackerTotalS = total
		events = append(events, trEvs...)
	}

	// Evaluate sleep drain on offline -> online transition (guarded against reboot and offline play).
	if wokeUp && dr.state.PreSleepAt > 0 {
		events = append(events, e.evaluateSleepDrain(dr, now, site, status, trackerTotalS)...)
		dr.state.PreSleepAt = 0
		dr.state.PreSleepBatteryPct = nil
		dr.state.PreSleepUptimeS = 0
		dr.state.PreSleepTrackerTotalS = 0
	}

	// Persist updated device state.
	dr.state.LastSite = site
	dr.state.LastSeenAt = nowUnix
	if status.Uptime != nil {
		dr.state.LastUptimeS = *status.Uptime
	}
	if status.Battery != nil {
		dr.state.LastBatteryPct = copyIntPtr(status.Battery.Capacity)
		dr.state.LastCharging = copyIntPtr(status.Battery.Charging)
	}
	dr.state.LastTrackerTotalS = trackerTotalS
	dr.state.UpdatedAt = nowUnix
	if err := e.store.SaveDeviceState(ctx, dr.state); err != nil {
		e.logger.Error("save device state failed", "device", dr.cfg.ID, "err", err)
	}

	dr.lastSnapshot = e.onlineSnapshot(ctx, dr, nowUnix, site, status, dr.lastDetail, sourceClockValid, skew)
	return events
}

func (e *Engine) handleOffline(ctx context.Context, dr *deviceRuntime, now time.Time, errClass model.ErrorClass) []model.Event {
	var events []model.Event
	nowUnix := now.Unix()

	if dr.wasOnline {
		dr.wasOnline = false
		events = append(events, model.Event{
			TS:         now,
			Event:      "device_offline",
			DeviceID:   dr.cfg.ID,
			DeviceName: dr.cfg.Name,
			Site:       dr.state.LastSite,
			Payload: map[string]any{
				"error":           string(errClass),
				"battery_percent": intPtrVal(dr.state.LastBatteryPct),
				"uptime_s":        dr.state.LastUptimeS,
			},
		})
		// Record pre-sleep checkpoint if discharging.
		if dr.state.LastBatteryPct != nil && dr.state.LastCharging != nil && *dr.state.LastCharging == 0 {
			dr.state.PreSleepAt = dr.state.LastSeenAt
			if dr.state.PreSleepAt == 0 {
				dr.state.PreSleepAt = nowUnix
			}
			dr.state.PreSleepBatteryPct = copyIntPtr(dr.state.LastBatteryPct)
			dr.state.PreSleepUptimeS = dr.state.LastUptimeS
			dr.state.PreSleepTrackerTotalS = dr.state.LastTrackerTotalS
			dr.state.UpdatedAt = nowUnix
			_ = e.store.SaveDeviceState(ctx, dr.state)
		}
	}

	// Expire active session only after session_grace elapses (protects against Wi-Fi blips).
	if dr.activeSession != nil {
		grace := dr.cfg.WebDashboard.SessionGrace.Duration
		if time.Duration(nowUnix-dr.activeSession.LastSeenAt)*time.Second > grace {
			closed := dr.activeSession
			dr.activeSession = nil
			_ = e.store.DeleteActiveSession(ctx, dr.cfg.ID)
			events = append(events, e.finishLiveSessionEvent(dr, now, closed, "device_offline"))
		}
	}

	return events
}

func (e *Engine) evaluateSleepDrain(dr *deviceRuntime, now time.Time, site string, status *muos.StatusPayload, currentTrackerTotalS int64) []model.Event {
	var events []model.Event
	if dr.state.PreSleepBatteryPct == nil || status.Battery == nil || status.Battery.Capacity == nil || status.Battery.Charging == nil {
		return nil
	}
	// Reboot / cold shutdown guard.
	if status.Uptime != nil && dr.state.PreSleepUptimeS > 0 && *status.Uptime < dr.state.PreSleepUptimeS {
		events = append(events, model.Event{
			TS:         now,
			Event:      "device_rebooted",
			DeviceID:   dr.cfg.ID,
			DeviceName: dr.cfg.Name,
			Site:       site,
			Payload: map[string]any{
				"previous_uptime_s": dr.state.PreSleepUptimeS,
				"current_uptime_s":  *status.Uptime,
			},
		})
		return events
	}
	// Offline play guard.
	tol := int64(e.cfg.Analytics.TrackerReconcile.DeltaTolerance.Duration.Seconds())
	if currentTrackerTotalS-dr.state.PreSleepTrackerTotalS > tol {
		return nil
	}
	// Charging or unobserved charge guard.
	if *status.Battery.Charging != 0 || *status.Battery.Capacity > *dr.state.PreSleepBatteryPct {
		return nil
	}
	dur := time.Duration(now.Unix()-dr.state.PreSleepAt) * time.Second
	if dur < e.cfg.Analytics.SleepDrain.MinDuration.Duration || dur > e.cfg.Analytics.SleepDrain.MaxDuration.Duration {
		return nil
	}

	delta := float64(*dr.state.PreSleepBatteryPct - *status.Battery.Capacity)
	rate := round2(delta / dur.Hours())
	dr.lastSleepDrain = &delta
	dr.lastSleepRate = &rate

	events = append(events, model.Event{
		TS:         now,
		Event:      "sleep_drain_measured",
		DeviceID:   dr.cfg.ID,
		DeviceName: dr.cfg.Name,
		Site:       site,
		Payload: map[string]any{
			"sleep_duration_s":      int64(dur.Seconds()),
			"battery_before_pct":    *dr.state.PreSleepBatteryPct,
			"battery_after_pct":     *status.Battery.Capacity,
			"sleep_drain_pct":       delta,
			"sleep_drain_pct_per_h": rate,
		},
	})
	return events
}

func (e *Engine) updateLiveSession(ctx context.Context, dr *deviceRuntime, now time.Time, site string, status *muos.StatusPayload) (bool, []model.Event) {
	var events []model.Event
	nowUnix := now.Unix()
	content := status.Running.Content
	bat := copyIntPtr(status.Battery.Capacity)
	charging := status.Battery.Charging != nil && *status.Battery.Charging != 0

	// Check if persisted active session from before a daemon restart has already expired or rebooted.
	if dr.activeSession != nil {
		grace := dr.cfg.WebDashboard.SessionGrace.Duration
		expired := time.Duration(nowUnix-dr.activeSession.LastSeenAt)*time.Second > grace
		rebooted := status.Uptime != nil && dr.state.LastUptimeS > 0 && *status.Uptime < dr.state.LastUptimeS
		if expired || rebooted {
			closed := dr.activeSession
			dr.activeSession = nil
			_ = e.store.DeleteActiveSession(ctx, dr.cfg.ID)
			events = append(events, e.finishLiveSessionEvent(dr, now, closed, "observer_downtime"))
		}
	}

	if content == nil {
		if dr.activeSession != nil {
			closed := dr.activeSession
			dr.activeSession = nil
			_ = e.store.DeleteActiveSession(ctx, dr.cfg.ID)
			events = append(events, e.finishLiveSessionEvent(dr, now, closed, "exited"))
			return true, events
		}
		return false, events
	}

	sys := ""
	if content.System != "" {
		sys = muos.NormalizeSystemName(content.System, e.cfg.Analytics.ShouldNormalizeLegacySystems(), e.cfg.Analytics.SystemAliases)
	}
	liveKey := muos.NormalizeLiveGameKey(sys, content.Name)
	if dr.activeSession == nil {
		sess := &store.ActiveSession{
			DeviceID:     dr.cfg.ID,
			LiveKey:      liveKey,
			GameName:     content.Name,
			System:       sys,
			Core:         content.Core,
			Process:      status.Running.Process,
			Site:         site,
			StartedAt:    nowUnix,
			LastSeenAt:   nowUnix,
			BatteryStart: bat,
			BatteryLast:  bat,
			ChargingSeen: charging,
		}
		dr.activeSession = sess
		_ = e.store.SaveActiveSession(ctx, *sess)
		events = append(events, model.Event{
			TS:         now,
			Event:      "game_started",
			DeviceID:   dr.cfg.ID,
			DeviceName: dr.cfg.Name,
			Site:       site,
			Payload: map[string]any{
				"game":    content.Name,
				"system":  sys,
				"core":    content.Core,
				"process": status.Running.Process,
			},
		})
		return false, events
	}

	if dr.activeSession.LiveKey == liveKey {
		dr.activeSession.LastSeenAt = nowUnix
		dr.activeSession.Site = site
		if bat != nil {
			dr.activeSession.BatteryLast = bat
		}
		if charging {
			dr.activeSession.ChargingSeen = true
		}
		_ = e.store.SaveActiveSession(ctx, *dr.activeSession)
		return false, events
	}

	// Switched from one game directly to another.
	prev := dr.activeSession
	events = append(events, e.finishLiveSessionEvent(dr, now, prev, "switched"))
	next := &store.ActiveSession{
		DeviceID:     dr.cfg.ID,
		LiveKey:      liveKey,
		GameName:     content.Name,
		System:       sys,
		Core:         content.Core,
		Process:      status.Running.Process,
		Site:         site,
		StartedAt:    nowUnix,
		LastSeenAt:   nowUnix,
		BatteryStart: bat,
		BatteryLast:  bat,
		ChargingSeen: charging,
	}
	dr.activeSession = next
	_ = e.store.SaveActiveSession(ctx, *next)
	events = append(events, model.Event{
		TS:         now,
		Event:      "game_switched",
		DeviceID:   dr.cfg.ID,
		DeviceName: dr.cfg.Name,
		Site:       site,
		Payload: map[string]any{
			"previous_game": prev.GameName,
			"game":          content.Name,
			"system":        sys,
			"core":          content.Core,
			"process":       status.Running.Process,
		},
	})
	return true, events
}

func (e *Engine) finishLiveSessionEvent(dr *deviceRuntime, now time.Time, s *store.ActiveSession, reason string) model.Event {
	durS := s.LastSeenAt - s.StartedAt
	if durS < 0 {
		durS = 0
	}
	payload := map[string]any{
		"game":       s.GameName,
		"system":     s.System,
		"core":       s.Core,
		"process":    s.Process,
		"started_at": s.StartedAt,
		"ended_at":   s.LastSeenAt,
		"duration_s": durS,
		"reason":     reason,
	}
	if !s.ChargingSeen && s.BatteryStart != nil && s.BatteryLast != nil && *s.BatteryStart >= *s.BatteryLast {
		delta := *s.BatteryStart - *s.BatteryLast
		payload["battery_delta_pct"] = delta
		minDur := e.cfg.Analytics.PlayDrain.MinSessionDuration.Duration
		if time.Duration(durS)*time.Second >= minDur && durS > 0 {
			rate := round2(float64(delta) / (float64(durS) / 3600.0))
			dr.lastPlayRate = &rate
			payload["play_drain_pct_per_h"] = rate
		}
	}
	return model.Event{
		TS:         now,
		Event:      "game_stopped",
		DeviceID:   dr.cfg.ID,
		DeviceName: dr.cfg.Name,
		Site:       s.Site,
		Payload:    payload,
	}
}

func (e *Engine) ingestTracker(ctx context.Context, dr *deviceRuntime, now time.Time, site string, entries []muos.TrackerEntry) (int64, []model.Event) {
	nowUnix := now.Unix()
	var totalTimeS int64
	var events []model.Event

	for _, entry := range entries {
		totalTimeS += entry.TotalTime
		sys := muos.ResolveSystem(entry, e.cfg.Analytics.ShouldNormalizeLegacySystems(), e.cfg.Analytics.SystemAliases)
		rec := model.GameRecord{
			DeviceID:      dr.cfg.ID,
			GameKey:       entry.Key,
			Name:          entry.Name,
			System:        sys,
			Path:          entry.Path,
			Launches:      entry.Launches,
			TotalTimeS:    entry.TotalTime,
			FirstPlayedAt: entry.FirstPlayed,
			LastPlayedAt:  entry.LastPlayed,
			LastSessionS:  entry.LastSession,
			LongestSessS:  entry.LongestSession,
			LastCore:      entry.LastCore,
			LastRuntime:   entry.LastRuntime,
			LastMode:      entry.LastMode,
			UpdatedAt:     nowUnix,
		}
		if err := e.store.UpsertGame(ctx, rec); err != nil {
			e.logger.Error("upsert game failed", "device", dr.cfg.ID, "game_key", entry.Key, "err", err)
		}

		for _, s := range entry.Sessions {
			sessRec := model.SessionRecord{
				DeviceID:     dr.cfg.ID,
				GameKey:      entry.Key,
				GameName:     entry.Name,
				System:       sys,
				StartAt:      s.Start,
				EndAt:        s.Start + s.Length,
				LengthS:      s.Length,
				Core:         s.Core,
				Runtime:      s.Runtime,
				Mode:         s.Mode,
				Site:         site,
				BatteryDelta: copyIntPtr(s.Battery),
				TemperatureC: copyFloatPtr(s.Temperature),
				Governor:     s.Governor,
				Suspends:     s.Suspends,
				Ended:        s.Ended,
				ExitCode:     copyIntPtr(s.Exit),
				Origin:       "tracker",
				Approximate:  false,
				RecordedAt:   nowUnix,
			}
			inserted, err := e.store.InsertSessionIfNew(ctx, sessRec)
			if err != nil {
				e.logger.Error("insert session failed", "device", dr.cfg.ID, "game_key", entry.Key, "err", err)
				continue
			}
			if inserted {
				events = append(events, model.Event{
					TS:         now, // Always server emission time (Loki 7d-retention safe).
					Event:      "session_recorded",
					DeviceID:   dr.cfg.ID,
					DeviceName: dr.cfg.Name,
					Site:       site,
					Payload: map[string]any{
						"game_key":      entry.Key,
						"game":          entry.Name,
						"system":        sys,
						"core":          s.Core,
						"runtime":       s.Runtime,
						"mode":          s.Mode,
						"started_at":    s.Start,
						"ended_at":      s.Start + s.Length,
						"length_s":      s.Length,
						"battery_delta": s.Battery,
						"temperature_c": s.Temperature,
						"governor":      s.Governor,
						"suspends":      s.Suspends,
						"ended":         s.Ended,
						"exit_code":     s.Exit,
					},
				})
			}
		}
	}

	return totalTimeS, events
}

func (e *Engine) offlineSnapshot(dr *deviceRuntime, at int64, errClass model.ErrorClass) model.DeviceSnapshot {
	var errPtr *string
	if errClass != model.ErrorNone {
		s := string(errClass)
		errPtr = &s
	}
	var lastSeen *int64
	if dr.state.LastSeenAt > 0 {
		v := dr.state.LastSeenAt
		lastSeen = &v
	}
	return model.DeviceSnapshot{
		ID:               dr.cfg.ID,
		Name:             dr.cfg.Name,
		Model:            dr.cfg.Model,
		Online:           0,
		Valid:            0,
		SourceClockValid: 0,
		FreshnessLimitS:  int64(dr.cfg.WebDashboard.FreshnessLimit.Duration.Seconds()),
		LastSeenAt:       lastSeen,
		Site:             "",
		LastSite:         dr.state.LastSite,
		Error:            errPtr,
		FieldValid: map[string]int{
			"battery_percent": 0,
			"cpu_temp_c":      0,
			"uptime_s":        0,
			"wifi_signal_dbm": 0,
		},
	}
}

func (e *Engine) onlineSnapshot(
	ctx context.Context,
	dr *deviceRuntime,
	at int64,
	site string,
	status *muos.StatusPayload,
	detail *muos.DetailPayload,
	sourceClockValid bool,
	skew int64,
) model.DeviceSnapshot {
	fv := make(map[string]int)
	setValid := func(k string, ok bool) {
		if ok {
			fv[k] = 1
		} else {
			fv[k] = 0
		}
	}

	var vals model.DeviceValues
	if status.Device != nil {
		vals.OSVersion = strPtrNonEmpty(status.Device.Version)
		vals.OSBuild = strPtrNonEmpty(status.Device.Build)
		vals.Kernel = strPtrNonEmpty(status.Device.Kernel)
	}
	vals.DeviceIP = strPtrNonEmpty(status.Address)
	vals.UptimeS = copyInt64Ptr(status.Uptime)
	setValid("uptime_s", vals.UptimeS != nil)

	if status.Battery != nil {
		vals.BatteryPercent = copyIntPtr(status.Battery.Capacity)
		vals.BatteryVoltageMV = copyIntPtr(status.Battery.Voltage)
		vals.BatteryCharging = copyIntPtr(status.Battery.Charging)
	}
	setValid("battery_percent", vals.BatteryPercent != nil)
	setValid("battery_voltage_mv", vals.BatteryVoltageMV != nil)
	setValid("battery_charging", vals.BatteryCharging != nil)

	if status.Running != nil {
		vals.RunningProcess = strPtrNonEmpty(status.Running.Process)
		vals.RunningModule = strPtr(status.Running.Module)
		if status.Running.Content != nil {
			one := 1
			vals.Playing = &one
			vals.ActiveGame = strPtrNonEmpty(status.Running.Content.Name)
			if status.Running.Content.System != "" {
				normSys := muos.NormalizeSystemName(status.Running.Content.System, e.cfg.Analytics.ShouldNormalizeLegacySystems(), e.cfg.Analytics.SystemAliases)
				vals.ActiveSystem = strPtrNonEmpty(normSys)
			}
			vals.ActiveCore = strPtrNonEmpty(status.Running.Content.Core)
		} else {
			zero := 0
			vals.Playing = &zero
		}
	}

	vals.SleepDrainPct = copyFloatPtr(dr.lastSleepDrain)
	vals.SleepDrainRatePctPerH = copyFloatPtr(dr.lastSleepRate)
	vals.PlayDrainRatePctPerH = copyFloatPtr(dr.lastPlayRate)

	var detailSourceAt *int64
	var integrity *model.IntegritySnapshot
	if detail != nil {
		if detail.Epoch > 0 {
			v := detail.Epoch
			detailSourceAt = &v
		}
		if detail.Battery != nil {
			vals.BatteryDesignMAH = copyIntPtr(detail.Battery.Design)
			vals.BatteryStatus = strPtrNonEmpty(detail.Battery.Status)
			vals.BatteryHealth = strPtrNonEmpty(detail.Battery.Health)
		}
		if detail.Processor != nil {
			vals.CPUFreqKHz = copyInt64Ptr(detail.Processor.Speed)
			vals.CPUGovernor = strPtrNonEmpty(detail.Processor.Governor)
			vals.GPUFreqHz = copyInt64Ptr(detail.Processor.GPUSpeed)
			vals.GPUGovernor = strPtrNonEmpty(detail.Processor.GPUGovernor)
		}
		if detail.Runtime != nil {
			vals.CPUTempC = detail.TempCelsius()
			vals.Tasks = copyIntPtr(detail.Runtime.Tasks)
			if len(detail.Runtime.Load) >= 3 {
				l1, l5, l15 := float64(detail.Runtime.Load[0]), float64(detail.Runtime.Load[1]), float64(detail.Runtime.Load[2])
				vals.Load1, vals.Load5, vals.Load15 = &l1, &l5, &l15
			}
			if detail.Runtime.Memory != nil && detail.Runtime.Memory.Total > 0 {
				tot := detail.Runtime.Memory.Total * 1024
				avail := detail.Runtime.Memory.Available * 1024
				usedPct := round2(float64(tot-avail) / float64(tot) * 100.0)
				vals.MemTotalBytes = &tot
				vals.MemAvailableBytes = &avail
				vals.MemUsedPercent = &usedPct
			}
			if detail.Runtime.Swap != nil {
				tot := detail.Runtime.Swap.Total * 1024
				free := detail.Runtime.Swap.Free * 1024
				vals.SwapTotalBytes = &tot
				vals.SwapFreeBytes = &free
			}
		}
		if detail.Network != nil {
			vals.Hostname = strPtrNonEmpty(detail.Network.Hostname)
			vals.WiFiSignalDBM = copyIntPtr(detail.Network.Signal)
			vals.WiFiFreqMHz = copyIntPtr(detail.Network.Frequency)
			if dr.cfg.WebDashboard.ExposeSSID || dr.cfg.Push.ExposeSSID {
				vals.WiFiSSID = strPtrNonEmpty(detail.Network.SSID)
			}
		}
		if detail.Traffic != nil {
			vals.TrafficRxBytes = copyInt64Ptr(detail.Traffic.RX)
			vals.TrafficTxBytes = copyInt64Ptr(detail.Traffic.TX)
		}
		if detail.Frontend != nil {
			vals.Theme = strPtrNonEmpty(detail.Frontend.Theme)
		}
		if detail.Power != nil {
			vals.PowerLastChargedAt = copyInt64Ptr(detail.Power.LastCharged)
			vals.PowerTimeOnBatteryS = copyInt64Ptr(detail.Power.TimeOnBattery)
			vals.PowerOffDurationS = copyInt64Ptr(detail.Power.OffDuration)
			vals.PowerOffDeltaPct = copyIntPtr(detail.Power.OffDelta)
		}
		if detail.Integrity != nil {
			passed, total := detail.Integrity.IntegrityCounts()
			integrity = &model.IntegritySnapshot{
				Signature:     detail.Integrity.Signature,
				Provenance:    detail.Integrity.Provenance,
				Scripts:       detail.Integrity.Scripts,
				Frontend:      detail.Integrity.Frontend,
				Device:        detail.Integrity.Device,
				Kernel:        detail.Integrity.Kernel,
				Modules:       detail.Integrity.Modules,
				DTB:           detail.Integrity.DTB,
				Ramdisk:       detail.Integrity.Ramdisk,
				Bootloader:    detail.Integrity.Bootloader,
				BootResources: detail.Integrity.BootResources,
				PassedCount:   passed,
				TotalCount:    total,
			}
		}
	}
	setValid("cpu_temp_c", vals.CPUTempC != nil)
	setValid("wifi_signal_dbm", vals.WiFiSignalDBM != nil)

	storageSrc := status.Storage
	if len(storageSrc) == 0 && detail != nil {
		storageSrc = detail.Storage
	}
	storage := make([]model.StorageSnapshot, 0, len(storageSrc))
	for _, s := range storageSrc {
		pct := 0.0
		if s.Total > 0 {
			pct = round2(float64(s.Used) / float64(s.Total) * 100.0)
		}
		storage = append(storage, model.StorageSnapshot{
			Label:       s.Label,
			Mount:       s.Mount,
			TotalBytes:  s.Total,
			UsedBytes:   s.Used,
			UsedPercent: pct,
		})
	}

	var activity *model.ActivitySummary
	if status.Activity != nil {
		bySys, byCore, err := e.store.PlaytimeAggregates(ctx, dr.cfg.ID)
		if err != nil {
			bySys, byCore = nil, nil
		}
		activity = &model.ActivitySummary{
			Titles:         status.Activity.Titles,
			Launches:       status.Activity.Launches,
			TotalTimeS:     status.Activity.TotalTime,
			PlaytimeBySys:  bySys,
			PlaytimeByCore: byCore,
		}
	}

	clockValidInt := 0
	if sourceClockValid {
		clockValidInt = 1
	}
	srcAt := status.Epoch
	lastSeen := at
	skewCopy := skew

	return model.DeviceSnapshot{
		ID:               dr.cfg.ID,
		Name:             dr.cfg.Name,
		Model:            dr.cfg.Model,
		Online:           1,
		Valid:            1,
		SourceClockValid: clockValidInt,
		ClockSkewS:       &skewCopy,
		FreshnessLimitS:  int64(dr.cfg.WebDashboard.FreshnessLimit.Duration.Seconds()),
		SourceAt:         &srcAt,
		DetailSourceAt:   detailSourceAt,
		LastSeenAt:       &lastSeen,
		Site:             site,
		LastSite:         site,
		Error:            nil,
		Values:           vals,
		FieldValid:       fv,
		Storage:          storage,
		Integrity:        integrity,
		Activity:         activity,
	}
}

func (e *Engine) buildFleetSnapshot(at int64) model.FleetSnapshot {
	lld := make([]model.LLDDevice, 0, len(e.order))
	devs := make(map[string]model.DeviceSnapshot, len(e.order))
	for _, id := range e.order {
		dr := e.devices[id]
		dr.mu.Lock()
		lld = append(lld, model.LLDDevice{
			ID:    dr.cfg.ID,
			Name:  dr.cfg.Name,
			Model: dr.cfg.Model,
		})
		devs[id] = dr.lastSnapshot
		dr.mu.Unlock()
	}
	return model.FleetSnapshot{
		SchemaVersion: model.SchemaVersion,
		At:            at,
		Observer: model.ObserverInfo{
			OK:      1,
			Version: e.version,
		},
		LLDDevices: lld,
		Devices:    devs,
	}
}

func (e *Engine) publish(ctx context.Context, at int64, events []model.Event) {
	e.publishLock.Lock()
	defer e.publishLock.Unlock()

	snap := e.buildFleetSnapshot(at)
	e.snapMu.Lock()
	e.lastFleet = snap
	e.snapMu.Unlock()

	for _, sink := range e.sinks {
		if err := sink.PublishSnapshot(ctx, snap); err != nil {
			e.logger.Error("sink publish snapshot failed", "sink", sink.Name(), "err", err)
		}
		if len(events) > 0 {
			if err := sink.PublishEvents(ctx, events); err != nil {
				e.logger.Error("sink publish events failed", "sink", sink.Name(), "err", err)
			}
		}
	}
}

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func copyIntPtr(p *int) *int {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func copyInt64Ptr(p *int64) *int64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func copyFloatPtr(p *float64) *float64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func strPtr(s string) *string {
	v := s
	return &v
}

func strPtrNonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	v := s
	return &v
}

func intPtrVal(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}

func int64PtrVal(p *int64) any {
	if p == nil {
		return nil
	}
	return *p
}
