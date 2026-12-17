package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

type fakeGames map[string][]gameView

func (f fakeGames) listGames(_ context.Context, id string) ([]gameView, error) { return f[id], nil }

func pct(v float64) *float64 { return &v }

func TestGamesHandler(t *testing.T) {
	st := fakeGames{
		"u1": {
			{ID: "a", Name: "Alpha", HoursPlayed: 1.5, PlayingNow: true, CompletionPercent: pct(40)},
			{ID: "b", Name: "beta", HoursPlayed: 50, CompletionPercent: pct(100)},
			{ID: "d", Name: "Delta", HoursPlayed: 9, CompletionPercent: pct(10)},
			{ID: "c", Name: "Gamma", HoursPlayed: 5}, // sem conquistas
		},
		"u2": {{ID: "z", Name: "Outro"}},
	}
	get := func(uid, query string) (int, []gameView) {
		rec := httptest.NewRecorder()
		gamesHandler(st)(rec, httptest.NewRequest("GET", "/games"+query, nil), user{ID: uid})
		var out []gameView
		json.NewDecoder(rec.Body).Decode(&out)
		return rec.Code, out
	}
	ids := func(gs []gameView) (o []string) {
		for _, g := range gs {
			o = append(o, g.ID)
		}
		return
	}
	for query, want := range map[string][]string{
		"":                            {"a", "b", "d", "c"}, // nome, sem diferenciar maiúsculas
		"?sort=hours&order=desc":      {"b", "d", "c", "a"},
		"?filter=completed":           {"b"},
		"?filter=playing":             {"a"},
		"?sort=completion&order=asc":  {"d", "a", "b", "c"}, // sem percentual no fim
		"?sort=completion&order=desc": {"b", "a", "d", "c"},
	} {
		if code, got := get("u1", query); code != 200 || !reflect.DeepEqual(ids(got), want) {
			t.Errorf("%q: %d %v, want %v", query, code, ids(got), want)
		}
	}
	if _, got := get("u2", ""); len(got) != 1 || got[0].ID != "z" {
		t.Errorf("isolamento: %v", got)
	}
	if code, got := get("u3", ""); code != 200 || got == nil || len(got) != 0 {
		t.Errorf("vazio: %d %v", code, got)
	}
	for _, q := range []string{"?sort=foo", "?order=up", "?filter=x"} {
		if code, _ := get("u1", q); code != http.StatusBadRequest {
			t.Errorf("%q: want 400, got %d", q, code)
		}
	}
}

func TestGamesRequiresSession(t *testing.T) {
	a, _, h := setup(fakeSteam{id: "765"}, "http://app")
	h.(*http.ServeMux).HandleFunc("GET /games", a.require(gamesHandler(fakeGames{})))
	if rec := do(h, "GET", "/games", nil); rec.Code != 401 {
		t.Fatalf("sem sessão: %d", rec.Code)
	}
	cb := do(h, "GET", callbackPath, nil)
	if rec := do(h, "GET", "/games", sessionCookie(t, cb)); rec.Code != 200 {
		t.Fatalf("com sessão: %d", rec.Code)
	}
}

func TestHoursAndPlaying(t *testing.T) {
	if h, p := hoursAndPlaying(90, 120); h != 1.5 || !p {
		t.Errorf("got %v %v", h, p)
	}
	if h, p := hoursAndPlaying(0, 0); h != 0 || p {
		t.Errorf("got %v %v", h, p)
	}
}
