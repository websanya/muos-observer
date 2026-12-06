package store

import (
	"context"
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
