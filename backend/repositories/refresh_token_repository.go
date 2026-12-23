package repositories

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

type RefreshToken struct {
	TokenHash string     `gorm:"primaryKey;size:64"`
	UserID    uint       `gorm:"not null;index"`
	ExpiresAt time.Time  `gorm:"not null;index"`
	RevokedAt *time.Time `gorm:"index"`
	CreatedAt time.Time  `gorm:"not null;default:CURRENT_TIMESTAMP"`
}

var ErrRefreshTokenNotActive = errors.New("refresh token is invalid or expired")

type RefreshTokenRepository struct {
	db *gorm.DB
}

func NewRefreshTokenRepository(db *gorm.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) Create(token RefreshToken) error {
	return r.db.Create(&token).Error
}

func (r *RefreshTokenRepository) GetByHash(tokenHash string) (*RefreshToken, error) {
	var token RefreshToken
	err := r.db.Where("token_hash = ?", tokenHash).First(&token).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &token, err
}

// inlocuim refresh token
func (r *RefreshTokenRepository) Rotate(oldHash string, replacement RefreshToken, now time.Time) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&RefreshToken{}).
			Where("token_hash = ? AND revoked_at IS NULL AND expires_at > ?", oldHash, now).
			Update("revoked_at", now)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrRefreshTokenNotActive
		}
		return tx.Create(&replacement).Error
	})
}

func (r *RefreshTokenRepository) Revoke(tokenHash string, now time.Time) error {
	return r.db.Model(&RefreshToken{}).
		Where("token_hash = ? AND revoked_at IS NULL", tokenHash).
		Update("revoked_at", now).Error
}

// stergem periodic tokeni invalizi
func (r *RefreshTokenRepository) DeleteInactive(now time.Time) (int64, error) {
	result := r.db.Where("revoked_at IS NOT NULL OR expires_at <= ?", now).
		Delete(&RefreshToken{})
	return result.RowsAffected, result.Error
}
