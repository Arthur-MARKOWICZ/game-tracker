package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

const testApp = "http://localhost:5173"

func assertion() url.Values {
	return url.Values{
		"openid.mode":       {"id_res"},
		"openid.return_to":  {testApp + callbackPath},
		"openid.claimed_id": {"https://steamcommunity.com/openid/id/76561198000000000"},
		"openid.identity":   {"https://steamcommunity.com/openid/id/76561198000000000"},
		"openid.signed":     {"signed,op_endpoint,claimed_id,identity,return_to"},
		"openid.sig":        {"x"},
	}
}

func steamAgainst(srv *httptest.Server) *httpSteam {
	s := newHTTPSteam("KEY", testApp)
	s.openidURL, s.apiURL = srv.URL+"/openid", srv.URL
	return s
}

func TestVerify(t *testing.T) {
	var gotMode string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		gotMode = r.PostForm.Get("openid.mode")
		w.Write([]byte("ns:http://specs.openid.net/auth/2.0\nis_valid:" + r.PostForm.Get("openid.sig") + "\n"))
	}))
	defer srv.Close()
	s := steamAgainst(srv)

	id, err := s.verify(context.Background(), func() url.Values { q := assertion(); q.Set("openid.sig", "true"); return q }())
	if err != nil || id != "76561198000000000" || gotMode != "check_authentication" {
		t.Fatalf("valid: id=%q err=%v mode=%q", id, err, gotMode)
	}
	if _, err := s.verify(context.Background(), assertion()); !errors.Is(err, errInvalidAssertion) { // sig "x" => is_valid:x
		t.Fatalf("is_valid:false: got %v", err)
	}
	for name, mut := range map[string]func(url.Values){
		"return_to alheio":    func(q url.Values) { q.Set("openid.return_to", "https://evil.example"+callbackPath) },
		"claimed_id inválido": func(q url.Values) { q.Set("openid.claimed_id", "https://evil.example/openid/id/76561198000000000") },
		"identity diferente":  func(q url.Values) { q.Set("openid.identity", "https://steamcommunity.com/openid/id/76561198000000001") },
		"claimed_id repetido": func(q url.Values) {
			q.Add("openid.claimed_id", "https://steamcommunity.com/openid/id/76561198000000001")
		},
		"mode cancelado":        func(q url.Values) { q.Set("openid.mode", "cancel") },
		"return_to sem assinar": func(q url.Values) { q.Set("openid.signed", "signed,claimed_id,identity") },
	} {
		q := assertion()
		q.Set("openid.sig", "true")
		mut(q)
		if _, err := s.verify(context.Background(), q); !errors.Is(err, errInvalidAssertion) {
			t.Errorf("%s: got %v, want errInvalidAssertion", name, err)
		}
	}
}

func TestLoginURL(t *testing.T) {
	u := newHTTPSteam("k", testApp).loginURL()
	if !strings.HasPrefix(u, "https://steamcommunity.com/openid/login?") || !strings.Contains(u, url.QueryEscape(testApp+callbackPath)) {
		t.Fatal(u)
	}
}

func TestProfile(t *testing.T) {
	owned := `{"response":{"game_count":1,"games":[{"appid":1}]}}`
	status := 200
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "GetPlayerSummaries") {
			w.Write([]byte(`{"response":{"players":[{"personaname":"Ana","avatarfull":"https://a/b.jpg"}]}}`))
			return
		}
		w.WriteHeader(status)
		w.Write([]byte(owned))
	}))
	defer srv.Close()
	s := steamAgainst(srv)

	p, err := s.profile(context.Background(), "1")
	if err != nil || p.displayName != "Ana" || p.avatarURL != "https://a/b.jpg" || !p.gameDetailsPublic {
		t.Fatalf("public: %+v %v", p, err)
	}
	owned = `{"response":{}}`
	if p, _ = s.profile(context.Background(), "1"); p.gameDetailsPublic {
		t.Error("resposta vazia deve ser privado")
	}
	owned = `{"response":{"game_count":0,"games":[]}}`
	if p, _ = s.profile(context.Background(), "1"); !p.gameDetailsPublic {
		t.Error("games:[] presente deve ser público")
	}
	status = 500
	if _, err := s.profile(context.Background(), "1"); err == nil {
		t.Error("want error on HTTP 500")
	}
}
