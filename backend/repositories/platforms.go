package repositories

import (
	"context"

	"gorm.io/gorm"
)

type Platform struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func (r *GameRepository) ListPlatforms(c context.Context, ids []int64) ([]Platform, error) {
	var platforms []Platform
	var tx *gorm.DB
	if len(ids) > 0 {
		tx = r.db.WithContext(c).Model(&Platform{}).Find(&platforms, ids)
	} else {
		tx = r.db.WithContext(c).Model(&Platform{}).Find(&platforms)
	}
	if tx.Error != nil {
		return nil, tx.Error
	}
	return platforms, nil
}
