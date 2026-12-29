package engine

import (
	"context"
	"time"

	"github.com/websanya/muos-observer/internal/model"
	"github.com/websanya/muos-observer/internal/muos"
)

type sleepObservation struct {
	at          time.Time
	site        string
	status      *muos.StatusPayload
	tracker     int64
	trackerRead bool
	clockValid  bool
}

// Only wait on polls where a recent push client could disambiguate a
// suspected Wi-Fi dropout. Keep the first poll's battery and timestamp.
func (dr *deviceRuntime) expectWakeTrace(o *sleepObservation) bool {
	if !dr.cfg.Push.Enabled || !o.clockValid || dr.lastPushAt.IsZero() {
		return false
	}
	gap := o.at.Unix() - dr.state.PreSleepAt
	battery := o.status.Battery
	return time.Unix(dr.state.PreSleepAt, 0).Sub(dr.lastPushAt) <= dr.cfg.Push.FreshnessLimit.Duration &&
		battery != nil && battery.Charging != nil && *battery.Charging == 0 &&
		battery.Capacity != nil && dr.state.PreSleepBatteryPct != nil && *battery.Capacity <= *dr.state.PreSleepBatteryPct &&
		gap >= 600 && o.status.Uptime != nil && dr.state.PreSleepUptimeS > 0 && *o.status.Uptime-dr.state.PreSleepUptimeS > gap/2
}

func (e *Engine) finishSleep(ctx context.Context, dr *deviceRuntime, o *sleepObservation) []model.Event {
	events := e.evaluateSleepDrain(ctx, dr, o)
	dr.firstWakePoll = nil
	dr.state.PreSleepAt = 0
	dr.state.PreSleepBatteryPct = nil
	dr.state.PreSleepUptimeS = 0
	dr.state.PreSleepTrackerTotalS = 0
	return events
}

// wake.trace has a local timestamp without a zone. Compare it to the device's
// own clock on the first push after the gap. Never use the server's timezone.
func localWakeClock(status *muos.StatusPayload) (int64, bool) {
	switch status.Zone {
	case "UTC", "GMT":
		return status.Epoch, true
	}
	for _, layout := range []string{"-07", "-0700", "-07:00"} {
		if z, err := time.Parse(layout, status.Zone); err == nil && z.Format(layout) == status.Zone {
			_, offset := z.Zone()
			return status.Epoch + int64(offset), offset >= -12*3600 && offset <= 14*3600
		}
	}
	if status.Zone == "" || status.Zone[0] == '+' || status.Zone[0] == '-' {
		return 0, false
	}
	// Abbreviations such as CST are ambiguous. Match the displayed calendar
	// day across midnight and year boundaries, keeping the epoch's seconds.
	clock, err := time.Parse("15:04", status.Clock)
	if err != nil {
		return 0, false
	}
	utc := time.Unix(status.Epoch, 0).UTC()
	for _, day := range []time.Time{utc, utc.AddDate(0, 0, -1), utc.AddDate(0, 0, 1)} {
		if day.Format("Mon 02 Jan") == status.Day {
			local := time.Date(day.Year(), day.Month(), day.Day(), clock.Hour(), clock.Minute(), utc.Second(), 0, time.UTC)
			offset := local.Sub(utc)
			return local.Unix(), offset >= -12*time.Hour && offset <= 14*time.Hour && offset%(15*time.Minute) == 0
		}
	}
	return 0, false
}

// matchingS3 distinguishes a missing trace (legacy uptime fallback) from
// conflicting measurements, which must not be reclassified by uptime.
func (e *Engine) matchingS3(ctx context.Context, dr *deviceRuntime, o *sleepObservation, gap int64, before, after int) (*model.WakeTraceRecord, bool) {
	if !dr.cfg.Push.Enabled || !o.clockValid {
		return nil, false
	}
	localNow, ok := localWakeClock(o.status)
	if !ok {
		return nil, false
	}

	// The first status can be stale. Use the first receipt in SQLite even
	// when a retry omitted the trace or the process restarted in between.
	fresh := int64(dr.cfg.Push.FreshnessLimit.Duration / time.Second)
	since := max(dr.state.PreSleepAt+1, o.at.Unix()-fresh)
	records, err := e.store.SleepWakes(ctx, dr.cfg.ID, since, o.at.Unix()+fresh, muos.MaxWakeTraceLines+1)
	if err != nil {
		e.logger.Error("load sleep measurements failed", "device", dr.cfg.ID, "err", err)
		return nil, true
	}
	if len(records) > muos.MaxWakeTraceLines {
		return nil, true
	}

	margin := min(fresh, gap/10)
	var matched *model.WakeTraceRecord
	for i := range records {
		r := &records[i]
		tail := localNow - r.LoggedAt
		if r.LoggedAt <= 0 || tail < 0 || tail >= gap {
			continue
		}
		// Exclude unrelated short sleeps, mixed offline activity, and
		// overlapping records instead of treating the gap as a single nap.
		if matched != nil || r.ElapsedS <= 0 || r.ElapsedS > gap-tail || gap-r.ElapsedS > margin || r.KernelResidencyS == nil {
			return nil, true
		}
		residency := *r.KernelResidencyS
		if !(residency >= 0.9*float64(r.ElapsedS) && residency <= float64(r.ElapsedS)+1) {
			return nil, true
		}
		// Awake time can consume extra charge on either side of S3.
		if r.CapacityBeforePct == nil || r.CapacityAfterPct == nil ||
			*r.CapacityBeforePct > before || *r.CapacityAfterPct < after || *r.CapacityAfterPct > *r.CapacityBeforePct {
			return nil, true
		}
		matched = r
	}
	return matched, false
}
