package retroachievements

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/websanya/muos-observer/internal/artwork"
	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/model"
	"github.com/websanya/muos-observer/internal/store"
)

func makeDummyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 120, 120))
	for y := 0; y < 120; y++ {
		for x := 0; x < 120; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 45, G: 104, B: 216, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestSyncOnceMergesEndpointsAndCachesArtwork(t *testing.T) {
	const secretKey = "SUPER_SECRET_RA_KEY_999"
	coverPNG := makeDummyPNG(t)

	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("y") != secretKey {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/API/API_GetUserCompletionProgress.php":
			_, _ = w.Write([]byte(`{
				"Count": 1,
				"Total": 1,
				"Results": [
					{
						"GameID": 555,
						"Title": "Metroid Fusion",
						"ImageIcon": "/Images/055501.png",
						"ConsoleID": 5,
						"ConsoleName": "Game Boy Advance",
						"MaxPossible": 52,
						"NumAwarded": 38,
						"NumAwardedHardcore": 38,
						"MostRecentAwardedDate": "2026-12-05T19:00:00+00:00",
						"HighestAwardKind": "beaten-hardcore",
						"HighestAwardDate": "2026-12-05T19:00:00+00:00"
					}
				]
			}`))
		case "/API/API_GetUserRecentlyPlayedGames.php":
			_, _ = w.Write([]byte(`[
				{
					"GameID": 555,
					"Title": "Metroid Fusion",
					"ConsoleID": 5,
					"ConsoleName": "Game Boy Advance",
					"ImageIcon": "/Images/055501.png",
					"ImageBoxArt": "/Images/055599.png",
					"LastPlayed": "2026-12-05 19:05:00",
					"NumPossibleAchievements": 52,
					"PossibleScore": "410",
					"NumAchieved": 38,
					"ScoreAchieved": "295",
					"NumAchievedHardcore": 38,
					"ScoreAchievedHardcore": "295"
				}
			]`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer apiSrv.Close()

	mediaSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/Images/055599.png" {
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(coverPNG)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer mediaSrv.Close()

	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	ctx := context.Background()
	now := time.Now().UTC().Unix()
	_ = st.UpsertGame(ctx, model.GameRecord{
		DeviceID: "rg40xxh", GameKey: "gba/metroid-fusion.gba",
		Name: "Metroid Fusion (USA)", System: "Nintendo Game Boy Advance",
		Launches: 12, TotalTimeS: 36000, LastPlayedAt: now, UpdatedAt: now,
	})

	art, err := artwork.New(config.ArtworkConfig{MaxDownloadBytes: 4 << 20, MaxDimension: 4096, ThumbMaxEdge: 240}, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer art.Close()

	syncer, err := NewSyncer(config.RetroAchievementsConfig{
		Enabled:      true,
		Username:     "player1",
		BaseURL:      apiSrv.URL,
		MediaBaseURL: mediaSrv.URL,
		Timeout:      config.Duration{Duration: 5 * time.Second},
	}, secretKey, st, art, nil)
	if err != nil {
		t.Fatal(err)
	}

	if err := syncer.SyncOnce(ctx); err != nil {
		t.Fatalf("SyncOnce: %v", err)
	}

	// Verify SQLite merge preserved both HighestAwardKind and ImageBoxArt + string-decoded scores.
	recs, err := st.ListRAGames(ctx)
	if err != nil || len(recs) != 1 {
		t.Fatalf("expected 1 ra_game, got %d (err=%v)", len(recs), err)
	}
	if recs[0].HighestAwardKind != "beaten-hardcore" || recs[0].ImageBoxArt != "/Images/055599.png" || recs[0].ScoreAchievedHardcore != 295 {
		t.Fatalf("unexpected merged record: %+v", recs[0])
	}

	// Verify artwork cached under matched muOS title.
	id := art.ResolveID(ctx, artwork.Key{System: "Nintendo Game Boy Advance", Name: "Metroid Fusion (USA)"})
	if id == "" {
		t.Fatal("expected cached RA boxart for Metroid Fusion (USA)")
	}
	if _, ct, ok := art.Get(ctx, id); !ok || ct != "image/jpeg" {
		t.Fatalf("expected jpeg thumbnail, got ok=%v ct=%q", ok, ct)
	}
}

func TestScrubSecretHidesAPIKeyOnError(t *testing.T) {
	const secretKey = "TOP_SECRET_RA_KEY_ABC123"
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	// Closed server URL triggers *url.Error containing query string y=TOP_SECRET_RA_KEY_ABC123.
	deadSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	deadURL := deadSrv.URL
	deadSrv.Close()

	syncer, err := NewSyncer(config.RetroAchievementsConfig{
		Enabled:  true,
		Username: "player1",
		BaseURL:  deadURL,
		Timeout:  config.Duration{Duration: 2 * time.Second},
	}, secretKey, st, nil, nil)
	if err != nil {
		t.Fatal(err)
	}

	err = syncer.SyncOnce(context.Background())
	if err == nil {
		t.Fatal("expected network error")
	}
	if strings.Contains(err.Error(), secretKey) {
		t.Fatalf("API key leaked in error string: %v", err)
	}
}
