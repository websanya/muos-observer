package store

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/websanya/muos-observer/internal/model"
)

func TestWrappedAllTimeAndPeriodFiltering(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()

	ctx := context.Background()

	// Legacy pre-Andromeda game with cumulative playtime only (zero rows in sessions).
	if err := st.UpsertGame(ctx, model.GameRecord{
		DeviceID: "rg40xxh", GameKey: "fc/battletoads.nes", Name: "Battletoads",
		System: "Nintendo NES - Famicom", Launches: 5, TotalTimeS: 3600, LongestSessS: 1200, UpdatedAt: 100,
	}); err != nil {
		t.Fatalf("upsert legacy: %v", err)
	}
	// Modern Andromeda game with sessions across two years.
	if err := st.UpsertGame(ctx, model.GameRecord{
		DeviceID: "rg40xxh", GameKey: "gba/minish.gba", Name: "Zelda Minish Cap",
		System: "Nintendo Game Boy Advance", Launches: 3, TotalTimeS: 5400, LongestSessS: 2400,
		LastCore: "mgba", LastRuntime: "retroarch", UpdatedAt: 200,
	}); err != nil {
		t.Fatalf("upsert modern: %v", err)
	}

	t2025 := time.Date(2025, 6, 15, 12, 0, 0, 0, time.UTC).Unix()
	t2026 := time.Date(2026, 3, 10, 20, 0, 0, 0, time.UTC).Unix()
	t2026b := time.Date(2026, 4, 2, 18, 0, 0, 0, time.UTC).Unix()

	for _, s := range []model.SessionRecord{
		{DeviceID: "rg40xxh", GameKey: "gba/minish.gba", GameName: "Zelda Minish Cap", System: "Nintendo Game Boy Advance",
			StartAt: t2025, EndAt: t2025 + 1800, LengthS: 1800, Core: "mgba", Runtime: "retroarch", Site: "office", Suspends: 1, Origin: "tracker", RecordedAt: t2025 + 1800},
		{DeviceID: "rg40xxh", GameKey: "gba/minish.gba", GameName: "Zelda Minish Cap", System: "Nintendo Game Boy Advance",
			StartAt: t2026, EndAt: t2026 + 2400, LengthS: 2400, Core: "mgba", Runtime: "retroarch", Site: "home", Suspends: 2, Origin: "tracker", RecordedAt: t2026 + 2400},
		{DeviceID: "rg40xxh", GameKey: "gba/minish.gba", GameName: "Zelda Minish Cap", System: "Nintendo Game Boy Advance",
			StartAt: t2026b, EndAt: t2026b + 1200, LengthS: 1200, Core: "mgba", Runtime: "retroarch", Site: "home", Suspends: 1, Origin: "tracker", RecordedAt: t2026b + 1200},
	} {
		if _, err := st.InsertSessionIfNew(ctx, s); err != nil {
			t.Fatalf("insert session: %v", err)
		}
	}

	if err := st.InsertSleepDrain(ctx, model.SleepDrainRecord{
		DeviceID: "rg40xxh", MeasuredAt: t2026 + 3600, Site: "home",
		SleepDurationS: 7200, BatteryBeforePct: 80, BatteryAfterPct: 79, DrainPct: 1, DrainRatePctPerH: 0.50,
	}); err != nil {
		t.Fatalf("insert sleep drain: %v", err)
	}

	// All-time includes legacy game totals + sleep drain.
	all, err := st.Wrapped(ctx, "rg40xxh")
	if err != nil {
		t.Fatalf("Wrapped all: %v", err)
	}
	if all.SessionHistoryOnly {
		t.Fatal("expected SessionHistoryOnly=false for all-time")
	}
	if all.TotalTitles != 2 || all.TotalPlaytimeS != 9000 || all.LongestSessionS != 2400 || all.TotalSuspends != 4 {
		t.Fatalf("unexpected all-time summary: %+v", all)
	}
	if all.FavoriteSite != "home" || all.AvgSleepDrainPctPerH == nil || *all.AvgSleepDrainPctPerH != 0.50 {
		t.Fatalf("expected favorite_site=home and avg_sleep_drain=0.50, got site=%q drain=%v", all.FavoriteSite, all.AvgSleepDrainPctPerH)
	}

	// 2026 period filter queries sessions only and sets SessionHistoryOnly=true.
	from2026 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).Unix()
	to2027 := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC).Unix()
	y2026, err := st.WrappedFiltered(ctx, WrappedFilter{DeviceID: "rg40xxh", Period: "year", From: from2026, To: to2027})
	if err != nil {
		t.Fatalf("WrappedFiltered 2026: %v", err)
	}
	if !y2026.SessionHistoryOnly {
		t.Fatal("expected SessionHistoryOnly=true for period-filtered query")
	}
	if y2026.TotalTitles != 1 || y2026.SessionCount != 2 || y2026.TotalPlaytimeS != 3600 || y2026.TotalSuspends != 3 {
		t.Fatalf("unexpected 2026 summary: %+v", y2026)
	}
	if y2026.SleepDrainSamples != 1 || y2026.FavoriteSite != "home" {
		t.Fatalf("unexpected 2026 drain/site: %+v", y2026)
	}
}

