package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type fakePinger struct{ err error }

func (f fakePinger) Ping(context.Context) error { return f.err }

func TestLoadConfig(t *testing.T) {
	if _, err := loadConfig(func(string) string { return "" }); err == nil {
		t.Fatal("want error when DATABASE_URL is missing")
	}
	c, err := loadConfig(func(k string) string {
		if k == "DATABASE_URL" {
			return "postgres://x"
		}
		return ""
	})
	if err != nil || c.port != "8080" || c.appURL != "http://localhost:5173" || c.steamAPIKey != "" {
		t.Fatalf("got %+v, %v", c, err)
	}
	c, _ = loadConfig(func(k string) string {
		return map[string]string{"DATABASE_URL": "postgres://x", "STEAM_API_KEY": "k", "APP_URL": "https://app.example/"}[k]
	})
	if c.steamAPIKey != "k" || c.appURL != "https://app.example" {
		t.Fatalf("got %+v", c)
	}
}

func TestLoadConfigSyncInterval(t *testing.T) {
	for in, want := range map[string]time.Duration{"": 6 * time.Hour, "1h": time.Hour, "0": 0} {
		c, err := loadConfig(func(k string) string { return map[string]string{"DATABASE_URL": "x", "SYNC_INTERVAL": in}[k] })
		if err != nil || c.syncInterval != want {
			t.Fatalf("%q: got %v, %v", in, c.syncInterval, err)
		}
	}
	for _, in := range []string{"abc", "-1h", "5", "1s"} {
		if _, err := loadConfig(func(k string) string { return map[string]string{"DATABASE_URL": "x", "SYNC_INTERVAL": in}[k] }); err == nil {
			t.Fatalf("%q: want error", in)
		}
	}
}

func TestHealth(t *testing.T) {
	for _, tc := range []struct {
		err  error
		code int
	}{{nil, 200}, {errors.New("down"), 503}} {
		rec := httptest.NewRecorder()
		healthHandler(fakePinger{tc.err})(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
		if rec.Code != tc.code {
			t.Errorf("err=%v: got %d, want %d", tc.err, rec.Code, tc.code)
		}
	}
}

func TestLoadConfigCORSOrigins(t *testing.T) {
	get := func(v string) func(string) string {
		return func(k string) string { return map[string]string{"DATABASE_URL": "x", "CORS_ORIGINS": v}[k] }
	}
	c, _ := loadConfig(get(""))
	if len(c.corsOrigins) != 0 {
		t.Fatalf("vazio: %v", c.corsOrigins)
	}
	c, _ = loadConfig(get("tauri://localhost, http://tauri.localhost/ ,"))
	if len(c.corsOrigins) != 2 || c.corsOrigins[0] != "tauri://localhost" || c.corsOrigins[1] != "http://tauri.localhost" {
		t.Fatalf("got %v", c.corsOrigins)
	}
}
