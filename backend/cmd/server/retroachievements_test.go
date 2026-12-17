package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func raAgainst(srv *httptest.Server) *httpRA {
	r := newHTTPRA("alice", "SECRETKEY")
	r.apiURL, r.mediaURL = srv.URL, "https://media.test"
	return r
}

func raServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("y") != "SECRETKEY" {
			w.WriteHeader(401)
			return
		}
		switch r.URL.Path {
		case "/API_GetUserProfile.php":
			if q.Get("u") == "alice" {
				w.Write([]byte(`{"User":"alice"}`))
			} else {
				w.Write([]byte(`{}`))
			}
		case "/API_GetUserCompletionProgress.php":
			if q.Get("o") == "0" {
				w.Write([]byte(`{"Total":501,"Results":[{"GameID":1,"Title":"Sonic","ImageIcon":"/Images/1.png"}]}`))
			} else {
				w.Write([]byte(`{"Total":501,"Results":[{"GameID":2,"Title":"Mario","ImageIcon":""}]}`))
			}
		case "/API_GetGameInfoAndUserProgress.php":
			switch q.Get("g") {
			case "1":
				w.Write([]byte(`{"NumDistinctPlayers":100,"Achievements":{
				 "10":{"ID":10,"Title":"A","Description":"d","BadgeName":"111","NumAwarded":25,"DateEarned":"2024-01-02 03:04:05"},
				 "11":{"ID":11,"Title":"B","Description":"e","BadgeName":"222","NumAwarded":5}}}`))
			case "2":
				w.Write([]byte(`{"NumDistinctPlayers":100,"Achievements":[]}`))
			default:
				w.WriteHeader(500)
			}
		default:
			w.WriteHeader(404)
		}
	}))
}

func TestRAValidate(t *testing.T) {
	srv := raServer()
	defer srv.Close()
	if err := raAgainst(srv).validate(context.Background()); err != nil {
		t.Fatal(err)
	}
	bad := raAgainst(srv)
	bad.apiKey = "WRONG"
	if err := bad.validate(context.Background()); !errors.Is(err, errRAInvalid) {
		t.Fatalf("chave errada: %v", err)
	}
	bad = raAgainst(srv)
	bad.username = "ghost"
	if err := bad.validate(context.Background()); !errors.Is(err, errRAInvalid) {
		t.Fatalf("perfil inexistente: %v", err)
	}
}

func TestRAGamesPaginated(t *testing.T) {
	srv := raServer()
	defer srv.Close()
	gs, err := raAgainst(srv).games(context.Background(), "alice")
	if err != nil || len(gs) != 2 {
		t.Fatalf("games: %+v %v", gs, err)
	}
	if gs[0].externalID != "1" || gs[0].name != "Sonic" || gs[0].imageURL != "https://media.test/Images/1.png" || gs[0].playtimeMinutes != 0 || gs[1].imageURL != "" {
		t.Errorf("campos: %+v", gs)
	}
}

func TestRAAchievements(t *testing.T) {
	srv := raServer()
	defer srv.Close()
	r := raAgainst(srv)
	as, err := r.achievements(context.Background(), "alice", "1")
	if err != nil || len(as) != 2 {
		t.Fatalf("%+v %v", as, err)
	}
	by := map[string]achievement{as[0].apiName: as[0], as[1].apiName: as[1]}
	a, b := by["10"], by["11"]
	if !a.unlocked || a.unlockedAt == nil || a.unlockedAt.Year() != 2024 || a.rarityPercent != 25 || a.iconURL != "https://media.test/Badge/111.png" {
		t.Errorf("desbloqueada: %+v", a)
	}
	if b.unlocked || b.unlockedAt != nil || b.rarityPercent != 5 || b.iconURL != "https://media.test/Badge/222_lock.png" {
		t.Errorf("bloqueada: %+v", b)
	}
	if as, err := r.achievements(context.Background(), "alice", "2"); err != nil || len(as) != 0 {
		t.Errorf("sem conquistas: %+v %v", as, err)
	}
	if _, err := r.achievements(context.Background(), "alice", "3"); err == nil || strings.Contains(err.Error(), "SECRETKEY") {
		t.Errorf("erro HTTP esperado, sem vazar a chave: %v", err)
	}
}

