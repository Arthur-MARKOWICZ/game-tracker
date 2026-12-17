package main

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errNoSession = errors.New("no valid session")

type user struct {
	ID                string `json:"id"`
	SteamID           string `json:"steamId"`
	DisplayName       string `json:"displayName"`
	AvatarURL         string `json:"avatarUrl,omitempty"`
	GameDetailsPublic bool   `json:"gameDetailsPublic"`
	RAUsername        string `json:"retroachievementsUsername,omitempty"`
	XboxXUID          string `json:"-"`
	XboxGamertag      string `json:"xboxGamertag,omitempty"`
}

type userStore interface {
	upsertUser(ctx context.Context, steamID string, p steamProfile) (user, error)
	createSession(ctx context.Context, tokenHash []byte, userID string, expires time.Time) error
	userBySession(ctx context.Context, tokenHash []byte) (user, error) // errNoSession se ausente ou vencida
	deleteSession(ctx context.Context, tokenHash []byte) error
}

type pgStore struct{ pool *pgxpool.Pool }

func (s pgStore) upsertUser(ctx context.Context, steamID string, p steamProfile) (user, error) {
	u := user{SteamID: steamID}
	var avatar *string
	err := s.pool.QueryRow(ctx, `
		INSERT INTO users (steam_id, display_name, avatar_url, game_details_public)
		VALUES ($1, $2, NULLIF($3, ''), $4)
		ON CONFLICT (steam_id) DO UPDATE
		SET display_name = EXCLUDED.display_name, avatar_url = EXCLUDED.avatar_url, game_details_public = EXCLUDED.game_details_public
		RETURNING id, display_name, avatar_url, game_details_public`,
		steamID, p.displayName, p.avatarURL, p.gameDetailsPublic).Scan(&u.ID, &u.DisplayName, &avatar, &u.GameDetailsPublic)
	if avatar != nil {
		u.AvatarURL = *avatar
	}
	return u, err
}

func (s pgStore) createSession(ctx context.Context, tokenHash []byte, userID string, expires time.Time) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`, tokenHash, userID, expires)
	return err
}

func (s pgStore) userBySession(ctx context.Context, tokenHash []byte) (user, error) {
	var u user
	var avatar, ra, xuid, gt *string
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, u.steam_id, u.display_name, u.avatar_url, u.game_details_public, u.retroachievements_username, u.xbox_xuid, u.xbox_gamertag
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now()`, tokenHash).
		Scan(&u.ID, &u.SteamID, &u.DisplayName, &avatar, &u.GameDetailsPublic, &ra, &xuid, &gt)
	if errors.Is(err, pgx.ErrNoRows) {
		return user{}, errNoSession
	}
	if ra != nil {
		u.RAUsername = *ra
	}
	if xuid != nil && gt != nil {
		u.XboxXUID, u.XboxGamertag = *xuid, *gt
	}
	if avatar != nil {
		u.AvatarURL = *avatar
	}
	return u, err
}

func (s pgStore) deleteSession(ctx context.Context, tokenHash []byte) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}

