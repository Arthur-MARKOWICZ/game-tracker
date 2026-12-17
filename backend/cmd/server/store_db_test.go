package main

import (
	"context"
	"errors"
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

func TestPgRetroAchievements(t *testing.T) {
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
	old := tokens
	tokens = tokenCipher{key: make([]byte, 32)}
	defer func() { tokens = old }()
	var uid string
	if err := pool.QueryRow(ctx, `INSERT INTO users (steam_id, display_name, game_details_public) VALUES ('t-ra-1','a',true) RETURNING id`).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	defer pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, uid)

	if err := s.connectRA(ctx, uid, "alice", "KEY"); err != nil {
		t.Fatal(err)
	}
	if k, err := s.token(ctx, uid, raProvider); err != nil || k != "KEY" {
		t.Fatalf("chave: %q %v", k, err)
	}
	us, err := s.allUsers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, u := range us {
		if u.ID == uid {
			found = u.RAUsername == "alice"
		}
	}
	if !found {
		t.Fatal("allUsers não trouxe o username RA")
	}

	if err := s.upsertGames(ctx, uid, raProvider, []game{{externalID: "1", name: "Sonic"}}); err != nil {
		t.Fatal(err)
	}
	if err := s.upsertGames(ctx, uid, "steam", []game{{externalID: "9", name: "S", playtimeMinutes: 60}}); err != nil {
		t.Fatal(err)
	}
	var n int
	pool.QueryRow(ctx, `SELECT count(*) FROM playtime_snapshots p JOIN games g ON g.id = p.game_id WHERE g.user_id = $1 AND g.provider = $2`, uid, raProvider).Scan(&n)
	if n != 0 {
		t.Errorf("RA não deve ter snapshots, tem %d", n)
	}
	pool.QueryRow(ctx, `SELECT count(*) FROM playtime_snapshots p JOIN games g ON g.id = p.game_id WHERE g.user_id = $1 AND g.provider = 'steam'`, uid).Scan(&n)
	if n != 1 {
		t.Errorf("Steam deve ter 1 snapshot, tem %d", n)
	}
	if ids, err := s.playedGameIDs(ctx, uid, raProvider); err != nil || len(ids) != 1 {
		t.Errorf("playedGameIDs RA com 0 minutos: %v %v", ids, err)
	}

	// trocar de conta apaga os jogos da anterior; reconectar a mesma não apaga
	if err := s.connectRA(ctx, uid, "alice", "KEY"); err != nil {
		t.Fatal(err)
	}
	if gs, _ := s.listGames(ctx, uid); len(gs) != 2 {
		t.Errorf("mesma conta: jogos devem ficar: %d", len(gs))
	}
	if err := s.connectRA(ctx, uid, "bob", "KEY2"); err != nil {
		t.Fatal(err)
	}
	if gs, _ := s.listGames(ctx, uid); len(gs) != 1 || gs[0].Provider != "steam" {
		t.Errorf("outra conta: só a Steam deve ficar: %+v", gs)
	}

	if err := s.disconnectRA(ctx, uid); err != nil {
		t.Fatal(err)
	}
	if _, err := s.token(ctx, uid, raProvider); !errors.Is(err, errNoToken) {
		t.Errorf("token deveria sumir: %v", err)
	}
	var ra *string
	pool.QueryRow(ctx, `SELECT retroachievements_username FROM users WHERE id = $1`, uid).Scan(&ra)
	if ra != nil {
		t.Errorf("username deveria sumir: %v", *ra)
	}
	if gs, _ := s.listGames(ctx, uid); len(gs) != 1 {
		t.Errorf("jogos devem continuar: %d", len(gs))
	}
}

func TestStoreXbox(t *testing.T) {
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
	old := tokens
	tokens = tokenCipher{key: make([]byte, 32)}
	defer func() { tokens = old }()
	var uid string
	if err := pool.QueryRow(ctx, `INSERT INTO users (steam_id, display_name, game_details_public) VALUES ('t-xbox-1','a',true) RETURNING id`).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	defer pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, uid)

	if err := s.connectXbox(ctx, uid, "KEY", "1", "Alice"); err != nil {
		t.Fatal(err)
	}
	if err := s.upsertGames(ctx, uid, xboxProvider, []game{{externalID: "10", name: "Halo"}}); err != nil {
		t.Fatal(err)
	}
	var n int
	pool.QueryRow(ctx, `SELECT count(*) FROM playtime_snapshots p JOIN games g ON g.id = p.game_id WHERE g.user_id = $1 AND g.provider = $2`, uid, xboxProvider).Scan(&n)
	if n != 0 {
		t.Errorf("Xbox não deve ter snapshots, tem %d", n)
	}
	if err := s.connectXbox(ctx, uid, "KEY", "1", "Alice"); err != nil { // mesma conta: nada some
		t.Fatal(err)
	}
	pool.QueryRow(ctx, `SELECT count(*) FROM games WHERE user_id = $1 AND provider = $2`, uid, xboxProvider).Scan(&n)
	if n != 1 {
		t.Fatalf("reconectar a mesma conta removeu jogos: %d", n)
	}
	if err := s.connectXbox(ctx, uid, "KEY2", "2", "Bob"); err != nil { // outra conta: jogos antigos saem
		t.Fatal(err)
	}
	pool.QueryRow(ctx, `SELECT count(*) FROM games WHERE user_id = $1 AND provider = $2`, uid, xboxProvider).Scan(&n)
	if n != 0 {
		t.Errorf("trocar de conta deveria remover os jogos, restam %d", n)
	}
	us, _ := s.allUsers(ctx)
	for _, u := range us {
		if u.ID == uid && u.XboxXUID != "2" {
			t.Errorf("allUsers xuid=%q", u.XboxXUID)
		}
	}
	if err := s.disconnectXbox(ctx, uid); err != nil {
		t.Fatal(err)
	}
	if _, err := s.token(ctx, uid, xboxProvider); err == nil {
		t.Error("chave deveria ter sido apagada")
	}
}
