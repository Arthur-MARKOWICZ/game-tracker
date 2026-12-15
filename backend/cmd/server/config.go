package main

import (
	"errors"
	"strings"
)

type config struct {
	databaseURL string
	port        string
	steamAPIKey string // opcional: sem ela só o login responde 500
	appURL      string // origem que o navegador vê; sem barra final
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
	return c, nil
}
