package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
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
	if err != nil || c.port != "8080" {
		t.Fatalf("got %+v, %v", c, err)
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
