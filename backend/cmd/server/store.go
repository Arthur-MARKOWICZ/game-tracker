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
	var avatar *string
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, u.steam_id, u.display_name, u.avatar_url, u.game_details_public
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now()`, tokenHash).
		Scan(&u.ID, &u.SteamID, &u.DisplayName, &avatar, &u.GameDetailsPublic)
	if errors.Is(err, pgx.ErrNoRows) {
		return user{}, errNoSession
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
	return tx.Commit(ctx)
}
