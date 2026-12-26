package httpserver

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/websanya/muos-observer/internal/model"
)

func makeMetricsHandler(snaps SnapshotProvider) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		snap := snaps.LatestSnapshot()
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(RenderPrometheusMetrics(snap)))
	}
}

// RenderPrometheusMetrics renders a FleetSnapshot in Prometheus 0.0.4 text format.
// High-cardinality strings (active_game, hostname, ip, ssid) are never exported as labels.
// Nullable volatile gauges are omitted while a device is offline/invalid to avoid fake zero drops.
func RenderPrometheusMetrics(snap model.FleetSnapshot) string {
	var b strings.Builder

	writeGaugeHeader(&b, "muos_observer_up", "1 if muos-observer daemon is healthy.")
	fmt.Fprintf(&b, "muos_observer_up %d\n", snap.Observer.OK)

	writeGaugeHeader(&b, "muos_observer_at_timestamp_seconds", "Unix timestamp of the latest observer snapshot.")
	fmt.Fprintf(&b, "muos_observer_at_timestamp_seconds %d\n", snap.At)

	writeGaugeHeader(&b, "muos_observer_info", "Build metadata for muos-observer.")
	fmt.Fprintf(&b, "muos_observer_info{version=%q} 1\n", escapePromLabel(snap.Observer.Version))

	ids := make([]string, 0, len(snap.Devices))
	for id := range snap.Devices {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	type sample struct {
		labels string
		val    string
	}
	series := make(map[string][]sample)
	help := make(map[string]string)
	add := func(name, desc, labels, val string) {
		help[name] = desc
		series[name] = append(series[name], sample{labels: labels, val: val})
	}
	addInt := func(name, desc, labels string, v *int) {
		if v != nil {
			add(name, desc, labels, strconv.Itoa(*v))
		}
	}
	addInt64 := func(name, desc, labels string, v *int64) {
		if v != nil {
			add(name, desc, labels, strconv.FormatInt(*v, 10))
		}
	}
	addFloat := func(name, desc, labels string, v *float64) {
		if v != nil {
			add(name, desc, labels, strconv.FormatFloat(*v, 'f', -1, 64))
		}
	}

	for _, id := range ids {
		dev := snap.Devices[id]
		devLbl := fmt.Sprintf(`device="%s",model="%s"`, escapePromLabel(dev.ID), escapePromLabel(dev.Model))
		shortLbl := fmt.Sprintf(`device="%s"`, escapePromLabel(dev.ID))

		add("muos_device_online", "1 if the handheld is currently reachable.", devLbl, strconv.Itoa(dev.Online))
		add("muos_device_valid", "1 if the latest handheld telemetry payload is fresh and valid.", devLbl, strconv.Itoa(dev.Valid))
		add("muos_device_source_clock_valid", "1 if the handheld clock is within max_clock_skew.", devLbl, strconv.Itoa(dev.SourceClockValid))
		addInt64("muos_device_last_seen_timestamp_seconds", "Unix timestamp of last verified handheld contact.", shortLbl, dev.LastSeenAt)

		if dev.Site != "" {
			siteLbl := fmt.Sprintf(`device="%s",site="%s"`, escapePromLabel(dev.ID), escapePromLabel(dev.Site))
			add("muos_device_site_info", "Current active site label for the handheld.", siteLbl, "1")
		}
		if dev.Error != nil && *dev.Error != "" {
			errLbl := fmt.Sprintf(`device="%s",error_class="%s"`, escapePromLabel(dev.ID), escapePromLabel(*dev.Error))
			add("muos_device_error_info", "Normalized collection error class when offline or stale.", errLbl, "1")
		}

		// Omit volatile hardware gauges while sleeping/invalid so charts show clean gaps instead of 0%.
		if dev.Online != 1 || dev.Valid != 1 {
			continue
		}

		v := dev.Values
		addInt("muos_device_playing", "1 if a game/content is currently running.", shortLbl, v.Playing)
		addInt64("muos_device_clock_skew_seconds", "Handheld clock offset relative to server UTC.", shortLbl, dev.ClockSkewS)

		addInt("muos_battery_percent", "Current handheld battery capacity percentage.", shortLbl, v.BatteryPercent)
		if v.BatteryVoltageMV != nil {
			volts := float64(*v.BatteryVoltageMV) / 1000.0
			addFloat("muos_battery_voltage_volts", "Current battery voltage in volts.", shortLbl, &volts)
		}
		addInt("muos_battery_charging", "1 if the battery is currently charging.", shortLbl, v.BatteryCharging)

		addInt64("muos_runtime_uptime_seconds", "Handheld OS uptime in seconds.", shortLbl, v.UptimeS)
		addFloat("muos_runtime_cpu_temp_celsius", "SoC temperature in degrees Celsius.", shortLbl, v.CPUTempC)
		if v.CPUFreqKHz != nil {
			hz := *v.CPUFreqKHz * 1000
			addInt64("muos_runtime_cpu_freq_hz", "Current CPU frequency in Hz.", shortLbl, &hz)
		}
		addFloat("muos_runtime_load1", "1-minute system load average.", shortLbl, v.Load1)
		addFloat("muos_runtime_load5", "5-minute system load average.", shortLbl, v.Load5)
		addFloat("muos_runtime_load15", "15-minute system load average.", shortLbl, v.Load15)
		addInt("muos_runtime_tasks", "Active process/task count.", shortLbl, v.Tasks)
		addInt64("muos_runtime_mem_total_bytes", "Total RAM in bytes.", shortLbl, v.MemTotalBytes)
		addInt64("muos_runtime_mem_available_bytes", "Available RAM in bytes.", shortLbl, v.MemAvailableBytes)
		addFloat("muos_runtime_mem_used_percent", "RAM usage percentage.", shortLbl, v.MemUsedPercent)

		addInt("muos_network_wifi_signal_dbm", "Wi-Fi RSSI signal strength in dBm.", shortLbl, v.WiFiSignalDBM)
		addInt("muos_network_wifi_freq_mhz", "Wi-Fi channel frequency in MHz.", shortLbl, v.WiFiFreqMHz)
		addInt64("muos_network_traffic_rx_bytes", "Cumulative received network bytes.", shortLbl, v.TrafficRxBytes)
		addInt64("muos_network_traffic_tx_bytes", "Cumulative transmitted network bytes.", shortLbl, v.TrafficTxBytes)

		addInt64("muos_power_time_on_battery_seconds", "Time elapsed on battery since unplugging.", shortLbl, v.PowerTimeOnBatteryS)
		addInt64("muos_power_off_duration_seconds", "Last shutdown-to-boot off duration in seconds.", shortLbl, v.PowerOffDurationS)
		addInt("muos_power_off_delta_percent", "Battery percentage delta across last shutdown-to-boot.", shortLbl, v.PowerOffDeltaPct)

		addFloat("muos_analytics_sleep_drain_percent", "Last measured sleep battery drop in percent.", shortLbl, v.SleepDrainPct)
		addFloat("muos_analytics_sleep_drain_rate_pct_per_hour", "Last measured sleep battery drain rate (%/h).", shortLbl, v.SleepDrainRatePctPerH)
		addFloat("muos_analytics_play_drain_rate_pct_per_hour", "Last measured active play battery drain rate (%/h).", shortLbl, v.PlayDrainRatePctPerH)
		addFloat("muos_wake_last_kernel_residency_seconds", "Kernel residency in seconds of the last wake.trace cycle.", shortLbl, v.LastWakeResidencyS)
		addFloat("muos_wake_last_average_current_ma", "Average current in mA across the last wake.trace cycle.", shortLbl, v.LastWakeCurrentMA)

		if dev.Integrity != nil {
			passed := dev.Integrity.PassedCount
			total := dev.Integrity.TotalCount
			addInt("muos_integrity_passed", "Number of passing muOS firmware integrity checks.", shortLbl, &passed)
			addInt("muos_integrity_total", "Total number of muOS firmware integrity checks.", shortLbl, &total)
		}

		for _, st := range dev.Storage {
			stLbl := fmt.Sprintf(`device="%s",mount="%s"`, escapePromLabel(dev.ID), escapePromLabel(st.Mount))
			tot, used, pct := st.TotalBytes, st.UsedBytes, st.UsedPercent
			addInt64("muos_storage_total_bytes", "Storage partition capacity in bytes.", stLbl, &tot)
			addInt64("muos_storage_used_bytes", "Storage partition used space in bytes.", stLbl, &used)
			addFloat("muos_storage_used_percent", "Storage partition usage percentage.", stLbl, &pct)
		}

		if dev.Activity != nil {
			titles, launches, totalS := dev.Activity.Titles, dev.Activity.Launches, dev.Activity.TotalTimeS
			addInt("muos_activity_titles", "Total distinct game titles recorded on the handheld.", shortLbl, &titles)
			addInt("muos_activity_launches", "Total game launches recorded on the handheld.", shortLbl, &launches)
			addInt64("muos_activity_total_time_seconds", "Cumulative total playtime in seconds.", shortLbl, &totalS)

			sysKeys := make([]string, 0, len(dev.Activity.PlaytimeBySys))
			for k := range dev.Activity.PlaytimeBySys {
				sysKeys = append(sysKeys, k)
			}
			sort.Strings(sysKeys)
			for _, k := range sysKeys {
				val := dev.Activity.PlaytimeBySys[k]
				sysLbl := fmt.Sprintf(`device="%s",system="%s"`, escapePromLabel(dev.ID), escapePromLabel(k))
				addInt64("muos_activity_system_playtime_seconds", "Cumulative playtime in seconds grouped by console system.", sysLbl, &val)
			}

			coreKeys := make([]string, 0, len(dev.Activity.PlaytimeByCore))
			for k := range dev.Activity.PlaytimeByCore {
				coreKeys = append(coreKeys, k)
			}
			sort.Strings(coreKeys)
			for _, k := range coreKeys {
				val := dev.Activity.PlaytimeByCore[k]
				coreLbl := fmt.Sprintf(`device="%s",core="%s"`, escapePromLabel(dev.ID), escapePromLabel(k))
				addInt64("muos_activity_core_playtime_seconds", "Cumulative playtime in seconds grouped by emulator core.", coreLbl, &val)
			}
		}
	}

	metricNames := make([]string, 0, len(series))
	for name := range series {
		metricNames = append(metricNames, name)
	}
	sort.Strings(metricNames)
	for _, name := range metricNames {
		writeGaugeHeader(&b, name, help[name])
		for _, s := range series[name] {
			fmt.Fprintf(&b, "%s{%s} %s\n", name, s.labels, s.val)
		}
	}

	return b.String()
}

func writeGaugeHeader(b *strings.Builder, name, desc string) {
	fmt.Fprintf(b, "# HELP %s %s\n# TYPE %s gauge\n", name, desc, name)
}

func escapePromLabel(v string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`)
	return r.Replace(v)
}
