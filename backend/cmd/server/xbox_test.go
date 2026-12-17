package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func xboxAgainst(srv *httptest.Server) *httpXbox {
	x := newHTTPXbox("SECRETKEY")
	x.apiURL = srv.URL
	return x
}

// hits conta as requisições que chegaram ao servidor falso (para provar que o 429 interrompe a rodada).
func xboxServer(hits *atomic.Int32) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Header.Get("X-Authorization") != "SECRETKEY" {
			w.WriteHeader(401)
			return
		}
		switch r.URL.Path {
		case "/v2/account":
			w.Write([]byte(`{"profileUsers":[{"id":"123","settings":[{"id":"Gamertag","value":"Alice"}]}]}`))
		case "/v2/titleHistory/123":
			w.Write([]byte(`{"titles":[{"titleId":"10","name":"Halo","displayImage":"https://img/halo.png"},{"titleId":"11","name":"Forza"},{"name":"sem id"}]}`))
		case "/v2/achievements/player/123/10":
			if r.URL.Query().Get("continuationToken") == "" {
				w.Write([]byte(`{"achievements":[{"id":"1","name":"A","description":"d","progressState":"Achieved","isSecret":false,
				 "progression":{"timeUnlocked":"2024-01-02T03:04:05Z"},"mediaAssets":[{"url":"https://img/a.png"}],"rarity":{"currentPercentage":25.5}}],
				 "pagingInfo":{"continuationToken":"next"}}`))
			} else {
				w.Write([]byte(`{"achievements":[{"id":"2","name":"B","progressState":"NotStarted","isSecret":true,"progression":{"timeUnlocked":"0001-01-01T00:00:00Z"},"rarity":{"currentPercentage":5}}],"pagingInfo":{"continuationToken":""}}`))
			}
		case "/v2/achievements/player/123/11":
			w.Write([]byte(`{"achievements":[],"pagingInfo":{}}`))
		case "/v2/achievements/player/123/429":
			w.WriteHeader(429)
		default:
			w.WriteHeader(500)
		}
	}))
}

func TestXboxAccount(t *testing.T) {
	var hits atomic.Int32
	srv := xboxServer(&hits)
	defer srv.Close()
	xuid, gt, err := xboxAgainst(srv).account(context.Background())
	if err != nil || xuid != "123" || gt != "Alice" {
		t.Fatalf("%q %q %v", xuid, gt, err)
	}
	bad := xboxAgainst(srv)
	bad.apiKey = "WRONG"
	if _, _, err := bad.account(context.Background()); !errors.Is(err, errXboxInvalid) {
		t.Fatalf("chave errada: %v", err)
	}
}

func TestXboxGames(t *testing.T) {
	var hits atomic.Int32
	srv := xboxServer(&hits)
	defer srv.Close()
	gs, err := xboxAgainst(srv).games(context.Background(), "123")
	if err != nil || len(gs) != 2 {
		t.Fatalf("%+v %v", gs, err)
	}
	if gs[0].externalID != "10" || gs[0].name != "Halo" || gs[0].imageURL != "https://img/halo.png" || gs[0].playtimeMinutes != 0 {
		t.Errorf("campos: %+v", gs[0])
	}
}

func TestXboxAchievementsPagedAndEmpty(t *testing.T) {
	var hits atomic.Int32
	srv := xboxServer(&hits)
	defer srv.Close()
	x := xboxAgainst(srv)
	as, err := x.achievements(context.Background(), "123", "10")
	if err != nil || len(as) != 2 {
		t.Fatalf("%+v %v", as, err)
	}
	a, b := as[0], as[1]
	if !a.unlocked || a.unlockedAt == nil || a.unlockedAt.Year() != 2024 || a.rarityPercent != 25.5 || a.iconURL != "https://img/a.png" {
		t.Errorf("desbloqueada: %+v", a)
	}
	if b.unlocked || b.unlockedAt != nil || !b.hidden || b.rarityPercent != 5 {
		t.Errorf("bloqueada: %+v", b)
	}
	if as, err := x.achievements(context.Background(), "123", "11"); err != nil || len(as) != 0 {
		t.Errorf("sem conquistas: %+v %v", as, err)
	}
	if _, err := x.achievements(context.Background(), "123", "99"); err == nil || strings.Contains(err.Error(), "SECRETKEY") {
		t.Errorf("erro HTTP esperado, sem vazar a chave: %v", err)
	}
}

func TestXboxRateLimitStopsRound(t *testing.T) {
	var hits atomic.Int32
	srv := xboxServer(&hits)
	defer srv.Close()
	x := xboxAgainst(srv)
	if _, err := x.achievements(context.Background(), "123", "429"); !errors.Is(err, errXboxRateLimited) {
		t.Fatalf("429: %v", err)
	}
	before := hits.Load()
	if _, err := x.achievements(context.Background(), "123", "10"); !errors.Is(err, errXboxRateLimited) {
		t.Fatalf("depois do 429: %v", err)
	}
	if hits.Load() != before {
		t.Error("após 429 não pode haver nova requisição ao OpenXBL")
	}
}

