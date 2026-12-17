package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
)

var (
	errFriendNotFound = errors.New("friend: user not found")
	errFriendConflict = errors.New("friend: request or friendship already exists")
)

// friendView é o schema Friend do contrato.
type friendView struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarUrl,omitempty"`
}

type sharedSide struct {
	HoursPlayed       float64  `json:"hoursPlayed"`
	CompletionPercent *float64 `json:"completionPercent"`
}

type sharedGame struct {
	GameID   string     `json:"gameId"`
	Provider string     `json:"provider"`
	Name     string     `json:"name"`
	ImageURL string     `json:"imageUrl,omitempty"`
	Mine     sharedSide `json:"mine"`
	Theirs   sharedSide `json:"theirs"`
}

type achievementSide struct {
	Unlocked   bool       `json:"unlocked"`
	UnlockedAt *time.Time `json:"unlockedAt"`
}

type achievementComparison struct {
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	Description   string          `json:"description,omitempty"`
	IconURL       string          `json:"iconUrl,omitempty"`
	Hidden        bool            `json:"hidden"`
	RarityPercent float64         `json:"rarityPercent"`
	Mine          achievementSide `json:"mine"`
	Theirs        achievementSide `json:"theirs"`
}

type friendStore interface {
	// requestFriend cria o pedido; pedido cruzado vira amizade. errFriendNotFound e errFriendConflict são esperados.
	requestFriend(ctx context.Context, me, steamID string) error
	acceptFriend(ctx context.Context, me, other string) (bool, error)
	removeFriend(ctx context.Context, me, other string) (bool, error)
	listFriends(ctx context.Context, me string) ([]friendView, error)
	listRequests(ctx context.Context, me string) (incoming, outgoing []friendView, err error)
	areFriends(ctx context.Context, a, b string) (bool, error)
	sharedGames(ctx context.Context, me, friend string) ([]sharedGame, error)
	// compareAchievements devolve ok=false se o jogo não é de me ou o amigo não o tem.
	compareAchievements(ctx context.Context, me, friend, gameID string) (rows []achievementComparison, ok bool, err error)
}

type friendHandlers struct {
	store friendStore
	games gamesStore
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func internalErr(w http.ResponseWriter, what string, err error) {
	log.Printf("%s: %v", what, err)
	writeErr(w, http.StatusInternalServerError, "internal", "erro interno")
}

func notFound(w http.ResponseWriter) {
	writeErr(w, http.StatusNotFound, "not_found", "não encontrado")
}

func (h friendHandlers) request(w http.ResponseWriter, r *http.Request, u user) {
	var body struct {
		SteamID string `json:"steamId"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_body", "steamId obrigatório")
		return
	}
	body.SteamID = strings.TrimSpace(body.SteamID)
	if body.SteamID == "" {
		writeErr(w, http.StatusBadRequest, "invalid_body", "steamId obrigatório")
		return
	}
	if body.SteamID == u.SteamID {
		writeErr(w, http.StatusBadRequest, "invalid_body", "não dá para adicionar a si mesmo")
		return
	}
	switch err := h.store.requestFriend(r.Context(), u.ID, body.SteamID); {
	case errors.Is(err, errFriendNotFound):
		writeErr(w, http.StatusNotFound, "not_found", "usuário não encontrado")
	case errors.Is(err, errFriendConflict):
		writeErr(w, http.StatusConflict, "conflict", "já existe pedido ou amizade com esse usuário")
	case err != nil:
		internalErr(w, "friend request", err)
	default:
		w.WriteHeader(http.StatusCreated)
	}
}

// change aplica accept/remove: 404 para id malformado ou sem relação aplicável.
func (h friendHandlers) change(op func(ctx context.Context, me, other string) (bool, error)) func(http.ResponseWriter, *http.Request, user) {
	return func(w http.ResponseWriter, r *http.Request, u user) {
		id := r.PathValue("userId")
		ok := false
		var err error
		if uuidRe.MatchString(id) {
			ok, err = op(r.Context(), u.ID, id)
		}
		switch {
		case err != nil:
			internalErr(w, "friend change", err)
		case !ok:
			notFound(w)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}
}

func (h friendHandlers) list(w http.ResponseWriter, r *http.Request, u user) {
	fs, err := h.store.listFriends(r.Context(), u.ID)
	if err != nil {
		internalErr(w, "list friends", err)
		return
	}
	writeJSON(w, fs)
}

func (h friendHandlers) requests(w http.ResponseWriter, r *http.Request, u user) {
	in, out, err := h.store.listRequests(r.Context(), u.ID)
	if err != nil {
		internalErr(w, "list friend requests", err)
		return
	}
	writeJSON(w, map[string]any{"incoming": in, "outgoing": out})
}

// withFriend deixa passar só amigos aceitos; qualquer outro caso é 404 sem distinguir.
func (h friendHandlers) withFriend(next func(w http.ResponseWriter, r *http.Request, u user, friendID string)) func(http.ResponseWriter, *http.Request, user) {
	return func(w http.ResponseWriter, r *http.Request, u user) {
		id := r.PathValue("userId")
		ok := false
		var err error
		if uuidRe.MatchString(id) {
			ok, err = h.store.areFriends(r.Context(), u.ID, id)
		}
		switch {
		case err != nil:
			internalErr(w, "friend check", err)
		case !ok:
			notFound(w)
		default:
			next(w, r, u, id)
		}
	}
}

func (h friendHandlers) friendGames(w http.ResponseWriter, r *http.Request, _ user, friendID string) {
	gamesHandler(h.games)(w, r, user{ID: friendID})
}

func (h friendHandlers) shared(w http.ResponseWriter, r *http.Request, u user, friendID string) {
	gs, err := h.store.sharedGames(r.Context(), u.ID, friendID)
	if err != nil {
		internalErr(w, "shared games", err)
		return
	}
	writeJSON(w, gs)
}

func (h friendHandlers) compare(w http.ResponseWriter, r *http.Request, u user, friendID string) {
	gameID := r.PathValue("gameId")
	if !uuidRe.MatchString(gameID) {
		notFound(w)
		return
	}
	rows, ok, err := h.store.compareAchievements(r.Context(), u.ID, friendID, gameID)
	switch {
	case err != nil:
		internalErr(w, "compare achievements", err)
	case !ok:
		notFound(w)
	default:
		writeJSON(w, rows)
	}
}

func (h friendHandlers) register(mux *http.ServeMux, require func(func(http.ResponseWriter, *http.Request, user)) http.HandlerFunc) {
	f := func(next func(http.ResponseWriter, *http.Request, user, string)) http.HandlerFunc {
		return require(h.withFriend(next))
	}
	mux.HandleFunc("GET /friends", require(h.list))
	mux.HandleFunc("GET /friends/requests", require(h.requests))
	mux.HandleFunc("POST /friends/requests", require(h.request))
	mux.HandleFunc("POST /friends/requests/{userId}/accept", require(h.change(h.store.acceptFriend)))
	mux.HandleFunc("DELETE /friends/{userId}", require(h.change(h.store.removeFriend)))
	mux.HandleFunc("GET /friends/{userId}/games", f(h.friendGames))
	mux.HandleFunc("GET /friends/{userId}/shared-games", f(h.shared))
	mux.HandleFunc("GET /friends/{userId}/shared-games/{gameId}/achievements", f(h.compare))
}
