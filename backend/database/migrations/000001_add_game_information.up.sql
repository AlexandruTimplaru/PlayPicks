CREATE TABLE genres (
    id BIGINT PRIMARY KEY,
    name TEXT,
    slug TEXT
);

CREATE TABLE platforms (
    id BIGINT PRIMARY KEY,
    name TEXT,
    slug TEXT
);

CREATE TABLE companies (
    id BIGINT PRIMARY KEY,
    name TEXT,
    slug TEXT
);

CREATE TABLE games (
    id BIGINT PRIMARY KEY,
    name TEXT NOT NULL,
    slug TEXT,
    igdb_rating DOUBLE PRECISION,
    release_date BIGINT,
    time_to_beat INTEGER,
    time_to_100 INTEGER
);

CREATE TABLE game_images (
    id BIGSERIAL PRIMARY KEY,
    height INTEGER,
    width INTEGER,
    game_id BIGINT REFERENCES games(id),
    igdb_image_id TEXT,
    type TEXT
);

CREATE UNIQUE INDEX one_cover_per_game ON game_images (game_id) WHERE type = 'cover';

CREATE TABLE involved_companies (
    game_id BIGINT NOT NULL REFERENCES games(id),
    company_id BIGINT NOT NULL REFERENCES companies(id),
    developer BOOLEAN NOT NULL DEFAULT FALSE,
    publisher BOOLEAN NOT NULL DEFAULT FALSE,
    porting BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (game_id, company_id)
);

CREATE TABLE game_genre (
    game_id BIGINT NOT NULL REFERENCES games(id),
    genre_id BIGINT NOT NULL REFERENCES genres(id),
    PRIMARY KEY (game_id, genre_id)
);

CREATE TABLE game_platform (
    game_id BIGINT NOT NULL REFERENCES games(id),
    platform_id BIGINT NOT NULL REFERENCES platforms(id),
    PRIMARY KEY (game_id, platform_id)
);

