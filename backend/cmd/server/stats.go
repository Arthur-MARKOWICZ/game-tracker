package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"time"
)

const statsWeeks = 12

// weekMax é o maior total de minutos de um jogo em uma semana (segunda, UTC).
type weekMax struct {
	gameID    string
	weekStart time.Time
	minutes   int
}

type weekHours struct {
	WeekStart string  `json:"weekStart"`
	Hours     float64 `json:"hours"`
}

type topGame struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	ImageURL string  `json:"imageUrl,omitempty"`
	Hours    float64 `json:"hours"`
}

type playtimeStats struct {
	Weeks    []weekHours `json:"weeks"`
	TopGames []topGame   `json:"topGames"`
}

type statsStore interface {
	weeklyMaxes(ctx context.Context, userID string) ([]weekMax, error)
	topGames(ctx context.Context, userID string, limit int) ([]topGame, error)
}

func mondayUTC(t time.Time) time.Time {
	t = t.UTC()
	d := (int(t.Weekday()) + 6) % 7
	return time.Date(t.Year(), t.Month(), t.Day()-d, 0, 0, 0, 0, time.UTC)
}

// weeklyHours converte totais acumulados em horas por semana: cada semana vale o crescimento
// sobre a última semana anterior do mesmo jogo; a primeira semana do jogo é só linha de base.
// shortcut: o crescimento dentro da primeira semana do jogo se perde, aceitar até haver sync mais frequente que semanal.
func weeklyHours(rows []weekMax, now time.Time) []weekHours {
	cur := mondayUTC(now)
	first := cur.AddDate(0, 0, -7*(statsWeeks-1))
	sorted := append([]weekMax(nil), rows...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].gameID != sorted[j].gameID {
			return sorted[i].gameID < sorted[j].gameID
		}
		return sorted[i].weekStart.Before(sorted[j].weekStart)
	})
	mins := make([]int, statsWeeks)
	prev, prevGame := 0, ""
	for _, r := range sorted {
		if r.gameID == prevGame {
			if i := int(r.weekStart.Sub(first).Hours() / (24 * 7)); i >= 0 && i < statsWeeks && r.minutes > prev {
				mins[i] += r.minutes - prev
			}
		}
		if r.gameID != prevGame || r.minutes > prev {
			prev = r.minutes
		}
		prevGame = r.gameID
	}
	out := make([]weekHours, statsWeeks)
	for i := range out {
		out[i] = weekHours{first.AddDate(0, 0, 7*i).Format("2006-01-02"), float64(mins[i]) / 60}
	}
	return out
}

func statsHandler(s statsStore, now func() time.Time) func(http.ResponseWriter, *http.Request, user) {
	return func(w http.ResponseWriter, r *http.Request, u user) {
		rows, err := s.weeklyMaxes(r.Context(), u.ID)
		var top []topGame
		if err == nil {
			top, err = s.topGames(r.Context(), u.ID, 5)
		}
		if err != nil {
			log.Printf("playtime stats: %v", err)
			writeErr(w, http.StatusInternalServerError, "internal", "erro interno")
			return
		}
		if top == nil {
			top = []topGame{}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(playtimeStats{weeklyHours(rows, now()), top})
	}
}
