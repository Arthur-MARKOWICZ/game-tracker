package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

type fakeSteam struct {
	id         string
	verifyErr  error
	prof       steamProfile
	profileErr error
}

func (f fakeSteam) verify(context.Context, url.Values) (string, error) { return f.id, f.verifyErr }
func (f fakeSteam) profile(context.Context, string) (steamProfile, error) {
	return f.prof, f.profileErr
}

type sess struct {
	userID string
	exp    time.Time
}

type memStore struct {
	users    map[string]user // por steamID
	sessions map[string]sess
	now      func() time.Time
}

func newMemStore(now func() time.Time) *memStore {
	return &memStore{users: map[string]user{}, sessions: map[string]sess{}, now: now}
}

func (m *memStore) upsertUser(_ context.Context, steamID string, p steamProfile) (user, error) {
	u, ok := m.users[steamID]
	if !ok {
		u = user{ID: "u" + steamID, SteamID: steamID}
	}
	u.DisplayName, u.AvatarURL, u.GameDetailsPublic = p.displayName, p.avatarURL, p.gameDetailsPublic
	m.users[steamID] = u
	return u, nil
}
func (m *memStore) createSession(_ context.Context, h []byte, uid string, exp time.Time) error {
	m.sessions[string(h)] = sess{uid, exp}
	return nil
}
func (m *memStore) userBySession(_ context.Context, h []byte) (user, error) {
	s, ok := m.sessions[string(h)]
	if !ok || !s.exp.After(m.now()) {
		return user{}, errNoSession
	}
	for _, u := range m.users {
		if u.ID == s.userID {
			return u, nil
		}
	}
	return user{}, errNoSession
}
func (m *memStore) deleteSession(_ context.Context, h []byte) error {
	delete(m.sessions, string(h))
	return nil
}

func setup(st steamClient, appURL string) (*auth, *memStore, http.Handler) {
	clock := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	store := newMemStore(func() time.Time { return clock })
	a := &auth{appURL: appURL, steam: st, store: store, loginURL: "https://steamcommunity.com/openid/login?x=1", now: func() time.Time { return clock }}
	mux := http.NewServeMux()
	a.routes(mux)
	return a, store, mux
}

func do(h http.Handler, method, path string, c *http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	if c != nil {
		r.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func sessionCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == cookieName {
			return c
		}
	}
	t.Fatal("no session cookie")
	return nil
}

func TestLoginFlow(t *testing.T) {
	fs := fakeSteam{id: "765", prof: steamProfile{displayName: "Ana", avatarURL: "https://a/b.jpg", gameDetailsPublic: false}}
	_, store, h := setup(fs, "https://app.example")

	if rec := do(h, "GET", "/auth/steam/login", nil); rec.Code != 302 || rec.Header().Get("Location") == "" {
		t.Fatalf("login: %d", rec.Code)
	}
	rec := do(h, "GET", callbackPath, nil)
	if rec.Code != 302 || rec.Header().Get("Location") != "https://app.example/" {
		t.Fatalf("callback: %d %s", rec.Code, rec.Header().Get("Location"))
	}
	c := sessionCookie(t, rec)
	if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || !c.Secure {
		t.Errorf("cookie flags: %+v", c)
	}
	if _, ok := store.sessions[c.Value]; ok {
		t.Error("token guardado em texto claro")
	}

	me := do(h, "GET", "/me", c)
	if me.Code != 200 || !strings.Contains(me.Body.String(), `"steamId":"765"`) || !strings.Contains(me.Body.String(), `"gameDetailsPublic":false`) {
		t.Fatalf("me: %d %s", me.Code, me.Body)
	}

	lo := do(h, "POST", "/auth/logout", c)
	if lo.Code != 204 || sessionCookie(t, lo).MaxAge >= 0 {
		t.Fatalf("logout: %d, cookie %+v", lo.Code, lo.Result().Cookies())
	}
	if rec := do(h, "GET", "/me", c); rec.Code != 401 {
		t.Fatalf("me após logout: %d", rec.Code)
	}
	if rec := do(h, "POST", "/auth/logout", nil); rec.Code != 401 {
		t.Fatalf("logout sem sessão: %d", rec.Code)
	}
}

