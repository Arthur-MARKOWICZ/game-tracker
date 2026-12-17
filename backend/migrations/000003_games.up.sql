CREATE TABLE games (
    id                     uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id                uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    provider               text NOT NULL,
    external_id            text NOT NULL,
    name                   text NOT NULL,
    image_url              text,
    playtime_minutes       integer NOT NULL,
    playtime_2weeks_minutes integer NOT NULL DEFAULT 0,
    updated_at             timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, provider, external_id)
);
