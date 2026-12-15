CREATE TABLE users (
    id                  uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    steam_id            text NOT NULL UNIQUE,
    display_name        text NOT NULL,
    avatar_url          text,
    game_details_public boolean NOT NULL,
    created_at          timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
    token_hash bytea PRIMARY KEY,
    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL
);
