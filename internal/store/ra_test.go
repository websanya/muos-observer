package store

import (
	"context"
	"testing"
	"time"

	"github.com/websanya/muos-observer/internal/model"
)

func TestRAGamesUpsertNonDestructiveAndMatching(t *testing.T) {
	st, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()

	ctx := context.Background()
	now := time.Now().UTC().Unix()

	// Seed muOS games with No-Intro / region variants.
	_ = st.UpsertGame(ctx, model.GameRecord{
		DeviceID: "rg40xxh", GameKey: "sfc/legend-of-zelda.sfc",
		Name: "Legend of Zelda, The - A Link to the Past (USA)", System: "Nintendo SNES - SFC",
		Launches: 10, TotalTimeS: 14400, LastPlayedAt: now, UpdatedAt: now,
	})
	_ = st.UpsertGame(ctx, model.GameRecord{
		DeviceID: "rg40xxh", GameKey: "gba/metroid-fusion.gba",
		Name: "Metroid Fusion", System: "Nintendo Game Boy Advance",
		Launches: 18, TotalTimeS: 64800, LastPlayedAt: now, UpdatedAt: now,
	})

	// 1. Insert RecentlyPlayed (has ImageBoxArt and scores, no HighestAwardKind).
	err = st.UpsertRAGames(ctx, []model.RAGameRecord{
		{
			RAGameID: 1001, ConsoleID: 3, ConsoleName: "SNES",
			Title: "The Legend of Zelda: A Link to the Past", ImageIcon: "/Images/1001_icon.png", ImageBoxArt: "/Images/1001_box.png",
			MaxPossible: 60, NumAwarded: 60, NumAwardedHardcore: 60,
			ScoreAchieved: 500, ScoreAchievedHardcore: 500, PossibleScore: 500,
			SyncedAt: now,
		},
		// Subset with same base title should lose to main set.
		{
			RAGameID: 9999, ConsoleID: 3, ConsoleName: "SNES",
			Title:       "The Legend of Zelda: A Link to the Past [Subset - Bonus]",
			MaxPossible: 20, NumAwarded: 20, NumAwardedHardcore: 20, SyncedAt: now,
		},
		{
			RAGameID: 2002, ConsoleID: 5, ConsoleName: "Game Boy Advance",
			Title: "Metroid Fusion", ImageBoxArt: "/Images/2002_box.png",
			MaxPossible: 52, NumAwarded: 38, NumAwardedHardcore: 38,
			HighestAwardKind: "beaten-hardcore", SyncedAt: now,
		},
	})
	if err != nil {
		t.Fatalf("UpsertRAGames 1: %v", err)
	}

	// 2. Follow up with CompletionProgress (has HighestAwardKind, empty ImageBoxArt) -> must NOT wipe ImageBoxArt or scores!
	err = st.UpsertRAGames(ctx, []model.RAGameRecord{
		{
			RAGameID: 1001, ConsoleID: 3, ConsoleName: "SNES",
			Title: "The Legend of Zelda: A Link to the Past", ImageIcon: "/Images/1001_icon.png", ImageBoxArt: "",
			MaxPossible: 60, NumAwarded: 60, NumAwardedHardcore: 60,
			HighestAwardKind: "mastered", HighestAwardDate: "2026-12-01T10:00:00Z", SyncedAt: now + 10,
		},
	})
	if err != nil {
		t.Fatalf("UpsertRAGames 2: %v", err)
	}

	recs, err := st.ListRAGames(ctx)
	if err != nil {
		t.Fatalf("ListRAGames: %v", err)
	}
	var zelda model.RAGameRecord
	for _, r := range recs {
		if r.RAGameID == 1001 {
			zelda = r
		}
	}
	if zelda.ImageBoxArt != "/Images/1001_box.png" {
		t.Fatalf("expected non-destructive merge to keep ImageBoxArt, got %q", zelda.ImageBoxArt)
	}
	if zelda.HighestAwardKind != "mastered" || zelda.ScoreAchievedHardcore != 500 {
		t.Fatalf("expected mastered + score 500, got %+v", zelda)
	}

	// 3. Wrapped must match both games and prefer main set over subset.
	wr, err := st.Wrapped(ctx, "rg40xxh")
	if err != nil {
		t.Fatalf("Wrapped: %v", err)
	}
	if wr.Achievements == nil {
		t.Fatal("expected Wrapped.Achievements to be populated")
	}
	if wr.Achievements.MatchedGames != 2 || wr.Achievements.UnlockedTotal != 98 || wr.Achievements.PossibleTotal != 112 {
		t.Fatalf("unexpected Wrapped.Achievements: %+v", wr.Achievements)
	}
	if wr.Achievements.MasteredGames != 1 || wr.Achievements.BeatenGames != 2 {
		t.Fatalf("expected 1 mastered and 2 beaten, got %+v", wr.Achievements)
	}

	var matchedZelda *model.GameAchievements
	for _, g := range wr.TopGames {
		if g.GameKey == "sfc/legend-of-zelda.sfc" {
			matchedZelda = g.Achievements
		}
	}
	if matchedZelda == nil || matchedZelda.RAGameID != 1001 {
		t.Fatalf("expected Zelda to match main RA set 1001 (not subset 9999), got %+v", matchedZelda)
	}
}