func TestRepeatLoginUpdatesProfile(t *testing.T) {
	a, store, h := setup(fakeSteam{id: "765", prof: steamProfile{displayName: "Ana"}}, "http://localhost:5173")
	do(h, "GET", callbackPath, nil)
	a.steam = fakeSteam{id: "765", prof: steamProfile{displayName: "Ana 2", gameDetailsPublic: true}}
	rec := do(h, "GET", callbackPath, nil)
	if len(store.users) != 1 || store.users["765"].DisplayName != "Ana 2" || !store.users["765"].GameDetailsPublic {
		t.Fatalf("users: %+v", store.users)
	}
	if sessionCookie(t, rec).Secure {
		t.Error("Secure não deve ser definido em http")
	}
}

func TestCallbackFailures(t *testing.T) {
	for name, fs := range map[string]fakeSteam{
		"asserção rejeitada": {verifyErr: errInvalidAssertion},
	} {
		_, _, h := setup(fs, testApp)
		rec := do(h, "GET", callbackPath, nil)
		if rec.Code != 400 || len(rec.Result().Cookies()) != 0 || !strings.Contains(rec.Body.String(), `"code":"invalid_login"`) {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	for name, fs := range map[string]fakeSteam{
		"steam fora (verify)":  {verifyErr: errors.New("boom")},
		"steam fora (profile)": {id: "1", profileErr: errors.New("boom")},
	} {
		_, store, h := setup(fs, testApp)
		rec := do(h, "GET", callbackPath, nil)
		if rec.Code != 500 || len(rec.Result().Cookies()) != 0 || len(store.sessions) != 0 {
			t.Errorf("%s: %d", name, rec.Code)
		}
	}
}

func TestNotConfigured(t *testing.T) {
	a, _, h := setup(fakeSteam{}, testApp)
	a.loginURL = ""
	for _, p := range []string{"/auth/steam/login", callbackPath} {
		if rec := do(h, "GET", p, nil); rec.Code != 500 || !strings.Contains(rec.Body.String(), `"error"`) {
			t.Errorf("%s: %d", p, rec.Code)
		}
	}
}

func TestSessionRequired(t *testing.T) {
	a, store, h := setup(fakeSteam{id: "765", prof: steamProfile{displayName: "Ana"}}, testApp)
	if rec := do(h, "GET", "/me", nil); rec.Code != 401 {
		t.Errorf("sem cookie: %d", rec.Code)
	}
	if rec := do(h, "GET", "/me", &http.Cookie{Name: cookieName, Value: "desconhecido"}); rec.Code != 401 {
		t.Errorf("desconhecido: %d", rec.Code)
	}
	c := sessionCookie(t, do(h, "GET", callbackPath, nil))
	store.now = func() time.Time { return a.now().Add(sessionTTL + time.Second) }
	if rec := do(h, "GET", "/me", c); rec.Code != 401 {
		t.Errorf("vencida: %d", rec.Code)
	}
}

func TestLoginReturn(t *testing.T) {
	a, _, h := setup(fakeSteam{id: "765"}, "https://app.example")
	a.origins = []string{"tauri://localhost"}

	rec := do(h, "GET", "/auth/steam/login?return=https://evil.example", nil)
	if rec.Code != 400 || rec.Header().Get("Location") != "" {
		t.Fatalf("return fora da lista: %d", rec.Code)
	}
	rec = do(h, "GET", "/auth/steam/login?return=tauri://localhost", nil)
	var rc *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == returnCookie {
			rc = c
		}
	}
	if rec.Code != 302 || rc == nil {
		t.Fatalf("login com return: %d %v", rec.Code, rc)
	}
	rec = do(h, "GET", callbackPath, rc)
	if rec.Code != 302 || rec.Header().Get("Location") != "tauri://localhost/" {
		t.Fatalf("callback: %d %s", rec.Code, rec.Header().Get("Location"))
	}
	if c := sessionCookie(t, rec); c.SameSite != http.SameSiteNoneMode || !c.Secure || !c.HttpOnly {
		t.Fatalf("cookie cross-site: %+v", c)
	}
	// Sem return: APP_URL, e sem origens o cookie segue Lax.
	rec = do(h, "GET", callbackPath, nil)
	if rec.Header().Get("Location") != "https://app.example/" {
		t.Fatalf("sem return: %s", rec.Header().Get("Location"))
	}
	a.origins = nil
	if c := sessionCookie(t, do(h, "GET", callbackPath, nil)); c.SameSite != http.SameSiteLaxMode {
		t.Fatalf("sem origens: %+v", c)
	}
}
