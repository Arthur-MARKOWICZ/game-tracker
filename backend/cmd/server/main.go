package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Arthur-MARKOWICZ/game-tracker/backend/migrations"
)

func main() {
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		log.Fatal(err)
	}
	if err := runMigrations(cfg.databaseURL); err != nil {
		log.Fatalf("migrations: %v", err)
	}
	pool, err := pgxpool.New(context.Background(), cfg.databaseURL)
	if err != nil {
		log.Fatal(err)
	}

	tokens = tokenCipher{key: cfg.tokenKey}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler(pool))
	st := newHTTPSteam(cfg.steamAPIKey, cfg.appURL)
	a := &auth{appURL: cfg.appURL, origins: cfg.corsOrigins, steam: st, store: pgStore{pool}, now: time.Now}
	syncGames := func(ctx context.Context, u user) ([]game, error) {
		gs, err := st.games(ctx, u.SteamID)
		if err != nil {
			return nil, err
		}
		if err := (pgStore{pool}).upsertGames(ctx, u.ID, "steam", gs); err != nil {
			return nil, err
		}
		return gs, nil
	}
	a.sync = func(ctx context.Context, u user) error {
		if _, err := syncGames(ctx, u); err != nil {
			return err
		}
		// Segundo plano: centenas de jogos estourariam o timeout do login.
		go func() {
			bg, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer cancel()
			syncAchievements(bg, st, pgStore{pool}, u, "steam", u.SteamID)
		}()
		return nil
	}
	// RA: a chave é de cada usuário (cifrada no banco); sem username não há o que sincronizar.
	syncRA := func(ctx context.Context, u user) error {
		if u.RAUsername == "" {
			return nil
		}
		key, err := (pgStore{pool}).token(ctx, u.ID, raProvider)
		if err != nil {
			return err
		}
		c := newHTTPRA(u.RAUsername, key)
		if err := syncRAGames(ctx, c, pgStore{pool}, u.ID, u.RAUsername); err != nil {
			return err
		}
		syncAchievements(ctx, c, pgStore{pool}, u, raProvider, u.RAUsername)
		return nil
	}
	syncXbox := func(ctx context.Context, u user) error {
		if u.XboxXUID == "" {
			return nil
		}
		key, err := (pgStore{pool}).token(ctx, u.ID, xboxProvider)
		if err != nil {
			return err
		}
		c := newHTTPXbox(key)
		if err := syncXboxGames(ctx, c, pgStore{pool}, u.ID, u.XboxXUID); err != nil {
			return err
		}
		syncAchievements(ctx, c, pgStore{pool}, u, xboxProvider, u.XboxXUID)
		return nil
	}
	syncSteam := func(ctx context.Context, u user) error {
		gs, err := syncGames(ctx, u)
		if err != nil || len(gs) == 0 { // perfil privado: sem conquistas a buscar
			return err
		}
		syncAchievements(ctx, st, pgStore{pool}, u, "steam", u.SteamID)
		return nil
	}
	if cfg.steamAPIKey != "" && cfg.syncInterval > 0 {
		go runSyncLoop(context.Background(), cfg.syncInterval, (pgStore{pool}).allUsers, func(ctx context.Context, u user) error {
			return syncEach(ctx, u, syncSteam, syncRA, syncXbox)
		})
	}
	ra := raHandlers{
		store:  pgStore{pool},
		client: func(username, key string) raClient { return newHTTPRA(username, key) },
		sync: func(ctx context.Context, u user, username string, c raClient) error {
			if err := syncRAGames(ctx, c, pgStore{pool}, u.ID, username); err != nil {
				return err
			}
			go func() {
				bg, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
				defer cancel()
				syncAchievements(bg, c, pgStore{pool}, u, raProvider, username)
			}()
			return nil
		},
	}
	xbox := xboxHandlers{
		store:  pgStore{pool},
		client: func(key string) xboxClient { return newHTTPXbox(key) },
		sync: func(ctx context.Context, u user, xuid string, c xboxClient) error {
			if err := syncXboxGames(ctx, c, pgStore{pool}, u.ID, xuid); err != nil {
				return err
			}
			go func() {
				bg, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
				defer cancel()
				syncAchievements(bg, c, pgStore{pool}, u, xboxProvider, xuid)
			}()
			return nil
		},
	}
	if cfg.steamAPIKey != "" {
		a.loginURL = st.loginURL()
	}
	a.routes(mux)
	mux.HandleFunc("PUT /integrations/retroachievements", a.require(ra.connect))
	mux.HandleFunc("DELETE /integrations/retroachievements", a.require(ra.disconnect))
	mux.HandleFunc("PUT /integrations/xbox", a.require(xbox.connect))
	mux.HandleFunc("DELETE /integrations/xbox", a.require(xbox.disconnect))
	mux.HandleFunc("GET /games", a.require(gamesHandler(pgStore{pool})))
	mux.HandleFunc("GET /games/{gameId}/achievements", a.require(gameDetail(pgStore{pool}, (pgStore{pool}).listAchievements)))
	mux.HandleFunc("GET /games/{gameId}/playtime", a.require(gameDetail(pgStore{pool}, (pgStore{pool}).listPlaytime)))
	mux.HandleFunc("GET /stats/playtime", a.require(statsHandler(pgStore{pool}, time.Now)))
	friendHandlers{store: pgStore{pool}, games: pgStore{pool}}.register(mux, a.require)
	log.Printf("listening on :%s", cfg.port)
	// shortcut: sem graceful shutdown, adicionar quando houver requisições longas
	srv := &http.Server{Addr: ":" + cfg.port, Handler: withCORS(cfg.corsOrigins, mux), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(srv.ListenAndServe())
}

func runMigrations(databaseURL string) error {
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return err
	}
	// o driver pgx/v5 do golang-migrate registra o esquema "pgx5"
	url := "pgx5://" + strings.TrimPrefix(strings.TrimPrefix(databaseURL, "postgresql://"), "postgres://")
	m, err := migrate.NewWithSourceInstance("iofs", src, url)
	if err != nil {
		return err
	}
	defer m.Close()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}
