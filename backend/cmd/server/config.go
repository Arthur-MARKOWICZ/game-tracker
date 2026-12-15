package main

import (
	"errors"
)

type config struct {
	databaseURL string
	port        string
}

func loadConfig(getenv func(string) string) (config, error) {
	c := config{databaseURL: getenv("DATABASE_URL"), port: getenv("PORT")}
	if c.databaseURL == "" {
		return config{}, errors.New("DATABASE_URL is required")
	}
	if c.port == "" {
		c.port = "8080"
	}
	return c, nil
}
