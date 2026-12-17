package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func steamGamesServer(owned, recent string, status int) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if status != 0 {
			w.WriteHeader(status)
			return
		}
		if r.URL.Query().Get("steamid") != "765" {
			w.WriteHeader(400)
			return
		}
		switch r.URL.Path {
		case "/IPlayerService/GetOwnedGames/v1/":
			if r.URL.Query().Get("include_appinfo") != "1" {
				w.WriteHeader(400)
				return
			}
			w.Write([]byte(owned))
		case "/IPlayerService/GetRecentlyPlayedGames/v1/":
			w.Write([]byte(recent))
		default:
			w.WriteHeader(404)
		}
	}))
}

func TestSteamGames(t *testing.T) {
	srv := steamGamesServer(
		`{"response":{"game_count":3,"games":[{"appid":10,"name":"A","playtime_forever":60},{"appid":20,"playtime_forever":0},{"appid":30,"name":"C","playtime_forever":500}]}}`,
		`{"response":{"total_count":1,"games":[{"appid":30,"playtime_2weeks":120}]}}`, 0)
	defer srv.Close()
	got, err := steamAgainst(srv).games(context.Background(), "765")
	if err != nil {
		t.Fatal(err)
	}
	img := func(id string) string {
		return "https://cdn.cloudflare.steamstatic.com/steam/apps/" + id + "/header.jpg"
	}
	want := []game{
		{"10", "A", img("10"), 60, 0},
		{"20", "App 20", img("20"), 0, 0},
		{"30", "C", img("30"), 500, 120},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
}

func TestSteamGamesPrivateAndError(t *testing.T) {
	priv := steamGamesServer(`{"response":{}}`, `{"response":{}}`, 0)
	defer priv.Close()
	if got, err := steamAgainst(priv).games(context.Background(), "765"); err != nil || len(got) != 0 {
		t.Fatalf("privado: %v %v", got, err)
	}
	bad := steamGamesServer("", "", 500)
	defer bad.Close()
	if _, err := steamAgainst(bad).games(context.Background(), "765"); err == nil {
		t.Fatal("esperava erro HTTP")
	}
}

func TestCallbackSyncsGames(t *testing.T) {
	fs := fakeSteam{id: "765", prof: steamProfile{displayName: "Ana"}}
	for name, syncErr := range map[string]error{"ok": nil, "steam falha": errors.New("boom")} {
		a, _, h := setup(fs, testApp)
		var synced []string
		a.sync = func(_ context.Context, u user) error { synced = append(synced, u.SteamID); return syncErr }
		rec := do(h, "GET", callbackPath, nil)
		if rec.Code != 302 || sessionCookie(t, rec) == nil || len(synced) != 1 || synced[0] != "765" {
			t.Fatalf("%s: code=%d synced=%v", name, rec.Code, synced)
		}
	}
}
