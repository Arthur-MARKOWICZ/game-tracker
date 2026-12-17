CREATE TABLE playtime_snapshots (
    id               bigserial PRIMARY KEY,
    game_id          uuid NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    captured_at      timestamptz NOT NULL DEFAULT now(),
    playtime_minutes integer NOT NULL
);
CREATE INDEX playtime_snapshots_game_captured ON playtime_snapshots (game_id, captured_at);
