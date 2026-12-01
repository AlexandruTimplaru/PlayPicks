package main

import (
	"database/sql"

	_ "github.com/glebarez/go-sqlite"
)

type GameArt struct {
	ID      int64  `json:"id"`
	Height  int    `json:"height"`
	Width   int    `json:"width"`
	ImageId string `json:"image_id"`
}

type Genre struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type Company struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type InvolvedCompany struct {
	ID         int64 `json:"id"`
	Company    int64 `json:"company"`
	Game       int64 `json:"game"`
	Developer  bool  `json:"developer"`
	Porting    bool  `json:"porting"`
	Publisher  bool  `json:"publisher"`
	Supporting bool  `json:"supporting"`
}

type Game struct {
	ID                int64   `json:"id"`
	Artworks          []int64 `json:"artworks"`
	Cover             int64   `json:"cover"`
	Screenshots       []int64 `json:"screenshots"`
	Genres            []int64 `json:"genres"`
	InvolvedCompanies []int64 `json:"involved_companies"`
	Name              string  `json:"name"`
	Slug              string  `json:"slug"`
	Rating            float64 `json:"rating"`
	ReleaseDate       int64   `json:"first_release_date"`
}

type Store struct {
	db *sql.DB
}

const schema = `
CREATE TABLE artworks (
	id INTEGER PRIMARY KEY,
	height INTEGER,
	width INTEGER,
	igdb_image_id TEXT
);

CREATE TABLE genres (
	id INTEGER PRIMARY KEY,
	name TEXT,
	slug TEXT
);

CREATE TABLE companies (
	id INTEGER PRIMARY KEY,
	name TEXT,
	slug TEXT
);

CREATE TABLE games (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    slug TEXT,
    igdb_rating REAL,
    release_date INTEGER
);

CREATE TABLE involved_companies (
	game_id INTEGER REFERENCES games(id),
	company_id INTEGER REFERENCES companies(id),
	developer BOOLEAN,
	publisher BOOLEAN,
	porting BOOLEAN,
	PRIMARY KEY (game_id, company_id)
);

CREATE TABLE game_artwork (
	game_id INTEGER REFERENCES games(id),
	artwork_id INTEGER REFERENCES artworks(id),
	PRIMARY KEY (game_id, artwork_id)
);

CREATE TABLE game_genre (
	game_id INTEGER REFERENCES games(id),
	genre_id INTEGER REFERENCES genres(id),
	PRIMARY KEY (game_id, genre_id)
);
`

func CreateStore(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}

	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) usingTransaction(query string, callback func(statement *sql.Stmt) error) error {
	transaction, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer transaction.Rollback()
	statement, err := transaction.Prepare(query)
	if err != nil {
		return err
	}
	defer statement.Close()

	if err := callback(statement); err != nil {
		return err
	}

	return transaction.Commit()
}

func (s *Store) AddGames(gameList []Game) error {
	return s.usingTransaction(
		"INSERT INTO games (id, name, slug, igdb_rating, release_date) VALUES (?, ?, ?, ?, ?)",
		func(statement *sql.Stmt) error {
			for _, e := range gameList {
				if _, err := statement.Exec(e.ID, e.Name, e.Slug, e.Rating, e.ReleaseDate); err != nil {
					return err
				}
			}
			return nil
		},
	)
}

func (s *Store) AddArtworks(artworks []GameArt) error {
	return s.usingTransaction("INSERT INTO artworks (id, height, width, igdb_image_id) VALUES (?, ?, ?, ?)",
		func(statement *sql.Stmt) error {
			for _, e := range artworks {
				if _, err := statement.Exec(e.ID, e.Height, e.Width, e.ImageId); err != nil {
					return err
				}
			}
			return nil
		},
	)
}

func (s *Store) AddGenres(genres []Genre) error {
	return s.usingTransaction("INSERT INTO genres (id, name, slug) VALUES (?, ?, ?)",
		func(statement *sql.Stmt) error {
			for _, e := range genres {
				if _, err := statement.Exec(e.ID, e.Name, e.Slug); err != nil {
					return err
				}
			}
			return nil
		},
	)
}

func (s *Store) AddCompanies(companies []Company) error {
	return s.usingTransaction("INSERT INTO companies (id, name, slug) VALUES (?, ?, ?)",
		func(statement *sql.Stmt) error {
			for _, e := range companies {
				if _, err := statement.Exec(e.ID, e.Name, e.Slug); err != nil {
					return err
				}
			}
			return nil
		},
	)
}

func (s *Store) AddGameGenre(gameList []Game) error {
	return s.usingTransaction("INSERT INTO game_genre (game_id, genre_id) VALUES (?, ?)",
		func(statement *sql.Stmt) error {
			for _, game := range gameList {
				for _, genreID := range game.Genres {
					if _, err := statement.Exec(game.ID, genreID); err != nil {
						return err
					}
				}
			}
			return nil
		},
	)

}

func (s *Store) AddGameArtwork(gameList []Game) error {
	return s.usingTransaction("INSERT INTO game_artwork (game_id, artwork_id) VALUES (?, ?)",
		func(statement *sql.Stmt) error {
			for _, game := range gameList {
				for _, genreID := range game.Artworks {
					if _, err := statement.Exec(game.ID, genreID); err != nil {
						return err
					}
				}
			}
			return nil
		},
	)
}

func (s *Store) AddInvolvedCompanies(InvolvedCompaniesList []InvolvedCompany) error {
	return s.usingTransaction("INSERT INTO involved_companies (game_id, company_id, developer, publisher, porting) VALUES (?, ?, ?, ?, ?)",
		func(statement *sql.Stmt) error {
			for _, e := range InvolvedCompaniesList {
				if _, err := statement.Exec(e.Game, e.Company, e.Developer, e.Publisher, e.Porting); err != nil {
					return err
				}
			}
			return nil
		},
	)

}
