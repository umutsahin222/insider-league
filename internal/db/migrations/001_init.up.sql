-- Insider Case — Premier League Simülasyonu — Initial Schema
-- Teams: 6 büyük Premier League takımı (Big Six).
-- Leagues: bir simülasyon turnuvası (çift devreli round-robin).
-- Matches: fixture + sonuçlar.

CREATE TABLE IF NOT EXISTS teams (
    id       SERIAL PRIMARY KEY,
    name     TEXT NOT NULL UNIQUE,
    strength INT  NOT NULL CHECK (strength BETWEEN 1 AND 100)
);

CREATE TABLE IF NOT EXISTS leagues (
    id           SERIAL PRIMARY KEY,
    name         TEXT NOT NULL,
    current_week INT  NOT NULL DEFAULT 0,
    total_weeks  INT  NOT NULL,
    status       TEXT NOT NULL DEFAULT 'pending'
                 CHECK (status IN ('pending','in_progress','completed'))
);

CREATE TABLE IF NOT EXISTS matches (
    id           SERIAL PRIMARY KEY,
    league_id    INT NOT NULL REFERENCES leagues(id) ON DELETE CASCADE,
    week         INT NOT NULL,
    home_team_id INT NOT NULL REFERENCES teams(id),
    away_team_id INT NOT NULL REFERENCES teams(id),
    home_goals   INT,
    away_goals   INT,
    played       BOOLEAN NOT NULL DEFAULT FALSE,
    CHECK (home_team_id <> away_team_id),
    UNIQUE (league_id, week, home_team_id, away_team_id)
);

CREATE INDEX IF NOT EXISTS idx_matches_league_week ON matches(league_id, week);

-- Seed: Premier League "Big Six"
INSERT INTO teams (name, strength) VALUES
    ('Manchester City',   90),
    ('Arsenal',           85),
    ('Liverpool',         83),
    ('Chelsea',           78),
    ('Tottenham Hotspur', 75),
    ('Manchester United', 72)
ON CONFLICT (name) DO NOTHING;