type fakeXboxStore struct {
	connected     bool
	xuid, gt, key string
	connectErr    error
}

func (f *fakeXboxStore) connectXbox(_ context.Context, _, key, xuid, gt string) error {
	if f.connectErr != nil {
		return f.connectErr
	}
	f.connected, f.key, f.xuid, f.gt = true, key, xuid, gt
	return nil
}
func (f *fakeXboxStore) disconnectXbox(context.Context, string) error {
	f.connected = false
	return nil
}

type fakeXboxClient struct{ err error }

func (f fakeXboxClient) account(context.Context) (string, string, error) {
	return "123", "Alice", f.err
}
func (fakeXboxClient) games(context.Context, string) ([]game, error) { return nil, nil }
func (fakeXboxClient) achievements(context.Context, string, string) ([]achievement, error) {
	return nil, nil
}

func TestXboxConnectHandler(t *testing.T) {
	for _, c := range []struct {
		name       string
		body       string
		validate   error
		connectErr error
		want       int
		stored     bool
	}{
		{"ok", `{"apiKey":" K "}`, nil, nil, 204, true},
		{"sem campo", `{}`, nil, nil, 400, false},
		{"json inválido", `x`, nil, nil, 400, false},
		{"recusada", `{"apiKey":"K"}`, errXboxInvalid, nil, 422, false},
		{"OpenXBL fora do ar", `{"apiKey":"K"}`, errors.New("HTTP 500"), nil, 502, false},
		{"429", `{"apiKey":"K"}`, errXboxRateLimited, nil, 502, false},
		{"sem chave de cifra", `{"apiKey":"K"}`, nil, errNoTokenKey, 500, false},
	} {
		st := &fakeXboxStore{connectErr: c.connectErr}
		synced := false
		h := xboxHandlers{store: st,
			client: func(string) xboxClient { return fakeXboxClient{c.validate} },
			sync: func(context.Context, user, string, xboxClient) error {
				synced = true
				return errors.New("falha ignorada")
			}}
		rec := httptest.NewRecorder()
		h.connect(rec, httptest.NewRequest("PUT", "/integrations/xbox", strings.NewReader(c.body)), user{ID: "u"})
		if rec.Code != c.want || st.connected != c.stored || (c.stored && (st.xuid != "123" || st.gt != "Alice" || st.key != "K")) {
			t.Errorf("%s: status %d (want %d), stored %v", c.name, rec.Code, c.want, st.connected)
		}
		if synced != c.stored {
			t.Errorf("%s: sync=%v", c.name, synced)
		}
		if strings.Contains(rec.Body.String(), `"K"`) {
			t.Errorf("%s: resposta vazou a chave", c.name)
		}
	}
}

func TestXboxDisconnectHandler(t *testing.T) {
	st := &fakeXboxStore{connected: true}
	rec := httptest.NewRecorder()
	xboxHandlers{store: st}.disconnect(rec, httptest.NewRequest("DELETE", "/integrations/xbox", nil), user{ID: "u"})
	if rec.Code != 204 || st.connected {
		t.Fatalf("status %d, connected %v", rec.Code, st.connected)
	}
}

type fakeXboxSyncStore struct {
	fakeAchStore
	provider string
	n        int
}

func (f *fakeXboxSyncStore) upsertGames(_ context.Context, _, p string, gs []game) error {
	f.provider, f.n = p, len(gs)
	return nil
}

func TestSyncXboxGamesStoresProvider(t *testing.T) {
	var hits atomic.Int32
	srv := xboxServer(&hits)
	defer srv.Close()
	st := &fakeXboxSyncStore{}
	if err := syncXboxGames(context.Background(), xboxAgainst(srv), st, "u", "123"); err != nil || st.provider != "xbox" || st.n != 2 {
		t.Fatalf("%v %+v", err, st)
	}
}

// GET /me serializa `user`: o gamertag aparece só quando conectado e o XUID nunca.
func TestUserJSONXboxGamertag(t *testing.T) {
	b, _ := json.Marshal(user{ID: "u", XboxXUID: "123", XboxGamertag: "Alice"})
	if !strings.Contains(string(b), `"xboxGamertag":"Alice"`) || strings.Contains(string(b), "123") {
		t.Errorf("conectado: %s", b)
	}
	b, _ = json.Marshal(user{ID: "u"})
	if strings.Contains(string(b), "xbox") {
		t.Errorf("não conectado: %s", b)
	}
}
