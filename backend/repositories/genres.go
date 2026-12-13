package repositories

import (
	"context"

	"gorm.io/gorm"
)

type Genre struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func (r *GameRepository) ListGenres(c context.Context, ids []int64) ([]Genre, error) {
	var genres []Genre
	var tx *gorm.DB
	if len(ids) > 0 {
		tx = r.db.WithContext(c).Model(&Genre{}).Find(&genres, ids)
	} else {
		tx = r.db.WithContext(c).Model(&Genre{}).Find(&genres)
	}
	if tx.Error != nil {
		return nil, tx.Error
	}
	return genres, nil
}
