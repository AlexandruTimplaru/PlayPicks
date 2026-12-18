CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE INDEX IF NOT EXISTS index_games_name_trgm
    ON games USING gin (name gin_trgm_ops);