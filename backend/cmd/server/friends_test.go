package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const (
	uA = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	uB = "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
	uC = "cccccccc-cccc-cccc-cccc-cccccccccccc"
)

// fakeFriends: A e B são amigos; A tem pedido pendente enviado a C.
type fakeFriends struct{ err error }

func (f fakeFriends) requestFriend(_ context.Context, _, steamID string) error {
	switch steamID {
	case "none":
		return errFriendNotFound
	case "dup":
		return errFriendConflict
	}
	return f.err
}
func (fakeFriends) acceptFriend(_ context.Context, me, other string) (bool, error) {
	return me == uC && other == uA, nil
}
func (fakeFriends) removeFriend(_ context.Context, me, other string) (bool, error) {
	return me == uA && other == uB, nil
}
func (fakeFriends) listFriends(context.Context, string) ([]friendView, error) {
	return []friendView{}, nil
}
func (fakeFriends) listRequests(context.Context, string) ([]friendView, []friendView, error) {
	return []friendView{{ID: uB, DisplayName: "B"}}, []friendView{}, nil
}
func (fakeFriends) areFriends(_ context.Context, a, b string) (bool, error) {
	return a == uA && b == uB, nil
}
func (fakeFriends) sharedGames(context.Context, string, string) ([]sharedGame, error) {
	return []sharedGame{}, nil
}
func (fakeFriends) compareAchievements(_ context.Context, _, _, gameID string) ([]achievementComparison, bool, error) {
	if gameID != gameA {
		return nil, false, nil
	}
	return []achievementComparison{{ID: "X", Name: "X", Mine: achievementSide{Unlocked: true}}}, true, nil
}

func friendsMux() http.Handler {
	mux := http.NewServeMux()
	h := friendHandlers{store: fakeFriends{}, games: fakeGames{uB: {{ID: "g", Name: "G"}}}}
	h.register(mux, func(next func(http.ResponseWriter, *http.Request, user)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) { next(w, r, user{ID: r.Header.Get("X-U"), SteamID: "me"}) }
	})
	return mux
}

func call(uid, method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("X-U", uid)
	rec := httptest.NewRecorder()
	friendsMux().ServeHTTP(rec, r)
	return rec
}

func TestFriendRequestStatuses(t *testing.T) {
	for _, tc := range []struct {
		body string
		want int
	}{
		{`{"steamId":"765"}`, 201}, {`{"steamId":"none"}`, 404}, {`{"steamId":"dup"}`, 409},
		{`{"steamId":"me"}`, 400}, {`{}`, 400}, {`nope`, 400},
	} {
		if rec := call(uA, "POST", "/friends/requests", tc.body); rec.Code != tc.want {
			t.Errorf("%s: got %d, want %d", tc.body, rec.Code, tc.want)
		}
	}
}

func TestFriendAcceptAndRemove(t *testing.T) {
	for _, tc := range []struct {
		uid, method, path string
		want              int
	}{
		{uC, "POST", "/friends/requests/" + uA + "/accept", 204},
		{uA, "POST", "/friends/requests/" + uC + "/accept", 404}, // remetente não aceita o próprio pedido
		{uA, "DELETE", "/friends/" + uB, 204},
		{uA, "DELETE", "/friends/" + uC, 404},
		{uA, "DELETE", "/friends/not-a-uuid", 404},
	} {
		if rec := call(tc.uid, tc.method, tc.path, ""); rec.Code != tc.want {
			t.Errorf("%s %s: got %d, want %d", tc.method, tc.path, rec.Code, tc.want)
		}
	}
}

func TestFriendDataOnlyForAcceptedFriends(t *testing.T) {
	for _, route := range []string{"/games", "/shared-games", "/shared-games/" + gameA + "/achievements"} {
		if rec := call(uA, "GET", "/friends/"+uB+route, ""); rec.Code != 200 {
			t.Errorf("amigo %s: got %d", route, rec.Code)
		}
		for _, other := range []string{uC, "not-a-uuid"} {
			if rec := call(uA, "GET", "/friends/"+other+route, ""); rec.Code != 404 {
				t.Errorf("não amigo %s %s: got %d", other, route, rec.Code)
			}
		}
	}
	rec := call(uA, "GET", "/friends/"+uB+"/games", "")
	var gs []gameView
	json.NewDecoder(rec.Body).Decode(&gs)
	if len(gs) != 1 || gs[0].ID != "g" {
		t.Errorf("jogos do amigo: %+v", gs)
	}
	if rec := call(uA, "GET", "/friends/"+uB+"/games?sort=x", ""); rec.Code != 400 {
		t.Errorf("sort inválido: %d", rec.Code)
	}
	if rec := call(uA, "GET", "/friends/"+uB+"/shared-games/"+gameB+"/achievements", ""); rec.Code != 404 {
		t.Errorf("jogo sem comparação: %d", rec.Code)
	}
}

func TestFriendListsAreArrays(t *testing.T) {
	rec := call(uA, "GET", "/friends/requests", "")
	var out struct{ Incoming, Outgoing []friendView }
	if json.NewDecoder(rec.Body).Decode(&out); len(out.Incoming) != 1 || out.Outgoing == nil {
		t.Errorf("requests: %+v", out)
	}
	if rec := call(uA, "GET", "/friends", ""); strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Errorf("amigos vazios: %q", rec.Body.String())
	}
}

func TestFriendRoutesRequireSession(t *testing.T) {
	a, _, h := setup(fakeSteam{id: "765"}, "http://app")
	friendHandlers{store: fakeFriends{}, games: fakeGames{}}.register(h.(*http.ServeMux), a.require)
	for _, tc := range [][2]string{
		{"GET", "/friends"}, {"GET", "/friends/requests"}, {"POST", "/friends/requests"},
		{"POST", "/friends/requests/" + uB + "/accept"}, {"DELETE", "/friends/" + uB},
		{"GET", "/friends/" + uB + "/games"}, {"GET", "/friends/" + uB + "/shared-games"},
		{"GET", "/friends/" + uB + "/shared-games/" + gameA + "/achievements"},
	} {
		if rec := do(h, tc[0], tc[1], nil); rec.Code != 401 {
			t.Errorf("%s %s sem sessão: %d", tc[0], tc[1], rec.Code)
		}
	}
}

func TestFriendRequestTrimsSteamID(t *testing.T) {
	if rec := call(uA, "POST", "/friends/requests", `{"steamId":" me "}`); rec.Code != 400 {
		t.Errorf("steamId próprio com espaços: %d", rec.Code)
	}
	if rec := call(uA, "POST", "/friends/requests", `{"steamId":"   "}`); rec.Code != 400 {
		t.Errorf("steamId em branco: %d", rec.Code)
	}
}
