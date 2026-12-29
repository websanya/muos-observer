package engine

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/websanya/muos-observer/internal/model"
	"github.com/websanya/muos-observer/internal/muos"
	"github.com/websanya/muos-observer/internal/store"
)

// Supernova includes S3 in uptime. The pushes bracket the sleep by 26s and 32s.
const supernovaWake = "2020-12-29 06:44:27 Suspend metrics: elapsed=16413s capacity=86->86(delta=0) residency=1.96 16409.49"

func TestSupernovaSleepReplay(t *testing.T) {
	stale := strings.Replace(supernovaWake, "12-29", "12-28", 1)
	for _, tc := range []struct {
		name, trace, zone string
		want              string
	}{
		{"S3", supernovaWake, "+05", model.SleepClassConfirmed},
		{"measured rate", strings.Replace(supernovaWake, "86->86(delta=0)", "86->82(delta=-4)", 1), "+05", model.SleepClassConfirmed},
		{"awake margins", strings.Replace(supernovaWake, "86->86(delta=0)", "85->84(delta=-1)", 1), "+05", model.SleepClassConfirmed},
		{"stale status", supernovaWake, "+05", model.SleepClassConfirmed},
		{"fresh retry without trace", supernovaWake, "+05", model.SleepClassConfirmed},
		{"restart after stale", supernovaWake, "+05", model.SleepClassConfirmed},
		{"hybrid poll first", supernovaWake, "+05", model.SleepClassConfirmed},
		{"play after poll", supernovaWake, "+05", model.SleepClassConfirmed},
		{"ambiguous paused uptime", supernovaWake + "\n" + strings.Replace(supernovaWake, "06:44:27", "06:44:28", 1), "+05", model.SleepClassOfflineUnknown},
		{"hybrid timeout", "", "+05", model.SleepClassOfflineUnknown},
		{"late hybrid trace", supernovaWake, "+05", model.SleepClassOfflineUnknown},
		{"abbreviation", supernovaWake, "PKT", model.SleepClassConfirmed},
		{"different charge", strings.Replace(supernovaWake, "86->86", "85->86", 1), "+05", model.SleepClassOfflineUnknown},
		{"ambiguous", supernovaWake + "\n" + strings.Replace(supernovaWake, "06:44:27", "06:44:28", 1), "+05", model.SleepClassOfflineUnknown},
		{"history and S3", stale + "\n" + supernovaWake, "+0500", model.SleepClassConfirmed},
		{"Wi-Fi only", "", "+05", model.SleepClassOfflineUnknown},
		{"old trace", stale, "+05", model.SleepClassOfflineUnknown},
		{"duplicate", supernovaWake, "+05", model.SleepClassOfflineUnknown},
		{"wrong clock", supernovaWake, "UTC", model.SleepClassOfflineUnknown},
		{"malformed zone", supernovaWake, "+05:99", model.SleepClassOfflineUnknown},
		{"skewed source", supernovaWake, "+05", model.SleepClassOfflineUnknown},
		{"below minimum", supernovaWake, "+05", model.SleepClassInsufficientData},
		{"future", strings.Replace(supernovaWake, "06:44", "06:45", 1), "+05", model.SleepClassOfflineUnknown},
		{"short S3", strings.Replace(supernovaWake, "16413s", "32s", 1), "+05", model.SleepClassOfflineUnknown},
		{"low residency", strings.Replace(supernovaWake, "16409.", "1.", 1), "+05", model.SleepClassOfflineUnknown},
		{"userspace", strings.Replace(supernovaWake, "16409.49", "0", 1), "+05", model.SleepClassOfflineUnknown},
		{"charging", supernovaWake, "+05", model.SleepClassChargingInterrupted},
		{"reboot", supernovaWake, "+05", model.SleepClassReboot},
		{"offline play", supernovaWake, "+05", model.SleepClassOfflineUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			st, err := store.Open(":memory:")
			if err != nil {
				t.Fatal(err)
			}
			defer st.Close()
			now := time.Unix(1609189828, 0).UTC()
			eng, sink := makePushOnlyReplayEngine(t, st, &now)
			det := makeReplayDetail("0000000000000000001", "02:00:00:00:00:01", "192.0.2.50", "192.0.2.1", 42500)
			before := makeReplayStatus(now.Unix(), 895, 86, 0, "192.0.2.50", nil)
			before.Device.Version = "2612_SUPERNOVA"
			det.System.Version = before.Device.Version
			tracker := []muos.TrackerEntry{{Key: "test", Name: "Test", System: "gba", TotalTime: 1000}}
			if err := eng.IngestPush(ctx, "rg40xxh", "home", before, det, tracker); err != nil {
				t.Fatal(err)
			}
			now = now.Add(4 * time.Minute)
			eng.CheckPushExpiry(ctx, "rg40xxh")
			now = time.Unix(1609206299, 0).UTC()
			after := makeReplayStatus(now.Unix(), 17366, 86, 0, "192.0.2.50", nil)
			after.Device.Version = before.Device.Version
			after.Zone, after.Day, after.Clock = tc.zone, "Tue 29 Dec", "06:44"
			records := muos.ParseWakeTraceRaw(tc.trace)
			switch tc.name {
			case "stale status", "fresh retry without trace", "restart after stale":
				if err := eng.IngestPushWithWakeTrace(ctx, "rg40xxh", "home", "", before, det, tracker, records); err != nil {
					t.Fatal(err)
				}
				if tc.name == "restart after stale" {
					eng, sink = makePushOnlyReplayEngine(t, st, &now)
				}
				if tc.name != "stale status" {
					records = nil
				}
			case "ambiguous paused uptime":
				*after.Uptime = 950
			case "measured rate", "awake margins":
				*after.Battery.Capacity = 82
			case "skewed source":
				after.Epoch += 65
			case "below minimum":
				eng.cfg.Analytics.SleepDrain.MinDuration.Duration = 16430 * time.Second
			case "hybrid poll first", "hybrid timeout", "late hybrid trace", "play after poll":
				dr := eng.devices["rg40xxh"]
				dr.cfg.WebDashboard.Enabled = true
				poll := func() {
					s := *after
					s.Epoch = now.Unix()
					dr.mu.Lock()
					defer dr.mu.Unlock()
					eng.applyOnlineLocked(ctx, dr, now, "home", &s, det, false, func(bool) ([]muos.TrackerEntry, bool) {
						return tracker, true
					}, time.Minute, 3*time.Minute)
				}
				poll()
				if tc.name == "play after poll" {
					tracker[0].TotalTime += 90
					now = now.Add(90 * time.Second)
				}
				if tc.name == "hybrid timeout" {
					now = now.Add(4 * time.Minute)
					poll()
				} else if tc.name == "late hybrid trace" {
					now = now.Add(4 * time.Minute)
				} else {
					now = now.Add(15 * time.Second)
				}
				after.Epoch = now.Unix()
			case "duplicate":
				records[0].DeviceID = "rg40xxh"
				if _, err := st.UpsertWakeTrace(ctx, records[0]); err != nil {
					t.Fatal(err)
				}
			case "charging":
				*after.Battery.Charging = 1
			case "reboot":
				*after.Uptime = 10
			case "offline play":
				tracker[0].TotalTime += 300
			}
			if err := eng.IngestPushWithWakeTrace(ctx, "rg40xxh", "home", "", after, det, tracker, records); err != nil {
				t.Fatal(err)
			}
			lab, err := st.BatteryLab(ctx, "rg40xxh")
			if err != nil {
				t.Fatal(err)
			}
			if tc.want != model.SleepClassConfirmed {
				if lab.ValidSamples != 0 || len(lab.ExcludedIntervals) != 1 || lab.ExcludedIntervals[0].Classification != tc.want || lab.ExcludedIntervals[0].SleepDurationS != 16471 {
					t.Fatalf("want %s, got %+v", tc.want, lab)
				}
				return
			}
			if lab.ValidSamples != 1 || lab.TotalValidSleepS != 16413 || len(lab.ExcludedIntervals) != 0 {
				t.Fatalf("missing measured sleep: %+v", lab)
			}
			night := lab.Last7Nights[0]
			wantBefore, wantAfter, wantRate := 86, 86, 0.0
			if tc.name == "measured rate" {
				wantAfter, wantRate = 82, 0.88
			}
			if tc.name == "awake margins" {
				wantBefore, wantAfter, wantRate = 85, 84, 0.22
			}
			if night.Classification != tc.want || night.BatteryBeforePct != wantBefore || night.BatteryAfterPct != wantAfter || night.DrainRatePctPerH != wantRate {
				t.Fatalf("wrong sleep: %+v", night)
			}
			for _, event := range sink.events {
				if event.Event == "sleep_drain_measured" && event.Payload["sleep_duration_s"] == int64(16413) {
					return
				}
			}
			t.Fatal("missing measured duration in event")
		})
	}
}
