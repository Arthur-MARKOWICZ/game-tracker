package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
)

const (
	cookieName = "session"
	sessionTTL = 30 * 24 * time.Hour
)

type auth struct {
	appURL string
	// shortcut: sessões vencidas só são ignoradas na leitura, sem limpeza; adicionar job quando a tabela crescer
	steam    steamClient
	store    userStore
	loginURL string // vazio quando STEAM_API_KEY falta
	now      func() time.Time
	sync     func(ctx context.Context, u user) error // opcional: grava os jogos após o login
}

func writeErr(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": code, "message": msg}})
}

func hashToken(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

func (a *auth) setCookie(w http.ResponseWriter, value string, expires time.Time) {
	c := &http.Cookie{
		Name: cookieName, Value: value, Path: "/", Expires: expires,
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: strings.HasPrefix(a.appURL, "https://"),
	}
	if value == "" {
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
}

func (a *auth) login(w http.ResponseWriter, r *http.Request) {
	if a.loginURL == "" {
		writeErr(w, http.StatusInternalServerError, "steam_not_configured", "login com a Steam não está configurado")
		return
	}
	http.Redirect(w, r, a.loginURL, http.StatusFound)
}

func (a *auth) callback(w http.ResponseWriter, r *http.Request) {
	if a.loginURL == "" {
		writeErr(w, http.StatusInternalServerError, "steam_not_configured", "login com a Steam não está configurado")
		return
	}
	steamID, err := a.steam.verify(r.Context(), r.URL.Query())
	if errors.Is(err, errInvalidAssertion) {
		writeErr(w, http.StatusBadRequest, "invalid_login", "a Steam não confirmou o login")
		return
	}
	if err != nil {
		log.Printf("steam verify: %v", err)
		writeErr(w, http.StatusInternalServerError, "steam_unavailable", "não foi possível falar com a Steam")
		return
	}
	p, err := a.steam.profile(r.Context(), steamID)
	if err != nil {
		log.Printf("steam profile: %v", err)
		writeErr(w, http.StatusInternalServerError, "steam_unavailable", "não foi possível ler o perfil da Steam")
		return
	}
	u, err := a.store.upsertUser(r.Context(), steamID, p)
	if err != nil {
		log.Printf("upsert user: %v", err)
		writeErr(w, http.StatusInternalServerError, "internal", "erro interno")
		return
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		log.Printf("rand: %v", err)
		writeErr(w, http.StatusInternalServerError, "internal", "erro interno")
		return
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	exp := a.now().Add(sessionTTL)
	if err := a.store.createSession(r.Context(), hashToken(token), u.ID, exp); err != nil {
		log.Printf("create session: %v", err)
		writeErr(w, http.StatusInternalServerError, "internal", "erro interno")
		return
	}
	if a.sync != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
		if err := a.sync(ctx, u); err != nil {
			log.Printf("sync games: %v", err) // melhor esforço: não bloqueia o login
		}
		cancel()
	}
	a.setCookie(w, token, exp)
	http.Redirect(w, r, a.appURL+"/", http.StatusFound)
}

// require resolve o usuário da sessão ou responde 401; é o ponto de entrada para rotas protegidas.
func (a *auth) require(next func(w http.ResponseWriter, r *http.Request, u user)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "unauthorized", "sem sessão válida")
			return
		}
		u, err := a.store.userBySession(r.Context(), hashToken(c.Value))
		if errors.Is(err, errNoSession) {
			writeErr(w, http.StatusUnauthorized, "unauthorized", "sem sessão válida")
			return
		}
		if err != nil {
			log.Printf("session lookup: %v", err)
			writeErr(w, http.StatusInternalServerError, "internal", "erro interno")
			return
		}
		next(w, r, u)
	}
}

func (a *auth) me(w http.ResponseWriter, _ *http.Request, u user) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(u)
}

func (a *auth) logout(w http.ResponseWriter, r *http.Request, _ user) {
	c, _ := r.Cookie(cookieName) // require já garantiu o cookie
	if err := a.store.deleteSession(r.Context(), hashToken(c.Value)); err != nil {
		log.Printf("delete session: %v", err)
		writeErr(w, http.StatusInternalServerError, "internal", "erro interno")
		return
	}
	a.setCookie(w, "", time.Time{})
	w.WriteHeader(http.StatusNoContent)
}

func (a *auth) routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /auth/steam/login", a.login)
	mux.HandleFunc("GET "+callbackPath, a.callback)
	mux.HandleFunc("POST /auth/logout", a.require(a.logout))
	mux.HandleFunc("GET /me", a.require(a.me))
}
