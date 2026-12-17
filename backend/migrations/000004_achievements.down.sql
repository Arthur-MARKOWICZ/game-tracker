DROP TABLE achievements;
ALTER TABLE games
    DROP COLUMN achievements_unlocked,
    DROP COLUMN achievements_total,
    DROP COLUMN completion_percent;
