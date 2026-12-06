package retroachievements

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/websanya/muos-observer/internal/config"
	"github.com/websanya/muos-observer/internal/gamematch"
	"github.com/websanya/muos-observer/internal/model"
)

const (
	maxAPIResponseBytes = 8 << 20 // 8 MiB response cap
	pageSize            = 500
	maxPages            = 5
	recentLimit         = 50
	maxArtDownloadsTick = 40
)

// GameStore persists RetroAchievements metadata and reads played handheld titles.
type GameStore interface {
	UpsertRAGames(ctx context.Context, games []model.RAGameRecord) error
	ListGames(ctx context.Context, deviceID string, limit int) ([]model.GameRecord, error)
}

// ArtworkCacher caches remote RetroAchievements boxart or icon thumbnails on the server.
type ArtworkCacher interface {
	HasCached(system, name string) (string, bool)
	CacheRemote(ctx context.Context, system, name, relPath, mediaBaseURL string) (string, error)
}

// flexInt decodes JSON integers or quoted numeric strings (RA Web API returns scores as strings in some endpoints).
type flexInt int

func (f *flexInt) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "" || s == "null" || s == `""` {
		*f = 0
		return nil
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		unq, err := strconv.Unquote(s)
		if err != nil {
			return err
		}
		s = strings.TrimSpace(unq)
		if s == "" {
			*f = 0
			return nil
		}
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return err
	}
	*f = flexInt(v)
	return nil
}

type completionProgressResp struct {
	Count   int                      `json:"Count"`
	Total   int                      `json:"Total"`
	Results []completionProgressItem `json:"Results"`
}

type completionProgressItem struct {
	GameID                int    `json:"GameID"`
	Title                 string `json:"Title"`
	ImageIcon             string `json:"ImageIcon"`
	ConsoleID             int    `json:"ConsoleID"`
	ConsoleName           string `json:"ConsoleName"`
	MaxPossible           int    `json:"MaxPossible"`
	NumAwarded            int    `json:"NumAwarded"`
	NumAwardedHardcore    int    `json:"NumAwardedHardcore"`
	MostRecentAwardedDate string `json:"MostRecentAwardedDate"`
	HighestAwardKind      string `json:"HighestAwardKind"`
	HighestAwardDate      string `json:"HighestAwardDate"`
}

type recentlyPlayedItem struct {
	GameID                  int     `json:"GameID"`
	Title                   string  `json:"Title"`
	ConsoleID               int     `json:"ConsoleID"`
	ConsoleName             string  `json:"ConsoleName"`
	ImageIcon               string  `json:"ImageIcon"`
	ImageBoxArt             string  `json:"ImageBoxArt"`
	LastPlayed              string  `json:"LastPlayed"`
	NumPossibleAchievements flexInt `json:"NumPossibleAchievements"`
	PossibleScore           flexInt `json:"PossibleScore"`
	NumAchieved             flexInt `json:"NumAchieved"`
	ScoreAchieved           flexInt `json:"ScoreAchieved"`
	NumAchievedHardcore     flexInt `json:"NumAchievedHardcore"`
	ScoreAchievedHardcore   flexInt `json:"ScoreAchievedHardcore"`
}

// Syncer periodically polls RetroAchievements Web API v1 and caches artwork thumbnails.
type Syncer struct {
	cfg     config.RetroAchievementsConfig
	apiKey  string
	store   GameStore
	artwork ArtworkCacher
	logger  *slog.Logger
	client  *http.Client
}

// NewSyncer constructs a RetroAchievements background syncer.
func NewSyncer(
	cfg config.RetroAchievementsConfig,
	apiKey string,
	st GameStore,
	art ArtworkCacher,
	logger *slog.Logger,
) (*Syncer, error) {
	if strings.TrimSpace(cfg.Username) == "" {
		return nil, errors.New("retroachievements username is required")
	}
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("retroachievements api key is required")
	}
	if st == nil {
		return nil, errors.New("retroachievements store is required")
	}
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	timeout := cfg.Timeout.Duration
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	return &Syncer{
		cfg:     cfg,
		apiKey:  strings.TrimSpace(apiKey),
		store:   st,
		artwork: art,
		logger:  logger,
		client: &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				DisableKeepAlives: true,
			},
			// Never follow redirects on requests that carry ?y=<apiKey> in the query string.
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

// Run executes an immediate sync and repeats every sync_interval until ctx is cancelled.
func (s *Syncer) Run(ctx context.Context) {
	if err := s.SyncOnce(ctx); err != nil && !errors.Is(err, context.Canceled) {
		s.logger.Warn("retroachievements initial sync failed", "err", scrubSecret(err, s.apiKey))
	}

	interval := s.cfg.SyncInterval.Duration
	if interval <= 0 {
		interval = 30 * time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.SyncOnce(ctx); err != nil && !errors.Is(err, context.Canceled) {
				s.logger.Warn("retroachievements periodic sync failed", "err", scrubSecret(err, s.apiKey))
			}
		}
	}
}

