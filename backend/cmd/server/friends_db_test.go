package main

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Roda só com TEST_DATABASE_URL (ver store_db_test.go).
func TestPgFriends(t *testing.T) {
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
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	var a, b, c, ga, gb string
	for i, dst := range []*string{&a, &b, &c} {
		must(pool.QueryRow(ctx, `INSERT INTO users (steam_id, display_name, game_details_public) VALUES ($1, $2, true) RETURNING id`,
			"t-fr-"+string(rune('a'+i)), string(rune('A'+i))).Scan(dst))
	}
	defer pool.Exec(ctx, `DELETE FROM users WHERE id IN ($1, $2, $3)`, a, b, c)
	must(pool.QueryRow(ctx, `INSERT INTO games (user_id, provider, external_id, name, playtime_minutes) VALUES ($1,'steam','1','G',60) RETURNING id`, a).Scan(&ga))
	must(pool.QueryRow(ctx, `INSERT INTO games (user_id, provider, external_id, name, playtime_minutes) VALUES ($1,'steam','1','G',120) RETURNING id`, b).Scan(&gb))
	_, err = pool.Exec(ctx, `INSERT INTO games (user_id, provider, external_id, name, playtime_minutes) VALUES ($1,'xbox','1','G',5)`, c)
	must(err)
	_, err = pool.Exec(ctx, `INSERT INTO achievements (game_id, api_name, name, hidden, rarity_percent, unlocked) VALUES
		($1,'X','X',false,50,true), ($1,'Y','Y',false,5,false), ($2,'X','X',false,50,false), ($2,'Z','Z',false,1,true)`, ga, gb)
	must(err)

	must(s.requestFriend(ctx, a, "t-fr-b"))
	if err := s.requestFriend(ctx, a, "t-fr-b"); !errors.Is(err, errFriendConflict) {
		t.Fatalf("pedido repetido: %v", err)
	}
	if err := s.requestFriend(ctx, a, "t-fr-zzz"); !errors.Is(err, errFriendNotFound) {
		t.Fatalf("desconhecido: %v", err)
	}
	if ok, _ := s.areFriends(ctx, a, b); ok {
		t.Fatal("pendente não é amizade")
	}
	if ok, _ := s.acceptFriend(ctx, a, b); ok {
		t.Fatal("remetente não aceita")
	}
	if in, out, _ := s.listRequests(ctx, b); len(in) != 1 || len(out) != 0 {
		t.Fatalf("pedidos de b: %v %v", in, out)
	}
	if ok, err := s.acceptFriend(ctx, b, a); err != nil || !ok {
		t.Fatalf("aceite: %v %v", ok, err)
	}
	if err := s.requestFriend(ctx, b, "t-fr-a"); !errors.Is(err, errFriendConflict) {
		t.Fatalf("já amigos: %v", err)
	}
	if fs, _ := s.listFriends(ctx, a); len(fs) != 1 || fs[0].ID != b {
		t.Fatalf("amigos de a: %v", fs)
	}

	// pedido cruzado vira amizade
	must(s.requestFriend(ctx, a, "t-fr-c"))
	must(s.requestFriend(ctx, c, "t-fr-a"))
	if ok, _ := s.areFriends(ctx, c, a); !ok {
		t.Fatal("pedido cruzado deveria aceitar")
	}

	// jogos em comum: só o Steam bate; Xbox de c com mesmo nome não entra em b
	if sg, err := s.sharedGames(ctx, a, b); err != nil || len(sg) != 1 || sg[0].Mine.HoursPlayed != 1 || sg[0].Theirs.HoursPlayed != 2 {
		t.Fatalf("shared a-b: %+v %v", sg, err)
	}
	if sg, _ := s.sharedGames(ctx, a, c); len(sg) != 0 {
		t.Fatalf("plataformas diferentes: %+v", sg)
	}
	rows, ok, err := s.compareAchievements(ctx, a, b, ga)
	if err != nil || !ok || len(rows) != 3 || rows[0].ID != "Z" || rows[0].Mine.Unlocked || !rows[0].Theirs.Unlocked ||
		rows[1].ID != "Y" || rows[2].ID != "X" || !rows[2].Mine.Unlocked || rows[2].Theirs.Unlocked {
		t.Fatalf("comparação: %+v %v %v", rows, ok, err)
	}
	if _, ok, _ := s.compareAchievements(ctx, a, c, ga); ok {
		t.Fatal("c não tem o jogo Steam")
	}
	if _, ok, _ := s.compareAchievements(ctx, b, a, ga); ok {
		t.Fatal("jogo de a não pertence a b")
	}

	if ok, _ := s.removeFriend(ctx, b, a); !ok {
		t.Fatal("remover")
	}
	if ok, _ := s.removeFriend(ctx, b, a); ok {
		t.Fatal("remover de novo deve ser 404")
	}
	if ok, _ := s.areFriends(ctx, a, b); ok {
		t.Fatal("ainda amigos")
	}
}
