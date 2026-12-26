package httpserver

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/model"
)

type stubSnaps struct{ snap model.FleetSnapshot }

func (s stubSnaps) LatestSnapshot() model.FleetSnapshot { return s.snap }

func TestPrometheusMetricsExpositionAndCardinalitySafety(t *testing.T) {
	bat, chg, playing, wifi := 74, 0, 1, -48
	temp, sleepRate := 49.5, 0.42
	wakeResidency, wakeCurrent := 591.4, 582.8
	up, skew, seen := int64(3600), int64(-2), int64(1796376080)
	game, host, ip, ssid := "Secret RPG Title", "muos-priv01", "192.0.2.50", "PrivateHomeWiFi"
	offErr := "offline_timeout"

	snap := model.FleetSnapshot{
		SchemaVersion: 1,
		At:            1796376080,
		Observer:      model.ObserverInfo{OK: 1, Version: "1.1.0"},
		Devices: map[string]model.DeviceSnapshot{
			"rg40xxh": {
				ID: "rg40xxh", Name: "RG40XX H", Model: "rg40xx-h",
				Online: 1, Valid: 1, SourceClockValid: 1,
				ClockSkewS: &skew, LastSeenAt: &seen, Site: "home",
				Values: model.DeviceValues{
					BatteryPercent: &bat, BatteryCharging: &chg, Playing: &playing,
					CPUTempC: &temp, UptimeS: &up, WiFiSignalDBM: &wifi,
					SleepDrainRatePctPerH: &sleepRate,
					LastWakeResidencyS:    &wakeResidency, LastWakeCurrentMA: &wakeCurrent,
					ActiveGame:            &game, Hostname: &host, DeviceIP: &ip, WiFiSSID: &ssid,
				},
				Storage:  []model.StorageSnapshot{{Label: "SD1", Mount: "/mnt/mmc", TotalBytes: 1000, UsedBytes: 400, UsedPercent: 40}},
				Activity: &model.ActivitySummary{Titles: 10, Launches: 30, TotalTimeS: 7200, PlaytimeBySys: map[string]int64{"Nintendo Game Boy Advance": 5000}},
			},
			"sleeping": {
				ID: "sleeping", Name: "Sleeping Unit", Model: "rg35xx-sp",
				Online: 0, Valid: 0, LastSeenAt: &seen, Error: &offErr,
				Values: model.DeviceValues{
					BatteryPercent:     &bat,
					LastWakeResidencyS: &wakeResidency,
					LastWakeCurrentMA:  &wakeCurrent,
				},
			},
		},
	}

	srv, err := New(config.HTTPSinkConfig{
		Enabled: true,
		Listen:  "127.0.0.1:0",
		Metrics: config.HTTPFeatureConfig{Enabled: true},
	}, nil, stubSnaps{snap: snap}, nil, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("unexpected content-type %q", ct)
	}

	body := rec.Body.String()
	for _, want := range []string{
		`muos_observer_up 1`,
		`muos_device_online{device="rg40xxh",model="rg40xx-h"} 1`,
		`muos_device_online{device="sleeping",model="rg35xx-sp"} 0`,
		`muos_device_error_info{device="sleeping",error_class="offline_timeout"} 1`,
		`muos_battery_percent{device="rg40xxh"} 74`,
		`muos_runtime_cpu_temp_celsius{device="rg40xxh"} 49.5`,
		`muos_analytics_sleep_drain_rate_pct_per_hour{device="rg40xxh"} 0.42`,
		// Wake gauges export with ONLY the device label (no irq / sleep-mode labels).
		`muos_wake_last_kernel_residency_seconds{device="rg40xxh"} 591.4`,
		`muos_wake_last_average_current_ma{device="rg40xxh"} 582.8`,
		`muos_activity_system_playtime_seconds{device="rg40xxh",system="Nintendo Game Boy Advance"} 5000`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing expected metric line %q", want)
		}
	}

	// Sleeping device must NOT emit volatile hardware metrics (avoids fake 0% drops).
	if strings.Contains(body, `muos_battery_percent{device="sleeping"}`) {
		t.Error("offline device must not emit volatile battery_percent metric")
	}
	if strings.Contains(body, `muos_wake_last_kernel_residency_seconds{device="sleeping"}`) {
		t.Error("offline device must not emit wake residency metric")
	}

	// High-cardinality / PII fields must NEVER appear in Prometheus labels.
	for _, forbidden := range []string{game, host, ip, ssid} {
		if strings.Contains(body, forbidden) {
			t.Errorf("forbidden high-cardinality/PII value %q leaked into /metrics", forbidden)
		}
	}
}
