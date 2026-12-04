package repositories

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

type GameRepository struct {
	db *gorm.DB
}

func MakeGameRepository(db *gorm.DB) *GameRepository {
	return &GameRepository{db: db}
}

var ErrNotFound = errors.New("record not found")

type GameQueryParameters struct {
	Offset int
	Limit  int
	Search string
	Sort   string
}

type Game struct {
	ID          int64    `gorm:"primaryKey" json:"id"`
	Name        string   `json:"name"`
	Slug        *string  `json:"slug"`
	IGDBRating  *float64 `gorm:"column:igdb_rating" json:"igdb_rating"`
	ReleaseDate *int64   `gorm:"column:release_date" json:"release_date"`
	TimeToBeat  *int     `gorm:"column:time_to_beat" json:"time_to_beat"`
	TimeTo100   *int     `gorm:"column:time_to_100" json:"time_to_100"`
}

func (r *GameRepository) List(c context.Context, params GameQueryParameters) ([]Game, error) {
	query := r.db.WithContext(c).Model(&Game{})

	if params.Search != "" {
		query = query.Where("name ILIKE ?", "%"+params.Search+"%")
	}

	switch params.Sort {
	case "name-asc":
		query = query.Order("name ASC")
	case "name-desc":
		query = query.Order("name DESC")
	case "rating-asc":
		query = query.Order("igdb_rating ASC NULLS LAST")
	case "rating-desc":
		query = query.Order("igdb_rating DESC NULLS LAST")
	case "release_date-asc":
		query = query.Order("release_date ASC NULLS LAST")
	case "release_date-desc":
		query = query.Order("release_date DESC NULLS LAST")
	case "time_to_beat-asc":
		query = query.Order("time_to_beat ASC NULLS LAST")
	case "time_to_beat-desc":
		query = query.Order("time_to_beat DESC NULLS LAST")
	case "time_to_100-asc":
		query = query.Order("time_to_100 ASC NULLS LAST")
	case "time_to_100-desc":
		query = query.Order("time_to_100 DESC NULLS LAST")
	}
	query.Order("id ASC")

	var games []Game
	tx := query.Limit(params.Limit).Offset(params.Offset).Find(&games)
	if tx.Error != nil {
		return nil, tx.Error
	}

	return games, nil
}

func (r *GameRepository) GetByID(c context.Context, id int64) (Game, error) {
	var game Game
	tx := r.db.WithContext(c).First(&game, id)
	if tx.Error == gorm.ErrRecordNotFound {
		return Game{}, ErrNotFound
	} else if tx.Error != nil {
		return Game{}, tx.Error
	}

	return game, nil
}