func TestWakeTraceUpsertAndBatteryLab(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()

	ctx := context.Background()
	wakeInt := func(v int) *int { return &v }
	wakeFloat := func(v float64) *float64 { return &v }

	// 1. kernel_s3 record stored without wake_sources/fired_irqs -> new row.
	kernel := model.WakeTraceRecord{
		DeviceID: "rg40xxh", Site: "home",
		LoggedAt: 1796376000, LoggedAtText: "2026-12-20 03:14:07", ElapsedS: 593,
		CapacityBeforePct: wakeInt(80), CapacityAfterPct: wakeInt(79),
		SleepMode: model.SleepModeKernelS3, RecordedAt: 1796376001,
	}
	isNew, err := st.UpsertWakeTrace(ctx, kernel)
	if err != nil {
		t.Fatalf("upsert kernel_s3: %v", err)
	}
	if !isNew {
		t.Fatal("expected isNew=true for first kernel_s3 upsert")
	}

	// 2. Same natural key WITH wake details -> backfill update, not a new row.
	kernel.WakeSources = "rtc"
	kernel.FiredIRQs = []string{"275:rtc"}
	isNew, err = st.UpsertWakeTrace(ctx, kernel)
	if err != nil {
		t.Fatalf("upsert kernel_s3 backfill: %v", err)
	}
	if isNew {
		t.Fatal("expected isNew=false for repeated natural key")
	}
	latest, err := st.LatestWakeTrace(ctx, "rg40xxh")
	if err != nil {
		t.Fatalf("LatestWakeTrace: %v", err)
	}
	if latest == nil || latest.WakeSources != "rtc" || len(latest.FiredIRQs) != 1 || latest.FiredIRQs[0] != "275:rtc" {
		t.Fatalf("expected backfilled wake_sources/fired_irqs, got %+v", latest)
	}

	// 3. Two userspace records: long (>=60s) and short (<60s).
	if _, err := st.UpsertWakeTrace(ctx, model.WakeTraceRecord{
		DeviceID: "rg40xxh", LoggedAt: 1796379600, LoggedAtText: "2026-12-20 04:14:07", ElapsedS: 593,
		AverageCurrentMA: wakeFloat(582.8), SleepMode: model.SleepModeUserspace, RecordedAt: 1796379601,
	}); err != nil {
		t.Fatalf("upsert userspace long: %v", err)
	}
	if _, err := st.UpsertWakeTrace(ctx, model.WakeTraceRecord{
		DeviceID: "rg40xxh", LoggedAt: 1796383200, LoggedAtText: "2026-12-20 05:14:07", ElapsedS: 25,
		AverageCurrentMA: wakeFloat(999.0), SleepMode: model.SleepModeUserspace, RecordedAt: 1796383201,
	}); err != nil {
		t.Fatalf("upsert userspace short: %v", err)
	}

	lab, err := st.BatteryLab(ctx, "rg40xxh")
	if err != nil {
		t.Fatalf("BatteryLab: %v", err)
	}
	if lab.KernelS3Sessions != 1 || lab.UserspaceSessions != 2 || len(lab.WakeEvents) != 3 {
		t.Fatalf("unexpected session counts: kernel_s3=%d userspace=%d wake_events=%d",
			lab.KernelS3Sessions, lab.UserspaceSessions, len(lab.WakeEvents))
	}
	// Median must exclude the short (<60s) 999.0mA session -> only 582.8 contributes.
	if lab.MedianWakeCurrentMA == nil || math.Abs(*lab.MedianWakeCurrentMA-582.8) > 1e-9 {
		t.Fatalf("expected median 582.8 (short session excluded), got %v", lab.MedianWakeCurrentMA)
	}
}
