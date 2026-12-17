package main

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Roda só com TEST_DATABASE_URL (Postgres com migrations aplicadas, ex.: o do make dev); caso contrário é pulado.
func TestPgGameDetailIsolation(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL não definida")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	s := pgStore{pool}
	var u1, u2, g1 string
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(pool.QueryRow(ctx, `INSERT INTO users (steam_id, display_name, game_details_public) VALUES ('t-iso-1','a',true) RETURNING id`).Scan(&u1))
	must(pool.QueryRow(ctx, `INSERT INTO users (steam_id, display_name, game_details_public) VALUES ('t-iso-2','b',true) RETURNING id`).Scan(&u2))
	defer pool.Exec(ctx, `DELETE FROM users WHERE id IN ($1, $2)`, u1, u2) // cascata limpa jogos, conquistas e snapshots
	must(pool.QueryRow(ctx, `INSERT INTO games (user_id, provider, external_id, name, playtime_minutes) VALUES ($1,'steam','1','G',90) RETURNING id`, u1).Scan(&g1))
	_, err = pool.Exec(ctx, `INSERT INTO achievements (game_id, api_name, name, hidden, rarity_percent, unlocked) VALUES ($1,'A','Conq',false,12.3,false)`, g1)
	must(err)
	_, err = pool.Exec(ctx, `INSERT INTO playtime_snapshots (game_id, playtime_minutes) VALUES ($1, 90)`, g1)
	must(err)

	if ok, err := s.gameOwned(ctx, u1, g1); err != nil || !ok {
		t.Fatalf("dono: %v %v", ok, err)
	}
	if ok, err := s.gameOwned(ctx, u2, g1); err != nil || ok {
		t.Fatalf("outro usuário não pode ser dono: %v %v", ok, err)
	}
	if as, err := s.listAchievements(ctx, g1); err != nil || len(as) != 1 || as[0].RarityPercent != 12.3 || as[0].UnlockedAt != nil {
		t.Fatalf("conquistas: %+v %v", as, err)
	}
	if ps, err := s.listPlaytime(ctx, g1); err != nil || len(ps) != 1 || ps[0].HoursPlayed != 1.5 {
		t.Fatalf("playtime: %+v %v", ps, err)
	}
	if gs, err := s.listGames(ctx, u2); err != nil || len(gs) != 0 {
		t.Fatalf("listGames de outro usuário: %+v %v", gs, err)
	}
}
