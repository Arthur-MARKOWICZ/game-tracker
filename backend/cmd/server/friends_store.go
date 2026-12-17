package main

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s pgStore) requestFriend(ctx context.Context, me, steamID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var other string
	if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE steam_id = $1`, steamID).Scan(&other); errors.Is(err, pgx.ErrNoRows) {
		return errFriendNotFound
	} else if err != nil {
		return err
	}
	// serializa pedidos simultâneos do mesmo par, para que o cruzado não crie duas linhas pendentes
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext(least($1::text, $2::text) || greatest($1::text, $2::text)))`, me, other); err != nil {
		return err
	}
	var requester, status string
	err = tx.QueryRow(ctx, `SELECT requester_id, status FROM friendships
		WHERE (requester_id = $1 AND addressee_id = $2) OR (requester_id = $2 AND addressee_id = $1)`, me, other).Scan(&requester, &status)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		if _, err := tx.Exec(ctx, `INSERT INTO friendships (requester_id, addressee_id, status) VALUES ($1, $2, 'pending')`, me, other); err != nil {
			return err
		}
	case err != nil:
		return err
	case status == "pending" && requester == other:
		if _, err := tx.Exec(ctx, `UPDATE friendships SET status = 'accepted' WHERE requester_id = $1 AND addressee_id = $2`, other, me); err != nil {
			return err
		}
	default:
		return errFriendConflict
	}
	return tx.Commit(ctx)
}

func (s pgStore) acceptFriend(ctx context.Context, me, other string) (bool, error) {
	tag, err := s.pool.Exec(ctx, `UPDATE friendships SET status = 'accepted'
		WHERE requester_id = $2 AND addressee_id = $1 AND status = 'pending'`, me, other)
	return tag.RowsAffected() > 0, err
}

func (s pgStore) removeFriend(ctx context.Context, me, other string) (bool, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM friendships
		WHERE (requester_id = $1 AND addressee_id = $2) OR (requester_id = $2 AND addressee_id = $1)`, me, other)
	return tag.RowsAffected() > 0, err
}

func (s pgStore) queryFriends(ctx context.Context, q string, me string) ([]friendView, error) {
	rows, err := s.pool.Query(ctx, q, me)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []friendView{}
	for rows.Next() {
		var f friendView
		if err := rows.Scan(&f.ID, &f.DisplayName, &f.AvatarURL); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s pgStore) listFriends(ctx context.Context, me string) ([]friendView, error) {
	return s.queryFriends(ctx, `
		SELECT u.id, u.display_name, coalesce(u.avatar_url, '')
		FROM friendships f
		JOIN users u ON u.id = CASE WHEN f.requester_id = $1 THEN f.addressee_id ELSE f.requester_id END
		WHERE f.status = 'accepted' AND $1 IN (f.requester_id, f.addressee_id)
		ORDER BY lower(u.display_name), u.id`, me)
}

func (s pgStore) listRequests(ctx context.Context, me string) ([]friendView, []friendView, error) {
	in, err := s.queryFriends(ctx, `
		SELECT u.id, u.display_name, coalesce(u.avatar_url, '') FROM friendships f
		JOIN users u ON u.id = f.requester_id
		WHERE f.addressee_id = $1 AND f.status = 'pending' ORDER BY f.created_at, u.id`, me)
	if err != nil {
		return nil, nil, err
	}
	out, err := s.queryFriends(ctx, `
		SELECT u.id, u.display_name, coalesce(u.avatar_url, '') FROM friendships f
		JOIN users u ON u.id = f.addressee_id
		WHERE f.requester_id = $1 AND f.status = 'pending' ORDER BY f.created_at, u.id`, me)
	return in, out, err
}

func (s pgStore) areFriends(ctx context.Context, a, b string) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM friendships WHERE status = 'accepted'
		AND ((requester_id = $1 AND addressee_id = $2) OR (requester_id = $2 AND addressee_id = $1)))`, a, b).Scan(&ok)
	return ok, err
}

func (s pgStore) sharedGames(ctx context.Context, me, friend string) ([]sharedGame, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT m.id, m.provider, m.name, coalesce(m.image_url, ''),
		       m.playtime_minutes, m.completion_percent::float8, t.playtime_minutes, t.completion_percent::float8
		FROM games m
		JOIN games t ON t.provider = m.provider AND t.external_id = m.external_id AND t.user_id = $2
		WHERE m.user_id = $1 ORDER BY lower(m.name), m.id`, me, friend)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []sharedGame{}
	for rows.Next() {
		var g sharedGame
		var mm, tm int
		if err := rows.Scan(&g.GameID, &g.Provider, &g.Name, &g.ImageURL, &mm, &g.Mine.CompletionPercent, &tm, &g.Theirs.CompletionPercent); err != nil {
			return nil, err
		}
		g.Mine.HoursPlayed, g.Theirs.HoursPlayed = float64(mm)/60, float64(tm)/60
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s pgStore) compareAchievements(ctx context.Context, me, friend, gameID string) ([]achievementComparison, bool, error) {
	var theirGame string
	err := s.pool.QueryRow(ctx, `SELECT t.id FROM games m
		JOIN games t ON t.provider = m.provider AND t.external_id = m.external_id AND t.user_id = $3
		WHERE m.id = $1 AND m.user_id = $2`, gameID, me, friend).Scan(&theirGame)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	} else if err != nil {
		return nil, false, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT coalesce(m.api_name, t.api_name), coalesce(m.name, t.name), coalesce(m.description, t.description, ''),
		       coalesce(m.icon_url, t.icon_url, ''), coalesce(m.hidden, t.hidden),
		       round(coalesce(m.rarity_percent, t.rarity_percent)::numeric, 2)::float8,
		       coalesce(m.unlocked, false), m.unlocked_at, coalesce(t.unlocked, false), t.unlocked_at
		FROM (SELECT * FROM achievements WHERE game_id = $1) m
		FULL JOIN (SELECT * FROM achievements WHERE game_id = $2) t ON t.api_name = m.api_name
		ORDER BY 6, 2, 1`, gameID, theirGame)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	out := []achievementComparison{}
	for rows.Next() {
		var a achievementComparison
		if err := rows.Scan(&a.ID, &a.Name, &a.Description, &a.IconURL, &a.Hidden, &a.RarityPercent,
			&a.Mine.Unlocked, &a.Mine.UnlockedAt, &a.Theirs.Unlocked, &a.Theirs.UnlockedAt); err != nil {
			return nil, false, err
		}
		a.Mine.UnlockedAt, a.Theirs.UnlockedAt = utc(a.Mine.UnlockedAt), utc(a.Theirs.UnlockedAt)
		out = append(out, a)
	}
	return out, true, rows.Err()
}

func utc(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}
