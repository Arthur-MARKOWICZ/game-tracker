package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const raProvider = "retroachievements"

var errRAInvalid = errors.New("retroachievements rejected the credentials")

type httpRA struct {
	username, apiKey string
	apiURL, mediaURL string
	http             *http.Client
}

func newHTTPRA(username, apiKey string) *httpRA {
	return &httpRA{
		username: username, apiKey: apiKey,
		apiURL:   "https://retroachievements.org/API",
		mediaURL: "https://media.retroachievements.org",
		http:     &http.Client{Timeout: 15 * time.Second},
	}
}

func (r *httpRA) getJSON(ctx context.Context, endpoint string, q url.Values, out any) error {
	q.Set("z", r.username)
	q.Set("y", r.apiKey)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, r.apiURL+"/"+endpoint+"?"+q.Encode(), nil)
	resp, err := r.http.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err // *url.Error carrega a URL, e ela contém a chave
		}
		return fmt.Errorf("retroachievements api: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return errRAInvalid
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("retroachievements api: HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(out)
}

// validate confirma o par username/chave; perfil inexistente conta como credencial recusada.
func (r *httpRA) validate(ctx context.Context) error {
	var p struct{ User string }
	if err := r.getJSON(ctx, "API_GetUserProfile.php", url.Values{"u": {r.username}}, &p); err != nil {
		return err
	}
	if p.User == "" {
		return errRAInvalid
	}
	return nil
}

func (r *httpRA) media(path string) string {
	if path == "" {
		return ""
	}
	return r.mediaURL + path
}

// games lê a lista paginada; o RA não informa tempo jogado, então os minutos ficam em 0.
func (r *httpRA) games(ctx context.Context, username string) ([]game, error) {
	const page = 500
	var out []game
	for offset := 0; ; offset += page {
		var res struct {
			Total   int
			Results []struct {
				GameID    int
				Title     string
				ImageIcon string
			}
		}
		q := url.Values{"u": {username}, "c": {strconv.Itoa(page)}, "o": {strconv.Itoa(offset)}}
		if err := r.getJSON(ctx, "API_GetUserCompletionProgress.php", q, &res); err != nil {
			return nil, err
		}
		for _, g := range res.Results {
			out = append(out, game{externalID: strconv.Itoa(g.GameID), name: g.Title, imageURL: r.media(g.ImageIcon)})
		}
		if len(res.Results) == 0 || offset+page >= res.Total {
			return out, nil
		}
	}
}

func (r *httpRA) achievements(ctx context.Context, username, gameID string) ([]achievement, error) {
	var res struct {
		NumDistinctPlayers int
		// objeto indexado pelo id; vem como [] quando o jogo não tem conquistas
		Achievements json.RawMessage
	}
	if err := r.getJSON(ctx, "API_GetGameInfoAndUserProgress.php", url.Values{"g": {gameID}, "u": {username}}, &res); err != nil {
		return nil, err
	}
	if len(res.Achievements) == 0 || res.Achievements[0] != '{' {
		return nil, nil
	}
	var m map[string]struct {
		ID                    int
		Title, Description    string
		BadgeName, DateEarned string
		NumAwarded            int
	}
	if err := json.Unmarshal(res.Achievements, &m); err != nil {
		return nil, err
	}
	out := make([]achievement, 0, len(m))
	for _, a := range m {
		x := achievement{apiName: strconv.Itoa(a.ID), name: a.Title, description: a.Description}
		if res.NumDistinctPlayers > 0 {
			x.rarityPercent = float64(a.NumAwarded) / float64(res.NumDistinctPlayers) * 100
		}
		badge := a.BadgeName
		if t, err := time.Parse("2006-01-02 15:04:05", a.DateEarned); err == nil {
			x.unlocked, x.unlockedAt = true, &t
		} else {
			badge += "_lock"
		}
		x.iconURL = r.media("/Badge/" + badge + ".png")
		out = append(out, x)
	}
	return out, nil
}

type raClient interface {
	provider
	validate(ctx context.Context) error
}

type raStore interface {
	connectRA(ctx context.Context, userID, username, apiKey string) error
	disconnectRA(ctx context.Context, userID string) error
}

type raSyncStore interface {
	achievementStore
	upsertGames(ctx context.Context, userID, provider string, games []game) error
}

// syncRAGames grava a biblioteca RA do usuário; as conquistas ficam para syncAchievements.
func syncRAGames(ctx context.Context, p provider, st raSyncStore, userID, username string) error {
	gs, err := p.games(ctx, username)
	if err != nil {
		return err
	}
	return st.upsertGames(ctx, userID, raProvider, gs)
}

type raHandlers struct {
	store  raStore
	client func(username, apiKey string) raClient
	// sync roda após a conexão: jogos na hora, conquistas em segundo plano.
	sync func(ctx context.Context, u user, username string, c raClient) error
}

func (h raHandlers) connect(w http.ResponseWriter, r *http.Request, u user) {
	var body struct{ Username, APIKey string }
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body); err != nil ||
		strings.TrimSpace(body.Username) == "" || strings.TrimSpace(body.APIKey) == "" {
		writeErr(w, http.StatusBadRequest, "invalid_body", "username e apiKey são obrigatórios")
		return
	}
	username, key := strings.TrimSpace(body.Username), strings.TrimSpace(body.APIKey)
	c := h.client(username, key)
	switch err := c.validate(r.Context()); {
	case errors.Is(err, errRAInvalid):
		writeErr(w, http.StatusUnprocessableEntity, "invalid_credentials", "username ou API key recusados pelo RetroAchievements")
		return
	case err != nil:
		log.Printf("retroachievements validate: %v", err)
		writeErr(w, http.StatusBadGateway, "ra_unavailable", "RetroAchievements indisponível")
		return
	}
	if err := h.store.connectRA(r.Context(), u.ID, username, key); err != nil {
		log.Printf("connect retroachievements: %v", err)
		code := "internal"
		if errors.Is(err, errNoTokenKey) {
			code = "token_key_missing"
		}
		writeErr(w, http.StatusInternalServerError, code, "não foi possível gravar as credenciais")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	if err := h.sync(ctx, u, username, c); err != nil {
		log.Printf("sync retroachievements: %v", err) // melhor esforço: a conexão já vale
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h raHandlers) disconnect(w http.ResponseWriter, r *http.Request, u user) {
	if err := h.store.disconnectRA(r.Context(), u.ID); err != nil {
		log.Printf("disconnect retroachievements: %v", err)
		writeErr(w, http.StatusInternalServerError, "internal", "erro interno")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// A chave vai primeiro: sem TOKEN_ENCRYPTION_KEY nada é gravado e o username não fica órfão.
func (s pgStore) connectRA(ctx context.Context, userID, username, apiKey string) error {
	if err := s.setToken(ctx, userID, raProvider, apiKey); err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// Outra conta RA: os jogos da anterior sairiam misturados aos novos (conquistas e snapshots vão em cascata).
	if _, err := tx.Exec(ctx, `
		DELETE FROM games WHERE user_id = $1 AND provider = $2
		AND (SELECT retroachievements_username IS DISTINCT FROM $3 FROM users WHERE id = $1)`, userID, raProvider, username); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET retroachievements_username = $2 WHERE id = $1`, userID, username); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s pgStore) disconnectRA(ctx context.Context, userID string) error {
	if _, err := s.pool.Exec(ctx, `UPDATE users SET retroachievements_username = NULL WHERE id = $1`, userID); err != nil {
		return err
	}
	return s.deleteToken(ctx, userID, raProvider)
}
