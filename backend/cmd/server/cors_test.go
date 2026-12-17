package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORS(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })
	for _, tc := range []struct {
		name, method, origin string
		origins              []string
		code                 int
		wantOrigin           string
	}{
		{"permitida", "GET", "tauri://localhost", []string{"tauri://localhost"}, 200, "tauri://localhost"},
		{"desconhecida", "GET", "https://evil.example", []string{"tauri://localhost"}, 200, ""},
		{"lista vazia", "GET", "tauri://localhost", nil, 200, ""},
		{"preflight permitido", "OPTIONS", "tauri://localhost", []string{"tauri://localhost"}, 204, "tauri://localhost"},
		{"preflight desconhecido", "OPTIONS", "https://evil.example", []string{"tauri://localhost"}, 200, ""},
	} {
		r := httptest.NewRequest(tc.method, "/me", nil)
		r.Header.Set("Origin", tc.origin)
		rec := httptest.NewRecorder()
		withCORS(tc.origins, ok).ServeHTTP(rec, r)
		h := rec.Header()
		if rec.Code != tc.code || h.Get("Access-Control-Allow-Origin") != tc.wantOrigin {
			t.Errorf("%s: %d %q", tc.name, rec.Code, h.Get("Access-Control-Allow-Origin"))
		}
		if tc.wantOrigin != "" && h.Get("Access-Control-Allow-Credentials") != "true" {
			t.Errorf("%s: sem credenciais", tc.name)
		}
		if tc.method == "OPTIONS" && tc.wantOrigin != "" && h.Get("Access-Control-Allow-Methods") == "" {
			t.Errorf("%s: sem métodos", tc.name)
		}
	}
}
