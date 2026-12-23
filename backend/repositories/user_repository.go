// repositories/user_repository.go
package repositories

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

type Users struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"size:50;uniqueIndex;not null" json:"username"`
	Email        string    `gorm:"size:100;uniqueIndex;not null" json:"email"`
	PasswordHash string    `gorm:"type:text;not null" json:"-"` // ascuns în JSON
	IsPrivate    bool      `gorm:"not null;default:false" json:"is_private"`
	Role         string    `gorm:"size:20;not null;default:'member'" json:"role"`
	RealName     *string   `gorm:"size:100" json:"real_name"`
	Description  *string   `gorm:"type:text" json:"description"`
	AvatarURL    *string   `gorm:"type:text" json:"avatar_url"`
	CreatedAt    time.Time `gorm:"not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt    time.Time `gorm:"not null;default:CURRENT_TIMESTAMP" json:"updated_at"`

	Links []UserLinks `gorm:"foreignKey:UserID" json:"links,omitempty"`
}

type UserLinks struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	UserID     uint   `gorm:"not null" json:"user_id"`
	Platform   string `gorm:"size:50;not null" json:"platform"`
	LinkURL    string `gorm:"type:text;not null" json:"link_url"`
	Visibility string `gorm:"size:20;not null;default:'public'" json:"visibility"`
}

type Follows struct {
	FollowerID uint      `gorm:"primaryKey;autoIncrement:false" json:"follower_id"`
	FollowedID uint      `gorm:"primaryKey;autoIncrement:false" json:"followed_id"`
	Status     string    `gorm:"size:20;not null;default:'pending'" json:"status"`
	CreatedAt  time.Time `gorm:"not null;default:CURRENT_TIMESTAMP" json:"created_at"`

	Follower Users `gorm:"foreignKey:FollowerID" json:"follower,omitempty"`
	Followed Users `gorm:"foreignKey:FollowedID" json:"followed,omitempty"`
}

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) CreateUser(user *Users) error {
	result := r.db.Create(user)
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (r *UserRepository) GetById(id uint) (*Users, error) {
	var user Users
	err := r.db.Where("id = ?", id).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	return &user, err
}

func (r *UserRepository) GetByEmail(email string) (*Users, error) {
	var user Users
	err := r.db.Where("email = ?", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *UserRepository) GetByUsername(username string) (*Users, error) {
	var user Users
	err := r.db.Where("username = ?", username).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}