// SyncOnce fetches completion progress and recently played games, merges them, writes SQLite,
// and caches box art or icons for matched and recently played titles.
func (s *Syncer) SyncOnce(ctx context.Context) error {
	now := time.Now().UTC().Unix()
	merged := make(map[int]*model.RAGameRecord)

	// 1. Fetch paginated completion progress.
	for page := 0; page < maxPages; page++ {
		offset := page * pageSize
		resp, err := s.fetchCompletionProgress(ctx, pageSize, offset)
		if err != nil {
			return fmt.Errorf("completion progress page %d: %w", page, scrubSecret(err, s.apiKey))
		}
		for _, item := range resp.Results {
			if item.GameID <= 0 {
				continue
			}
			merged[item.GameID] = &model.RAGameRecord{
				RAGameID:              item.GameID,
				ConsoleID:             item.ConsoleID,
				ConsoleName:           strings.TrimSpace(item.ConsoleName),
				CanonicalSystem:       gamematch.MUOSSystemForRAConsole(item.ConsoleID),
				Title:                 strings.TrimSpace(item.Title),
				CleanTitle:            gamematch.CleanTitle(item.Title),
				IsSubset:              gamematch.IsSubsetOrHack(item.Title),
				ImageIcon:             strings.TrimSpace(item.ImageIcon),
				MaxPossible:           item.MaxPossible,
				NumAwarded:            item.NumAwarded,
				NumAwardedHardcore:    item.NumAwardedHardcore,
				HighestAwardKind:      strings.TrimSpace(item.HighestAwardKind),
				HighestAwardDate:      strings.TrimSpace(item.HighestAwardDate),
				MostRecentAwardedDate: strings.TrimSpace(item.MostRecentAwardedDate),
				SyncedAt:              now,
			}
		}
		if len(resp.Results) < pageSize || (resp.Total > 0 && offset+len(resp.Results) >= resp.Total) {
			break
		}
	}

	// 2. Fetch recently played games (carries ImageBoxArt + score breakdowns).
	recent, rerr := s.fetchRecentlyPlayed(ctx, recentLimit)
	if rerr != nil {
		s.logger.Warn("retroachievements recently played fetch failed", "err", scrubSecret(rerr, s.apiKey))
	} else {
		for _, item := range recent {
			if item.GameID <= 0 {
				continue
			}
			rec, exists := merged[item.GameID]
			if !exists {
				rec = &model.RAGameRecord{
					RAGameID:        item.GameID,
					ConsoleID:       item.ConsoleID,
					ConsoleName:     strings.TrimSpace(item.ConsoleName),
					CanonicalSystem: gamematch.MUOSSystemForRAConsole(item.ConsoleID),
					Title:           strings.TrimSpace(item.Title),
					CleanTitle:      gamematch.CleanTitle(item.Title),
					IsSubset:        gamematch.IsSubsetOrHack(item.Title),
					SyncedAt:        now,
				}
				merged[item.GameID] = rec
			}
			if item.ImageIcon != "" {
				rec.ImageIcon = strings.TrimSpace(item.ImageIcon)
			}
			if item.ImageBoxArt != "" {
				rec.ImageBoxArt = strings.TrimSpace(item.ImageBoxArt)
			}
			if item.LastPlayed != "" {
				rec.LastPlayedAt = strings.TrimSpace(item.LastPlayed)
			}
			if int(item.NumPossibleAchievements) > rec.MaxPossible {
				rec.MaxPossible = int(item.NumPossibleAchievements)
			}
			if int(item.NumAchieved) > rec.NumAwarded {
				rec.NumAwarded = int(item.NumAchieved)
			}
			if int(item.NumAchievedHardcore) > rec.NumAwardedHardcore {
				rec.NumAwardedHardcore = int(item.NumAchievedHardcore)
			}
			rec.PossibleScore = int(item.PossibleScore)
			rec.ScoreAchieved = int(item.ScoreAchieved)
			rec.ScoreAchievedHardcore = int(item.ScoreAchievedHardcore)
		}
	}

	records := make([]model.RAGameRecord, 0, len(merged))
	for _, r := range merged {
		records = append(records, *r)
	}
	if err := s.store.UpsertRAGames(ctx, records); err != nil {
		return fmt.Errorf("upsert ra_games: %w", err)
	}

	cachedCount := 0
	if s.cfg.ShouldDownloadArtwork() && s.artwork != nil {
		cachedCount = s.cacheArtworkForPlayedGames(ctx, records)
	}

	s.logger.Info("retroachievements sync completed",
		"username", s.cfg.Username,
		"ra_games", len(records),
		"artwork_downloaded", cachedCount,
	)
	return nil
}