type fakeRAStore struct {
	connected     bool
	username, key string
	connectErr    error
}

func (f *fakeRAStore) connectRA(_ context.Context, _, username, key string) error {
	if f.connectErr != nil {
		return f.connectErr
	}
	f.connected, f.username, f.key = true, username, key
	return nil
}
func (f *fakeRAStore) disconnectRA(context.Context, string) error { f.connected = false; return nil }

type fakeRAClient struct{ err error }

func (f fakeRAClient) validate(context.Context) error              { return f.err }
func (fakeRAClient) games(context.Context, string) ([]game, error) { return nil, nil }
func (fakeRAClient) achievements(context.Context, string, string) ([]achievement, error) {
	return nil, nil
}

func TestRAConnectHandler(t *testing.T) {
	for _, c := range []struct {
		name       string
		body       string
		validate   error
		connectErr error
		want       int
		stored     bool
	}{
		{"ok", `{"username":" alice ","apiKey":"K"}`, nil, nil, 204, true},
		{"sem campo", `{"username":"alice"}`, nil, nil, 400, false},
		{"json inválido", `x`, nil, nil, 400, false},
		{"recusada", `{"username":"alice","apiKey":"K"}`, errRAInvalid, nil, 422, false},
		{"RA fora do ar", `{"username":"alice","apiKey":"K"}`, errors.New("HTTP 500"), nil, 502, false},
		{"sem chave de cifra", `{"username":"alice","apiKey":"K"}`, nil, errNoTokenKey, 500, false},
	} {
		st := &fakeRAStore{connectErr: c.connectErr}
		synced := false
		h := raHandlers{store: st,
			client: func(string, string) raClient { return fakeRAClient{c.validate} },
			sync: func(context.Context, user, string, raClient) error {
				synced = true
				return errors.New("falha ignorada")
			}}
		rec := httptest.NewRecorder()
		h.connect(rec, httptest.NewRequest("PUT", "/integrations/retroachievements", strings.NewReader(c.body)), user{ID: "u"})
		if rec.Code != c.want || st.connected != c.stored || (c.stored && (st.username != "alice" || st.key != "K")) {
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

func TestRADisconnectHandler(t *testing.T) {
	st := &fakeRAStore{connected: true}
	rec := httptest.NewRecorder()
	raHandlers{store: st}.disconnect(rec, httptest.NewRequest("DELETE", "/integrations/retroachievements", nil), user{ID: "u"})
	if rec.Code != 204 || st.connected {
		t.Fatalf("status %d, connected %v", rec.Code, st.connected)
	}
}

func TestSyncEachIndependent(t *testing.T) {
	var ran []string
	f := func(name string, err error) func(context.Context, user) error {
		return func(context.Context, user) error { ran = append(ran, name); return err }
	}
	err := syncEach(context.Background(), user{}, f("steam", errors.New("boom")), f("ra", nil))
	if err == nil || len(ran) != 2 {
		t.Fatalf("err=%v ran=%v", err, ran)
	}
}

// Roda só com RA_USERNAME e RA_API_KEY (conta real); confere o parser contra a API de verdade.
func TestRALive(t *testing.T) {
	user, key := os.Getenv("RA_USERNAME"), os.Getenv("RA_API_KEY")
	if user == "" || key == "" {
		t.Skip("RA_USERNAME/RA_API_KEY não definidas")
	}
	ctx := context.Background()
	r := newHTTPRA(user, key)
	if err := r.validate(ctx); err != nil {
		t.Fatalf("validate: %v", err)
	}
	gs, err := r.games(ctx, user)
	if err != nil || len(gs) == 0 {
		t.Fatalf("games: %d %v", len(gs), err)
	}
	t.Logf("%d jogos; primeiro: %+v", len(gs), gs[0])
	for _, g := range gs {
		as, err := r.achievements(ctx, user, g.externalID)
		if err != nil {
			t.Fatalf("achievements %s: %v", g.externalID, err)
		}
		if len(as) > 0 {
			t.Logf("%s: %d conquistas; primeira: %+v", g.name, len(as), as[0])
			return
		}
	}
}
