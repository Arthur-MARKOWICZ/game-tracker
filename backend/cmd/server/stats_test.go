package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

var statsNow = time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC) // quinta; semana atual começa em 2026-12-14

func wk(game string, weeksAgo, min int) weekMax {
	return weekMax{game, mondayUTC(statsNow).AddDate(0, 0, -7*weeksAgo), min}
}

func TestWeeklyHours(t *testing.T) {
	rows := []weekMax{
		wk("a", 1, 60), wk("a", 0, 150), // +1,5 h nesta semana
		wk("b", 0, 600),                  // só linha de base
		wk("c", 3, 120), wk("c", 2, 100), // diminuiu: 0
		wk("d", 5, 60), wk("d", 2, 120), // intervalo: cresce na semana 2
		wk("f", 4, 120), wk("f", 3, 100), wk("f", 1, 130), // rebote após queda: +10, não +30
		wk("e", 20, 60), wk("e", 15, 600), // fora da janela
	}
	got := weeklyHours(rows, statsNow)
	if len(got) != 12 || got[11].WeekStart != "2026-12-14" || got[0].WeekStart != "2026-09-28" {
		t.Fatalf("janela: %v", got)
	}
	want := map[int]float64{11: 1.5, 9: 1, 10: 10.0 / 60} // semana atual e 2 semanas atrás
	for i, w := range got {
		if w.Hours != want[i] {
			t.Errorf("semana %d (%s): got %v, want %v", i, w.WeekStart, w.Hours, want[i])
		}
	}
	for _, w := range weeklyHours(nil, statsNow) {
		if w.Hours != 0 {
			t.Fatal("sem snapshots deve dar 0")
		}
	}
}

type fakeStats struct{ rows map[string][]weekMax }

func (f fakeStats) weeklyMaxes(_ context.Context, id string) ([]weekMax, error) {
	return f.rows[id], nil
}
func (f fakeStats) topGames(_ context.Context, id string, _ int) ([]topGame, error) {
	if id == "u1" {
		return []topGame{{ID: "g", Name: "G", Hours: 2}}, nil
	}
	return nil, nil
}

func TestStatsHandler(t *testing.T) {
	st := fakeStats{rows: map[string][]weekMax{"u1": {wk("a", 1, 60), wk("a", 0, 120)}, "u2": {wk("z", 1, 0), wk("z", 0, 6000)}}}
	h := statsHandler(st, func() time.Time { return statsNow })
	get := func(uid string) playtimeStats {
		rec := httptest.NewRecorder()
		h(rec, httptest.NewRequest(http.MethodGet, "/stats/playtime", nil), user{ID: uid})
		var out playtimeStats
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &out) != nil {
			t.Fatalf("%s: %d %s", uid, rec.Code, rec.Body)
		}
		return out
	}
	if o := get("u1"); o.Weeks[11].Hours != 1 || len(o.TopGames) != 1 {
		t.Fatalf("u1: %+v", o)
	}
	if o := get("u2"); o.Weeks[11].Hours != 100 || o.TopGames == nil || len(o.TopGames) != 0 {
		t.Fatalf("u2 isolado: %+v", o)
	}
}

func TestStatsRequiresSession(t *testing.T) {
	a := &auth{store: newMemStore(time.Now)}
	rec := httptest.NewRecorder()
	a.require(statsHandler(fakeStats{}, time.Now))(rec, httptest.NewRequest(http.MethodGet, "/stats/playtime", nil))
	if rec.Code != 401 {
		t.Fatalf("got %d", rec.Code)
	}
}
