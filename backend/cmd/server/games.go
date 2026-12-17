package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"sort"
)

// gameView é o schema Game do contrato; completionPercent sai como null explícito sem conquistas.
type gameView struct {
	ID                   string   `json:"id"`
	Provider             string   `json:"provider"`
	Name                 string   `json:"name"`
	ImageURL             string   `json:"imageUrl,omitempty"`
	HoursPlayed          float64  `json:"hoursPlayed"`
	PlayingNow           bool     `json:"playingNow"`
	AchievementsUnlocked int      `json:"achievementsUnlocked"`
	AchievementsTotal    int      `json:"achievementsTotal"`
	CompletionPercent    *float64 `json:"completionPercent"`
}

// hoursAndPlaying converte minutos totais em horas e marca jogo com minutos nas últimas duas semanas.
func hoursAndPlaying(totalMinutes, recentMinutes int) (float64, bool) {
	return float64(totalMinutes) / 60, recentMinutes > 0
}

type gamesStore interface {
	// listGames devolve os jogos já ordenados por nome.
	listGames(ctx context.Context, userID string) ([]gameView, error)
}

// shortcut: filtro e ordenação em memória sobre a lista inteira, trocar por SQL se a biblioteca passar de alguns milhares de jogos.
func filterSortGames(gs []gameView, filter, sortKey string, desc bool) []gameView {
	out := make([]gameView, 0, len(gs))
	for _, g := range gs {
		if filter == "completed" && (g.CompletionPercent == nil || *g.CompletionPercent != 100) || filter == "playing" && !g.PlayingNow {
			continue
		}
		out = append(out, g)
	}
	if sortKey == "name" { // a lista já vem ordenada por nome pelo Postgres (respeita acentos)
		if desc {
			slices.Reverse(out)
		}
		return out
	}
	var less func(a, b gameView) bool
	switch sortKey {
	case "hours":
		less = func(a, b gameView) bool { return a.HoursPlayed < b.HoursPlayed }
	default: // completion
		less = func(a, b gameView) bool { return *a.CompletionPercent < *b.CompletionPercent }
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if sortKey == "completion" && (a.CompletionPercent == nil || b.CompletionPercent == nil) {
			return a.CompletionPercent != nil // sem percentual sempre no fim
		}
		if desc {
			return less(b, a)
		}
		return less(a, b)
	})
	return out
}

func gamesHandler(s gamesStore) func(http.ResponseWriter, *http.Request, user) {
	return func(w http.ResponseWriter, r *http.Request, u user) {
		q := r.URL.Query()
		filter, sortKey, order := q.Get("filter"), q.Get("sort"), q.Get("order")
		if sortKey == "" {
			sortKey = "name"
		}
		if order == "" {
			order = "asc"
		}
		if (filter != "" && filter != "completed" && filter != "playing") ||
			(sortKey != "name" && sortKey != "hours" && sortKey != "completion") ||
			(order != "asc" && order != "desc") {
			writeErr(w, http.StatusBadRequest, "invalid_query", "filter, sort ou order inválido")
			return
		}
		gs, err := s.listGames(r.Context(), u.ID)
		if err != nil {
			log.Printf("list games: %v", err)
			writeErr(w, http.StatusInternalServerError, "internal", "erro interno")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(filterSortGames(gs, filter, sortKey, order == "desc"))
	}
}
