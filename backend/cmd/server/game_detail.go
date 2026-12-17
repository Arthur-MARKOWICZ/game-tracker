package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"regexp"
	"time"
)

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// achievementView é o schema Achievement do contrato; unlockedAt sai null quando bloqueada.
type achievementView struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Description   string     `json:"description,omitempty"`
	IconURL       string     `json:"iconUrl,omitempty"`
	Unlocked      bool       `json:"unlocked"`
	UnlockedAt    *time.Time `json:"unlockedAt"`
	Hidden        bool       `json:"hidden"`
	RarityPercent float64    `json:"rarityPercent"`
}

type playtimePoint struct {
	CapturedAt  time.Time `json:"capturedAt"`
	HoursPlayed float64   `json:"hoursPlayed"`
}

type gameDetailStore interface {
	gameOwned(ctx context.Context, userID, gameID string) (bool, error)
	listAchievements(ctx context.Context, gameID string) ([]achievementView, error)
	listPlaytime(ctx context.Context, gameID string) ([]playtimePoint, error)
}

// gameDetail serve uma rota por jogo: confere posse (404 sem revelar jogo alheio) e devolve a lista de load.
func gameDetail[T any](s gameDetailStore, load func(ctx context.Context, gameID string) ([]T, error)) func(http.ResponseWriter, *http.Request, user) {
	return func(w http.ResponseWriter, r *http.Request, u user) {
		id := r.PathValue("gameId")
		owned := false
		var err error
		if uuidRe.MatchString(id) {
			owned, err = s.gameOwned(r.Context(), u.ID, id)
		}
		var out []T
		if err == nil && owned {
			out, err = load(r.Context(), id)
		}
		if err != nil {
			log.Printf("game detail: %v", err)
			writeErr(w, http.StatusInternalServerError, "internal", "erro interno")
			return
		}
		if !owned {
			writeErr(w, http.StatusNotFound, "not_found", "jogo não encontrado")
			return
		}
		if out == nil {
			out = []T{}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	}
}
