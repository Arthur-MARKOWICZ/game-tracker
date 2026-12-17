package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
)

type config struct {
	databaseURL  string
	port         string
	steamAPIKey  string        // opcional: sem ela só o login responde 500
	appURL       string        // origem que o navegador vê; sem barra final
	syncInterval time.Duration // 0 desliga o job periódico
	tokenKey     []byte        // 32 bytes (AES-256); nil = tokens de terceiros indisponíveis
	corsOrigins  []string      // origens (ex.: tauri://localhost) com acesso cross-origin e cookie; vazio = desligado
}

func loadConfig(getenv func(string) string) (config, error) {
	c := config{
		databaseURL: getenv("DATABASE_URL"),
		port:        getenv("PORT"),
		steamAPIKey: getenv("STEAM_API_KEY"),
		appURL:      strings.TrimRight(getenv("APP_URL"), "/"),
	}
	if c.databaseURL == "" {
		return config{}, errors.New("DATABASE_URL is required")
	}
	if c.port == "" {
		c.port = "8080"
	}
	if c.appURL == "" {
		c.appURL = "http://localhost:5173"
	}
	for _, o := range strings.Split(getenv("CORS_ORIGINS"), ",") {
		if o = strings.TrimRight(strings.TrimSpace(o), "/"); o != "" {
			c.corsOrigins = append(c.corsOrigins, o)
		}
	}
	c.syncInterval = 6 * time.Hour
	if v := getenv("SYNC_INTERVAL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d < 0 || (d > 0 && d < time.Minute) {
			return config{}, fmt.Errorf("SYNC_INTERVAL must be a duration of 0 or at least 1m, got %q", v)
		}
		c.syncInterval = d
	}
	if v := getenv("TOKEN_ENCRYPTION_KEY"); v != "" {
		k, err := base64.StdEncoding.DecodeString(v)
		if err != nil || len(k) != 32 {
			return config{}, errors.New("TOKEN_ENCRYPTION_KEY must be 32 bytes in base64")
		}
		c.tokenKey = k
	}
	return c, nil
}