// shortcut: jogos que saíram da conta ficam no banco; limpar quando isso importar.
func (s pgStore) upsertGames(ctx context.Context, userID, provider string, games []game) error {
	if len(games) == 0 {
		return nil
	}
	b := &pgx.Batch{}
	for _, g := range games {
		b.Queue(`
			INSERT INTO games (user_id, provider, external_id, name, image_url, playtime_minutes, playtime_2weeks_minutes)
			VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6, $7)
			ON CONFLICT (user_id, provider, external_id) DO UPDATE
			SET name = EXCLUDED.name, image_url = EXCLUDED.image_url, playtime_minutes = EXCLUDED.playtime_minutes,
			    playtime_2weeks_minutes = EXCLUDED.playtime_2weeks_minutes, updated_at = now()`,
			userID, provider, g.externalID, g.name, g.imageURL, g.playtimeMinutes, g.playtime2WeeksMinutes)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	res := tx.SendBatch(ctx, b)
	for range games {
		if _, err := res.Exec(); err != nil {
			res.Close()
			return err
		}
	}
	if err := res.Close(); err != nil {
		return err
	}
	// Só a Steam informa tempo; o RA não ganha snapshots.
	// shortcut: um snapshot por jogo a cada sync, sem poda; compactar quando a tabela passar de milhões de linhas.
	ids := make([]string, len(games))
	for i, g := range games {
		ids[i] = g.externalID
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO playtime_snapshots (game_id, playtime_minutes)
		SELECT id, playtime_minutes FROM games WHERE user_id = $1 AND provider = $2 AND external_id = ANY($3) AND provider = 'steam'`,
		userID, provider, ids); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s pgStore) allUsers(ctx context.Context) ([]user, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, steam_id, coalesce(retroachievements_username, ''), coalesce(xbox_xuid, '') FROM users`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var us []user
	for rows.Next() {
		var u user
		if err := rows.Scan(&u.ID, &u.SteamID, &u.RAUsername, &u.XboxXUID); err != nil {
			return nil, err
		}
		us = append(us, u)
	}
	return us, rows.Err()
}

// Sem conquistas gravadas primeiro: com a cota do OpenXBL (429) o sync é parcial e, sem isso, os mesmos títulos ocupariam toda rodada.
// shortcut: jogo realmente sem conquistas também vai na frente e gasta uma requisição por rodada; guardar data do último sync se pesar.
// playedGameIDs lista os jogos a consultar: na Steam, os com tempo registrado; nas demais plataformas, todos.
// shortcut: jogo Steam com 0 minutos é ignorado; revisar se aparecer conquista nesses jogos.
func (s pgStore) playedGameIDs(ctx context.Context, userID, provider string) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT external_id FROM games WHERE user_id = $1 AND provider = $2 AND (playtime_minutes > 0 OR provider <> 'steam')
		ORDER BY achievements_total, name`, userID, provider)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// shortcut: conquistas removidas pela Steam ficam no banco; limpar quando importar.
func (s pgStore) upsertAchievements(ctx context.Context, userID, provider, externalGameID string, as []achievement) error {
	unlocked := 0
	for _, a := range as {
		if a.unlocked {
			unlocked++
		}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var gameID string
	err = tx.QueryRow(ctx, `
		UPDATE games SET achievements_unlocked = $4, achievements_total = $5, completion_percent = $6
		WHERE user_id = $1 AND provider = $2 AND external_id = $3 RETURNING id`,
		userID, provider, externalGameID, unlocked, len(as), completion(unlocked, len(as))).Scan(&gameID)
	if err != nil {
		return err
	}
	b := &pgx.Batch{}
	for _, a := range as {
		b.Queue(`
			INSERT INTO achievements (game_id, api_name, name, description, icon_url, hidden, rarity_percent, unlocked, unlocked_at)
			VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6, $7, $8, $9)
			ON CONFLICT (game_id, api_name) DO UPDATE
			SET name = EXCLUDED.name, description = EXCLUDED.description, icon_url = EXCLUDED.icon_url, hidden = EXCLUDED.hidden,
			    rarity_percent = EXCLUDED.rarity_percent, unlocked = EXCLUDED.unlocked, unlocked_at = EXCLUDED.unlocked_at`,
			gameID, a.apiName, a.name, a.description, a.iconURL, a.hidden, a.rarityPercent, a.unlocked, a.unlockedAt)
	}
	res := tx.SendBatch(ctx, b)
	for range as {
		if _, err := res.Exec(); err != nil {
			res.Close()
			return err
		}
	}
	if err := res.Close(); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s pgStore) weeklyMaxes(ctx context.Context, userID string) ([]weekMax, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT g.id, date_trunc('week', p.captured_at AT TIME ZONE 'UTC'), max(p.playtime_minutes)
		FROM playtime_snapshots p JOIN games g ON g.id = p.game_id
		WHERE g.user_id = $1
		GROUP BY g.id, 2`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []weekMax
	for rows.Next() {
		var m weekMax
		if err := rows.Scan(&m.gameID, &m.weekStart, &m.minutes); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s pgStore) topGames(ctx context.Context, userID string, limit int) ([]topGame, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, coalesce(image_url, ''), playtime_minutes
		FROM games WHERE user_id = $1 AND playtime_minutes > 0
		ORDER BY playtime_minutes DESC, name LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []topGame
	for rows.Next() {
		var g topGame
		var m int
		if err := rows.Scan(&g.ID, &g.Name, &g.ImageURL, &m); err != nil {
			return nil, err
		}
		g.Hours = float64(m) / 60
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s pgStore) listGames(ctx context.Context, userID string) ([]gameView, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, provider, name, coalesce(image_url, ''), playtime_minutes, playtime_2weeks_minutes,
		       achievements_unlocked, achievements_total, completion_percent::float8
		FROM games WHERE user_id = $1 ORDER BY lower(name), id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []gameView{}
	for rows.Next() {
		var g gameView
		var total, recent int
		if err := rows.Scan(&g.ID, &g.Provider, &g.Name, &g.ImageURL, &total, &recent,
			&g.AchievementsUnlocked, &g.AchievementsTotal, &g.CompletionPercent); err != nil {
			return nil, err
		}
		g.HoursPlayed, g.PlayingNow = hoursAndPlaying(total, recent)
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s pgStore) gameOwned(ctx context.Context, userID, gameID string) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM games WHERE id = $1 AND user_id = $2)`, gameID, userID).Scan(&ok)
	return ok, err
}

func (s pgStore) listAchievements(ctx context.Context, gameID string) ([]achievementView, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT api_name, name, description, coalesce(icon_url, ''), unlocked, unlocked_at, hidden,
		       round(rarity_percent::numeric, 2)::float8
		FROM achievements WHERE game_id = $1 ORDER BY name, api_name`, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []achievementView
	for rows.Next() {
		var a achievementView
		if err := rows.Scan(&a.ID, &a.Name, &a.Description, &a.IconURL, &a.Unlocked, &a.UnlockedAt, &a.Hidden, &a.RarityPercent); err != nil {
			return nil, err
		}
		if a.UnlockedAt != nil {
			t := a.UnlockedAt.UTC()
			a.UnlockedAt = &t
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// shortcut: devolve todos os snapshots (~1.460/ano por jogo com sync de 6h); paginar ou decimar se pesar.
func (s pgStore) listPlaytime(ctx context.Context, gameID string) ([]playtimePoint, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT captured_at, playtime_minutes FROM playtime_snapshots
		WHERE game_id = $1 ORDER BY captured_at, id`, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []playtimePoint
	for rows.Next() {
		var p playtimePoint
		var m int
		if err := rows.Scan(&p.CapturedAt, &m); err != nil {
			return nil, err
		}
		p.CapturedAt, p.HoursPlayed = p.CapturedAt.UTC(), float64(m)/60
		out = append(out, p)
	}
	return out, rows.Err()
}
