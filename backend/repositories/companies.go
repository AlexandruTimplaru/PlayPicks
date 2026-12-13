package repositories

import (
	"context"

	"gorm.io/gorm"
)

type Company struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

func (r *GameRepository) ListCompanies(c context.Context, ids []int64) ([]Company, error) {
	var companies []Company
	var tx *gorm.DB
	if len(ids) > 0 {
		tx = r.db.WithContext(c).Model(&Company{}).Find(&companies, ids)
	} else {
		tx = r.db.WithContext(c).Model(&Company{}).Find(&companies)
	}
	if tx.Error != nil {
		return nil, tx.Error
	}
	return companies, nil
}
