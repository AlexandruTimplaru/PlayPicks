package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type ImageData struct {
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

type Platform struct {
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
	Platforms         []int64 `json:"platforms"`
	Name              string  `json:"name"`
	Slug              string  `json:"slug"`
	Rating            float64 `json:"rating"`
	ReleaseDate       int64   `json:"first_release_date"`
	TimeToBeat        *int
	TimeTo100Percent  *int
}

type Store struct {
	db *sql.DB
}

func GetDatabaseURL() string {
	user := os.Getenv("POSTGRES_USER")
	password := os.Getenv("POSTGRES_PASSWORD")
	name := os.Getenv("POSTGRES_DB")
	return fmt.Sprintf("postgres://%s:%s@localhost:5432/%s?sslmode=disable", user, password, name)
}

func CreateStore() (*Store, error) {
	db, err := sql.Open("pgx", GetDatabaseURL())
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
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

func (s *Store) insertAll[T any](query string, items []T, args func(T) []any) error {
	return s.usingTransaction(query, func(stmt *sql.Stmt) error {
		for _, it := range items {
			if _, err := stmt.Exec(args(it)...); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) AddGames(gameList []Game) error {
	return s.insertAll(
		"INSERT INTO games (id, name, slug, igdb_rating, release_date, time_to_beat, time_to_100) VALUES ($1, $2, $3, $4, $5, $6, $7)",
		gameList,
		func(g Game) []any {
			return []any{g.ID, g.Name, g.Slug, g.Rating, g.ReleaseDate, g.TimeToBeat, g.TimeTo100Percent}
		})
}

func (s *Store) AddArtworks(artworks []ImageData) error {
	return s.insertAll("INSERT INTO artworks (id, height, width, igdb_image_id) VALUES ($1, $2, $3, $4)",
		artworks,
		func(img ImageData) []any { return []any{img.ID, img.Height, img.Width, img.ImageId} },
	)
}

func (s *Store) AddGenres(genres []Genre) error {
	return s.insertAll("INSERT INTO genres (id, name, slug) VALUES ($1, $2, $3)",
		genres,
		func(g Genre) []any { return []any{g.ID, g.Name, g.Slug} },
	)
}

func (s *Store) AddCompanies(companies []Company) error {
	return s.insertAll("INSERT INTO companies (id, name, slug) VALUES ($1, $2, $3)",
		companies,
		func(c Company) []any { return []any{c.ID, c.Name, c.Slug} },
	)
}

func (s *Store) AddPlatforms(platformList []Platform) error {
	return s.insertAll("INSERT INTO platforms (id, name, slug) VALUES ($1, $2, $3)",
		platformList,
		func(p Platform) []any { return []any{p.ID, p.Name, p.Slug} })
}

func (s *Store) AddInvolvedCompanies(InvolvedCompaniesList []InvolvedCompany) error {
	return s.insertAll("INSERT INTO involved_companies (game_id, company_id, developer, publisher, porting) VALUES ($1, $2, $3, $4, $5)",
		InvolvedCompaniesList,
		func(ic InvolvedCompany) []any {
			return []any{ic.Game, ic.Company, ic.Developer, ic.Publisher, ic.Porting}
		},
	)
}

type GameLink struct{ GameID, OtherID int64 }

func links(games []Game, ids func(Game) []int64) []GameLink {
	var out []GameLink
	for _, g := range games {
		for _, id := range ids(g) {
			out = append(out, GameLink{g.ID, id})
		}
	}
	return out
}

func (s *Store) addLinks(query string, games []Game, ids func(Game) []int64) error {
	return s.insertAll(query, links(games, ids),
		func(l GameLink) []any { return []any{l.GameID, l.OtherID} })
}

func (s *Store) AddGameGenre(games []Game) error {
	return s.addLinks(
		"INSERT INTO game_genre (game_id, genre_id) VALUES ($1, $2)",
		games, func(g Game) []int64 { return g.Genres })
}

func (s *Store) AddGameArtwork(games []Game) error {
	return s.addLinks(
		"INSERT INTO game_artwork (game_id, artwork_id) VALUES ($1, $2)",
		games, func(g Game) []int64 { return g.Artworks })
}

func (s *Store) AddGamePlatform(games []Game) error {
	return s.addLinks(
		"INSERT INTO game_platform (game_id, platform_id) VALUES ($1, $2)",
		games, func(g Game) []int64 { return g.Platforms })
}
