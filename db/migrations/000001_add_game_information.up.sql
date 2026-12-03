CREATE TABLE artworks (
    id BIGINT PRIMARY KEY,
    height INTEGER,
    width INTEGER,
    igdb_image_id TEXT
);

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

CREATE TABLE involved_companies (
    game_id BIGINT NOT NULL REFERENCES games(id),
    company_id BIGINT NOT NULL REFERENCES companies(id),
    developer BOOLEAN NOT NULL DEFAULT FALSE,
    publisher BOOLEAN NOT NULL DEFAULT FALSE,
    porting BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (game_id, company_id)
);

CREATE TABLE game_artwork (
    game_id BIGINT NOT NULL REFERENCES games(id),
    artwork_id BIGINT NOT NULL REFERENCES artworks(id),
    PRIMARY KEY (game_id, artwork_id)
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