func (s *Syncer) cacheArtworkForPlayedGames(ctx context.Context, records []model.RAGameRecord) int {
	localGames, err := s.store.ListGames(ctx, "", 1000)
	if err != nil {
		s.logger.Warn("list local games for artwork matching failed", "err", err)
	}

	type targetKey struct {
		consoleID int
		clean     string
	}
	// Map matched local games -> list of (system, name) aliases so artwork is cached under exact local keys.
	localAliases := make(map[targetKey][]struct{ sys, name string })
	for _, g := range localGames {
		cids := gamematch.RAConsoleIDs(g.System, g.GameKey)
		keys := gamematch.TitleKeys(g.Name)
		for _, cid := range cids {
			for _, tk := range keys {
				k := targetKey{consoleID: cid, clean: tk}
				localAliases[k] = append(localAliases[k], struct{ sys, name string }{g.System, g.Name})
			}
		}
	}

	downloaded := 0
	tryCache := func(sys, name string, rec model.RAGameRecord) bool {
		if sys == "" || name == "" {
			return false
		}
		if _, exists := s.artwork.HasCached(sys, name); exists {
			return false
		}
		candidates := []string{rec.ImageBoxArt, rec.ImageIcon}
		for _, rel := range candidates {
			if rel == "" {
				continue
			}
			if _, err := s.artwork.CacheRemote(ctx, sys, name, rel, s.cfg.MediaBaseURL); err == nil {
				return true
			}
		}
		return false
	}

	for _, rec := range records {
		if downloaded >= maxArtDownloadsTick || ctx.Err() != nil {
			break
		}
		if rec.ImageBoxArt == "" && rec.ImageIcon == "" {
			continue
		}
		matched := false
		for _, tk := range gamematch.TitleKeys(rec.Title) {
			if targets := localAliases[targetKey{consoleID: rec.ConsoleID, clean: tk}]; len(targets) > 0 {
				matched = true
				for _, t := range targets {
					if tryCache(t.sys, t.name, rec) {
						downloaded++
					}
				}
			}
		}
		// Also cache recently played games (which carry ImageBoxArt) under their canonical muOS system.
		if !matched && rec.ImageBoxArt != "" && rec.CanonicalSystem != "" {
			if tryCache(rec.CanonicalSystem, rec.Title, rec) {
				downloaded++
			}
		}
	}
	return downloaded
}

func (s *Syncer) fetchCompletionProgress(ctx context.Context, count, offset int) (*completionProgressResp, error) {
	q := url.Values{}
	q.Set("u", s.cfg.Username)
	q.Set("y", s.apiKey)
	q.Set("c", strconv.Itoa(count))
	q.Set("o", strconv.Itoa(offset))

	raw, err := s.getJSON(ctx, "/API/API_GetUserCompletionProgress.php", q)
	if err != nil {
		return nil, err
	}
	var out completionProgressResp
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("decode completion progress: %w", err)
	}
	return &out, nil
}

func (s *Syncer) fetchRecentlyPlayed(ctx context.Context, count int) ([]recentlyPlayedItem, error) {
	q := url.Values{}
	q.Set("u", s.cfg.Username)
	q.Set("y", s.apiKey)
	q.Set("c", strconv.Itoa(count))

	raw, err := s.getJSON(ctx, "/API/API_GetUserRecentlyPlayedGames.php", q)
	if err != nil {
		return nil, err
	}
	var out []recentlyPlayedItem
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("decode recently played: %w", err)
	}
	return out, nil
}

func (s *Syncer) getJSON(ctx context.Context, endpoint string, q url.Values) ([]byte, error) {
	fullURL := s.cfg.BaseURL + endpoint + "?" + q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, scrubSecret(err, s.apiKey)
	}
	req.Header.Set("User-Agent", "muos-observer/1.2 (+https://github.com/websanya/muos-observer)")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, scrubSecret(err, s.apiKey)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s returned HTTP %d", endpoint, resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxAPIResponseBytes+1))
	if err != nil {
		return nil, scrubSecret(err, s.apiKey)
	}
	if int64(len(raw)) > maxAPIResponseBytes {
		return nil, fmt.Errorf("GET %s exceeded %d byte limit", endpoint, maxAPIResponseBytes)
	}
	return raw, nil
}

func scrubSecret(err error, secret string) error {
	if err == nil || secret == "" {
		return err
	}
	msg := err.Error()
	clean := strings.ReplaceAll(msg, secret, "[REDACTED]")
	if esc := url.QueryEscape(secret); esc != "" && esc != secret {
		clean = strings.ReplaceAll(clean, esc, "[REDACTED]")
	}
	if clean == msg {
		return err
	}
	return errors.New(clean)
}
