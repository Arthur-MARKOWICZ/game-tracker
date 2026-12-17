ALTER TABLE games
    ADD COLUMN achievements_unlocked integer NOT NULL DEFAULT 0,
    ADD COLUMN achievements_total    integer NOT NULL DEFAULT 0,
    ADD COLUMN completion_percent    numeric(5,2);

CREATE TABLE achievements (
    game_id        uuid NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    api_name       text NOT NULL,
    name           text NOT NULL,
    description    text NOT NULL DEFAULT '',
    icon_url       text,
    hidden         boolean NOT NULL,
    rarity_percent real NOT NULL DEFAULT 0,
    unlocked       boolean NOT NULL,
    unlocked_at    timestamptz,
    PRIMARY KEY (game_id, api_name)
);
