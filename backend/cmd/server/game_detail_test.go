package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const (
	gameA = "11111111-1111-1111-1111-111111111111" // do u1, com dados
	gameB = "22222222-2222-2222-2222-222222222222" // do u1, vazio
	gameC = "33333333-3333-3333-3333-333333333333" // do u2
)

type fakeDetail struct{}

func (fakeDetail) gameOwned(_ context.Context, userID, gameID string) (bool, error) {
	return userID == "u1" && (gameID == gameA || gameID == gameB) || userID == "u2" && gameID == gameC, nil
}
func (fakeDetail) listAchievements(_ context.Context, id string) ([]achievementView, error) {
	if id != gameA {
		return nil, nil
	}
	at := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	return []achievementView{{ID: "A", Name: "Primeira", Unlocked: true, UnlockedAt: &at}, {ID: "B", Name: "Segunda", RarityPercent: 12.3}}, nil
}
func (fakeDetail) listPlaytime(_ context.Context, id string) ([]playtimePoint, error) {
	if id != gameA {
		return nil, nil
	}
	return []playtimePoint{{HoursPlayed: 1}, {HoursPlayed: 2.5}}, nil
}

func TestGameDetailRoutes(t *testing.T) {
	d := fakeDetail{}
	run := func(uid, route, id string) (int, []byte) {
		h := http.NewServeMux()
		h.HandleFunc("GET /games/{gameId}/achievements", func(w http.ResponseWriter, r *http.Request) {
			gameDetail(d, d.listAchievements)(w, r, user{ID: uid})
		})
		h.HandleFunc("GET /games/{gameId}/playtime", func(w http.ResponseWriter, r *http.Request) {
			gameDetail(d, d.listPlaytime)(w, r, user{ID: uid})
		})
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", "/games/"+id+"/"+route, nil))
		return rec.Code, rec.Body.Bytes()
	}
	var ach []map[string]any
	code, body := run("u1", "achievements", gameA)
	json.Unmarshal(body, &ach)
	if code != 200 || len(ach) != 2 || ach[0]["unlockedAt"] != "2026-03-01T10:00:00Z" || ach[1]["unlockedAt"] != nil || ach[1]["rarityPercent"] != 12.3 {
		t.Errorf("conquistas: %d %s", code, body)
	}
	var pts []playtimePoint
	code, body = run("u1", "playtime", gameA)
	json.Unmarshal(body, &pts)
	if code != 200 || len(pts) != 2 || pts[1].HoursPlayed != 2.5 {
		t.Errorf("playtime: %d %s", code, body)
	}
	for _, route := range []string{"achievements", "playtime"} {
		if code, body := run("u1", route, gameB); code != 200 || string(body) != "[]\n" {
			t.Errorf("%s vazio: %d %q", route, code, body)
		}
		for _, id := range []string{gameC, "abc"} { // jogo alheio e id inválido
			if code, _ := run("u1", route, id); code != 404 {
				t.Errorf("%s %s: want 404, got %d", route, id, code)
			}
		}
	}
}

func TestGameDetailRequiresSession(t *testing.T) {
	a, _, h := setup(fakeSteam{id: "765"}, "http://app")
	d := fakeDetail{}
	h.(*http.ServeMux).HandleFunc("GET /games/{gameId}/playtime", a.require(gameDetail(d, d.listPlaytime)))
	if rec := do(h, "GET", "/games/"+gameA+"/playtime", nil); rec.Code != 401 {
		t.Fatalf("sem sessão: %d", rec.Code)
	}
}
