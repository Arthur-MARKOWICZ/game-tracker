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
	"strings"
	"sync/atomic"
	"time"
)

const xboxProvider = "xbox"

var (
	errXboxInvalid     = errors.New("openxbl rejected the api key")
	errXboxRateLimited = errors.New("openxbl rate limit reached")
)

// httpXbox fala com o OpenXBL usando a chave do próprio usuário (header, nunca na URL).
// Em 429 a rodada para: as chamadas seguintes falham sem ir à rede e o restante fica para o próximo sync.
type httpXbox struct {
	apiKey, apiURL string
	http           *http.Client
	limited        atomic.Bool
}

func newHTTPXbox(apiKey string) *httpXbox {
	return &httpXbox{apiKey: apiKey, apiURL: "https://api.xbl.io", http: &http.Client{Timeout: 15 * time.Second}}
}

func (x *httpXbox) getJSON(ctx context.Context, path string, q url.Values, out any) error {
	if x.limited.Load() {
		return errXboxRateLimited
	}
	u := x.apiURL + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	req.Header.Set("X-Authorization", x.apiKey)
	resp, err := x.http.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return fmt.Errorf("openxbl api: %w", err)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return errXboxInvalid
	case resp.StatusCode == http.StatusTooManyRequests:
		x.limited.Store(true)
		return errXboxRateLimited
	case resp.StatusCode != http.StatusOK:
		return fmt.Errorf("openxbl api: HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(out)
}

// account devolve XUID e gamertag da chave; também serve de validação.
// shortcut: paths e campos do OpenXBL (title history, achievements) vêm das páginas públicas, sem a doc da API
// (renderizada por JS) nem chave real; confirmar com uma chave e ajustar só este arquivo.
func (x *httpXbox) account(ctx context.Context) (xuid, gamertag string, err error) {
	var res struct {
		ProfileUsers []struct {
			ID       string
			Settings []struct{ ID, Value string }
		}
	}
	if err := x.getJSON(ctx, "/v2/account", nil, &res); err != nil {
		return "", "", err
	}
	if len(res.ProfileUsers) == 0 || res.ProfileUsers[0].ID == "" {
		return "", "", errXboxInvalid
	}
	p := res.ProfileUsers[0]
	for _, s := range p.Settings {
		if s.ID == "Gamertag" {
			gamertag = s.Value
		}
	}
	return p.ID, gamertag, nil
}

// games lista os títulos jogados; o tempo não entra (0 minutos), como no RA.
func (x *httpXbox) games(ctx context.Context, xuid string) ([]game, error) {
	var res struct {
		Titles []struct{ TitleID, Name, DisplayImage string }
	}
	if err := x.getJSON(ctx, "/v2/titleHistory/"+url.PathEscape(xuid), nil, &res); err != nil {
		return nil, err
	}
	out := make([]game, 0, len(res.Titles))
	for _, t := range res.Titles {
		if t.TitleID != "" {
			out = append(out, game{externalID: t.TitleID, name: t.Name, imageURL: t.DisplayImage})
		}
	}
	return out, nil
}

func (x *httpXbox) achievements(ctx context.Context, xuid, titleID string) ([]achievement, error) {
	var out []achievement
	token := ""
	for {
		var res struct {
			Achievements []struct {
				ID, Name, Description, ProgressState string
				IsSecret                             bool
				Progression                          struct{ TimeUnlocked time.Time }
				MediaAssets                          []struct{ URL string }
				Rarity                               struct{ CurrentPercentage float64 }
			}
			PagingInfo struct{ ContinuationToken string }
		}
		q := url.Values{}
		if token != "" {
			q.Set("continuationToken", token)
		}
		if err := x.getJSON(ctx, "/v2/achievements/player/"+url.PathEscape(xuid)+"/"+url.PathEscape(titleID), q, &res); err != nil {
			return nil, err
		}
		for _, a := range res.Achievements {
			v := achievement{apiName: a.ID, name: a.Name, description: a.Description, hidden: a.IsSecret,
				unlocked: strings.EqualFold(a.ProgressState, "Achieved"), rarityPercent: a.Rarity.CurrentPercentage}
			if v.unlocked && !a.Progression.TimeUnlocked.IsZero() {
				t := a.Progression.TimeUnlocked.UTC()
				v.unlockedAt = &t
			}
			if len(a.MediaAssets) > 0 {
				v.iconURL = a.MediaAssets[0].URL
			}
			out = append(out, v)
		}
		if res.PagingInfo.ContinuationToken == "" || res.PagingInfo.ContinuationToken == token {
			return out, nil
		}
		token = res.PagingInfo.ContinuationToken
	}
}

type xboxClient interface {
	provider
	account(ctx context.Context) (xuid, gamertag string, err error)
}

type xboxStore interface {
	connectXbox(ctx context.Context, userID, apiKey, xuid, gamertag string) error
	disconnectXbox(ctx context.Context, userID string) error
}

type xboxSyncStore interface {
	achievementStore
	upsertGames(ctx context.Context, userID, provider string, games []game) error
}

func syncXboxGames(ctx context.Context, p provider, st xboxSyncStore, userID, xuid string) error {
	gs, err := p.games(ctx, xuid)
	if err != nil {
		return err
	}
	return st.upsertGames(ctx, userID, xboxProvider, gs)
}

type xboxHandlers struct {
	store  xboxStore
	client func(apiKey string) xboxClient
	sync   func(ctx context.Context, u user, xuid string, c xboxClient) error
}

func (h xboxHandlers) connect(w http.ResponseWriter, r *http.Request, u user) {
	var body struct{ APIKey string }
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body); err != nil || strings.TrimSpace(body.APIKey) == "" {
		writeErr(w, http.StatusBadRequest, "invalid_body", "apiKey é obrigatório")
		return
	}
	key := strings.TrimSpace(body.APIKey)
	c := h.client(key)
	xuid, gt, err := c.account(r.Context())
	switch {
	case errors.Is(err, errXboxInvalid):
		writeErr(w, http.StatusUnprocessableEntity, "invalid_credentials", "API key recusada pelo OpenXBL")
		return
	case err != nil:
		log.Printf("xbox validate: %v", err)
		writeErr(w, http.StatusBadGateway, "xbox_unavailable", "OpenXBL indisponível")
		return
	}
	if err := h.store.connectXbox(r.Context(), u.ID, key, xuid, gt); err != nil {
		log.Printf("connect xbox: %v", err)
		code := "internal"
		if errors.Is(err, errNoTokenKey) {
			code = "token_key_missing"
		}
		writeErr(w, http.StatusInternalServerError, code, "não foi possível gravar as credenciais")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	if err := h.sync(ctx, u, xuid, c); err != nil {
		log.Printf("sync xbox: %v", err) // melhor esforço: a conexão já vale
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h xboxHandlers) disconnect(w http.ResponseWriter, r *http.Request, u user) {
	if err := h.store.disconnectXbox(r.Context(), u.ID); err != nil {
		log.Printf("disconnect xbox: %v", err)
		writeErr(w, http.StatusInternalServerError, "internal", "erro interno")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// A chave vai primeiro: sem TOKEN_ENCRYPTION_KEY nada é gravado e o XUID não fica órfão.
func (s pgStore) connectXbox(ctx context.Context, userID, apiKey, xuid, gamertag string) error {
	if err := s.setToken(ctx, userID, xboxProvider, apiKey); err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `
		DELETE FROM games WHERE user_id = $1 AND provider = $2
		AND (SELECT xbox_xuid IS DISTINCT FROM $3 FROM users WHERE id = $1)`, userID, xboxProvider, xuid); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET xbox_xuid = $2, xbox_gamertag = $3 WHERE id = $1`, userID, xuid, gamertag); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s pgStore) disconnectXbox(ctx context.Context, userID string) error {
	if _, err := s.pool.Exec(ctx, `UPDATE users SET xbox_xuid = NULL, xbox_gamertag = NULL WHERE id = $1`, userID); err != nil {
		return err
	}
	return s.deleteToken(ctx, userID, xboxProvider)
}
