package store

import (
	"context"
	"strings"

	"github.com/websanya/muos-observer/internal/gamematch"
	"github.com/websanya/muos-observer/internal/model"
)

// UpsertRAGames merges RetroAchievements records non-destructively into SQLite ra_games.
func (s *Store) UpsertRAGames(ctx context.Context, games []model.RAGameRecord) error {
	if len(games) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.PrepareContext(ctx, `
INSERT INTO ra_games (
	ra_game_id, console_id, console_name, canonical_system, title, clean_title, is_subset,
	image_icon, image_box_art, max_possible, num_awarded, num_awarded_hardcore,
	score_achieved, score_achieved_hardcore, possible_score,
	highest_award_kind, highest_award_date, most_recent_awarded_date, last_played_at, synced_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(ra_game_id) DO UPDATE SET
	console_id = excluded.console_id,
	console_name = CASE WHEN excluded.console_name != '' THEN excluded.console_name ELSE ra_games.console_name END,
	canonical_system = CASE WHEN excluded.canonical_system != '' THEN excluded.canonical_system ELSE ra_games.canonical_system END,
	title = CASE WHEN excluded.title != '' THEN excluded.title ELSE ra_games.title END,
	clean_title = CASE WHEN excluded.clean_title != '' THEN excluded.clean_title ELSE ra_games.clean_title END,
	is_subset = excluded.is_subset,
	image_icon = CASE WHEN excluded.image_icon != '' THEN excluded.image_icon ELSE ra_games.image_icon END,
	image_box_art = CASE WHEN excluded.image_box_art != '' THEN excluded.image_box_art ELSE ra_games.image_box_art END,
	max_possible = MAX(ra_games.max_possible, excluded.max_possible),
	num_awarded = MAX(ra_games.num_awarded, excluded.num_awarded),
	num_awarded_hardcore = MAX(ra_games.num_awarded_hardcore, excluded.num_awarded_hardcore),
	score_achieved = MAX(ra_games.score_achieved, excluded.score_achieved),
	score_achieved_hardcore = MAX(ra_games.score_achieved_hardcore, excluded.score_achieved_hardcore),
	possible_score = MAX(ra_games.possible_score, excluded.possible_score),
	highest_award_kind = CASE WHEN excluded.highest_award_kind != '' THEN excluded.highest_award_kind ELSE ra_games.highest_award_kind END,
	highest_award_date = CASE WHEN excluded.highest_award_date != '' THEN excluded.highest_award_date ELSE ra_games.highest_award_date END,
	most_recent_awarded_date = CASE WHEN excluded.most_recent_awarded_date != '' THEN excluded.most_recent_awarded_date ELSE ra_games.most_recent_awarded_date END,
	last_played_at = CASE WHEN excluded.last_played_at != '' THEN excluded.last_played_at ELSE ra_games.last_played_at END,
	synced_at = MAX(ra_games.synced_at, excluded.synced_at)`)
	if err != nil {
		return err
	}
	defer func() { _ = stmt.Close() }()

	for _, g := range games {
		if g.RAGameID <= 0 {
			continue
		}
		clean := g.CleanTitle
		if clean == "" {
			clean = gamematch.CleanTitle(g.Title)
		}
		canonSys := g.CanonicalSystem
		if canonSys == "" {
			canonSys = gamematch.MUOSSystemForRAConsole(g.ConsoleID)
		}
		isSub := 0
		if g.IsSubset || gamematch.IsSubsetOrHack(g.Title) {
			isSub = 1
		}
		if _, err := stmt.ExecContext(ctx,
			g.RAGameID, g.ConsoleID, g.ConsoleName, canonSys, g.Title, clean, isSub,
			g.ImageIcon, g.ImageBoxArt, g.MaxPossible, g.NumAwarded, g.NumAwardedHardcore,
			g.ScoreAchieved, g.ScoreAchievedHardcore, g.PossibleScore,
			g.HighestAwardKind, g.HighestAwardDate, g.MostRecentAwardedDate, g.LastPlayedAt, g.SyncedAt,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListRAGames returns all persisted RetroAchievements records ordered by most recently synced.
func (s *Store) ListRAGames(ctx context.Context) ([]model.RAGameRecord, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT ra_game_id, console_id, console_name, canonical_system, title, clean_title, is_subset,
       image_icon, image_box_art, max_possible, num_awarded, num_awarded_hardcore,
       score_achieved, score_achieved_hardcore, possible_score,
       highest_award_kind, highest_award_date, most_recent_awarded_date, last_played_at, synced_at
FROM ra_games
ORDER BY num_awarded DESC, max_possible DESC, ra_game_id ASC`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]model.RAGameRecord, 0)
	for rows.Next() {
		var g model.RAGameRecord
		var isSub int
		if err := rows.Scan(
			&g.RAGameID, &g.ConsoleID, &g.ConsoleName, &g.CanonicalSystem, &g.Title, &g.CleanTitle, &isSub,
			&g.ImageIcon, &g.ImageBoxArt, &g.MaxPossible, &g.NumAwarded, &g.NumAwardedHardcore,
			&g.ScoreAchieved, &g.ScoreAchievedHardcore, &g.PossibleScore,
			&g.HighestAwardKind, &g.HighestAwardDate, &g.MostRecentAwardedDate, &g.LastPlayedAt, &g.SyncedAt,
		); err != nil {
			return nil, err
		}
		g.IsSubset = isSub != 0
		out = append(out, g)
	}
	return out, rows.Err()
}

type raIndex struct {
	byConsoleAndTitle map[raMatchKey][]model.RAGameRecord
	lastSyncAt        int64
}

type raMatchKey struct {
	consoleID int
	titleKey  string
}

func buildRAIndex(records []model.RAGameRecord) *raIndex {
	idx := &raIndex{
		byConsoleAndTitle: make(map[raMatchKey][]model.RAGameRecord, len(records)*2),
	}
	for _, r := range records {
		if r.SyncedAt > idx.lastSyncAt {
			idx.lastSyncAt = r.SyncedAt
		}
		keys := gamematch.TitleKeys(r.Title)
		if len(keys) == 0 && r.CleanTitle != "" {
			keys = []string{r.CleanTitle}
		}
		for _, k := range keys {
			mk := raMatchKey{consoleID: r.ConsoleID, titleKey: k}
			idx.byConsoleAndTitle[mk] = append(idx.byConsoleAndTitle[mk], r)
		}
	}
	return idx
}

func (idx *raIndex) match(system, gameKey, name, romPath string) *model.RAGameRecord {
	if idx == nil || len(idx.byConsoleAndTitle) == 0 {
		return nil
	}
	consoleIDs := gamematch.RAConsoleIDs(system, gameKey)
	if len(consoleIDs) == 0 {
		return nil
	}

	rawCandidates := []string{name}
	if stem := gamematch.ROMStem(romPath); stem != "" && stem != name {
		rawCandidates = append(rawCandidates, stem)
	}
	if stem := gamematch.ROMStem(gameKey); stem != "" && stem != name {
		rawCandidates = append(rawCandidates, stem)
	}

	var primaryKeys, fallbackKeys []string
	seenP := make(map[string]bool)
	seenF := make(map[string]bool)
	for _, raw := range rawCandidates {
		keys := gamematch.TitleKeys(raw)
		if len(keys) > 0 && !seenP[keys[0]] {
			seenP[keys[0]] = true
			primaryKeys = append(primaryKeys, keys[0])
		}
		for _, fk := range keys[1:] {
			if !seenF[fk] {
				seenF[fk] = true
				fallbackKeys = append(fallbackKeys, fk)
			}
		}
	}

	pickBest := func(cands []model.RAGameRecord, allowSubset bool) *model.RAGameRecord {
		var best *model.RAGameRecord
		for i := range cands {
			c := &cands[i]
			if !allowSubset && c.IsSubset {
				continue
			}
			if best == nil ||
				c.NumAwarded > best.NumAwarded ||
				(c.NumAwarded == best.NumAwarded && c.MaxPossible > best.MaxPossible) {
				best = c
			}
		}
		return best
	}

	tryPass := func(keys []string, allowSubset bool) *model.RAGameRecord {
		for _, cid := range consoleIDs {
			for _, tk := range keys {
				if hits := idx.byConsoleAndTitle[raMatchKey{consoleID: cid, titleKey: tk}]; len(hits) > 0 {
					if best := pickBest(hits, allowSubset); best != nil {
						return best
					}
				}
			}
		}
		return nil
	}

	if hit := tryPass(primaryKeys, false); hit != nil {
		return hit
	}
	if hit := tryPass(fallbackKeys, false); hit != nil {
		return hit
	}
	if hit := tryPass(primaryKeys, true); hit != nil {
		return hit
	}
	return tryPass(fallbackKeys, true)
}

func toGameAchievements(r *model.RAGameRecord) *model.GameAchievements {
	if r == nil {
		return nil
	}
	points := r.ScoreAchievedHardcore
	if r.ScoreAchieved > points {
		points = r.ScoreAchieved
	}
	return &model.GameAchievements{
		RAGameID:         r.RAGameID,
		Unlocked:         r.NumAwarded,
		UnlockedHardcore: r.NumAwardedHardcore,
		Total:            r.MaxPossible,
		PointsEarned:     points,
		PointsTotal:      r.PossibleScore,
		HighestAwardKind: r.HighestAwardKind,
		HighestAwardAt:   r.HighestAwardDate,
		LastAwardAt:      r.MostRecentAwardedDate,
	}
}

// LookupGameAchievements finds RetroAchievements progress for a single game (e.g. active_game).
func (s *Store) LookupGameAchievements(ctx context.Context, system, gameKey, name, romPath string) (*model.GameAchievements, error) {
	recs, err := s.ListRAGames(ctx)
	if err != nil || len(recs) == 0 {
		return nil, err
	}
	idx := buildRAIndex(recs)
	return toGameAchievements(idx.match(system, gameKey, name, romPath)), nil
}

// AttachGameAchievements enriches a slice of GameRecord entries in place with matched RA achievements.
func (s *Store) AttachGameAchievements(ctx context.Context, games []model.GameRecord) error {
	if len(games) == 0 {
		return nil
	}
	recs, err := s.ListRAGames(ctx)
	if err != nil || len(recs) == 0 {
		return err
	}
	idx := buildRAIndex(recs)
	for i := range games {
		g := &games[i]
		if hit := idx.match(g.System, g.GameKey, g.Name, g.Path); hit != nil {
			g.Achievements = toGameAchievements(hit)
		}
	}
	return nil
}

func (s *Store) attachWrappedAchievements(ctx context.Context, f WrappedFilter, filtered bool, out *model.WrappedSummary) error {
	recs, err := s.ListRAGames(ctx)
	if err != nil || len(recs) == 0 {
		return err
	}
	idx := buildRAIndex(recs)

	// Attach per-game achievements to TopGames.
	for i := range out.TopGames {
		g := &out.TopGames[i]
		if hit := idx.match(g.System, g.GameKey, g.Name, g.Path); hit != nil {
			g.Achievements = toGameAchievements(hit)
		}
	}

	// Aggregate across all distinct games played in the requested filter window.
	var candidates []model.GameRecord
	if !filtered {
		candidates, err = s.listAllGameIdentities(ctx, f.DeviceID)
	} else {
		candidates, err = s.listSessionGameIdentities(ctx, f)
	}
	if err != nil {
		return err
	}

	summary := &model.WrappedAchievements{
		Enabled:    true,
		LastSyncAt: idx.lastSyncAt,
	}
	seenRA := make(map[int]bool)
	for _, c := range candidates {
		hit := idx.match(c.System, c.GameKey, c.Name, c.Path)
		if hit == nil || seenRA[hit.RAGameID] {
			continue
		}
		seenRA[hit.RAGameID] = true
		summary.MatchedGames++
		summary.UnlockedTotal += hit.NumAwarded
		summary.UnlockedHardcore += hit.NumAwardedHardcore
		summary.PossibleTotal += hit.MaxPossible
		switch strings.ToLower(hit.HighestAwardKind) {
		case "mastered", "completed":
			summary.MasteredGames++
			summary.BeatenGames++
		case "beaten-hardcore", "beaten-softcore":
			summary.BeatenGames++
		}
	}
	if summary.MatchedGames > 0 {
		out.Achievements = summary
	}
	return nil
}

func (s *Store) listAllGameIdentities(ctx context.Context, deviceID string) ([]model.GameRecord, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT device_id, game_key, name, system, path FROM games WHERE (? = '' OR device_id = ?)`,
		deviceID, deviceID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []model.GameRecord
	for rows.Next() {
		var g model.GameRecord
		if err := rows.Scan(&g.DeviceID, &g.GameKey, &g.Name, &g.System, &g.Path); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s *Store) listSessionGameIdentities(ctx context.Context, f WrappedFilter) ([]model.GameRecord, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT device_id, game_key, MAX(game_name), MAX(system)
FROM sessions
WHERE (? = '' OR device_id = ?) AND (? = 0 OR start_at >= ?) AND (? = 0 OR start_at < ?)
GROUP BY device_id, game_key`, f.DeviceID, f.DeviceID, f.From, f.From, f.To, f.To)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []model.GameRecord
	for rows.Next() {
		var g model.GameRecord
		if err := rows.Scan(&g.DeviceID, &g.GameKey, &g.Name, &g.System); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}
