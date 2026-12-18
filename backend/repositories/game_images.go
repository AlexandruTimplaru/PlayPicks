package repositories

import (
	"context"

	"gorm.io/gorm"
)

type GameImage struct {
	ID          int64  `gorm:"primaryKey" json:"id"`
	Height      *int   `json:"height"`
	Width       *int   `json:"width"`
	GameID      int64  `json:"game_id"`
	IGDBImageID string `gorm:"column:igdb_image_id" json:"igdb_image_id"`
	Type        string `json:"type"`
}

func (r *GameRepository) ListGameImages(c context.Context, ids []int64) ([]GameImage, error) {
	var gameImages []GameImage
	var tx *gorm.DB
	if len(ids) > 0 {
		tx = r.db.WithContext(c).Model(&GameImage{}).Find(&gameImages, ids)
	} else {
		tx = r.db.WithContext(c).Model(&GameImage{}).Find(&gameImages)
	}
	if tx.Error != nil {
		return nil, tx.Error
	}
	return gameImages, nil
}
