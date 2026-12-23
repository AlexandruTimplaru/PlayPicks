package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/AlexandruTimplaru/PlayPicks/repositories"
	"github.com/AlexandruTimplaru/PlayPicks/services"
	"github.com/alexedwards/argon2id"
	"gorm.io/gorm"
)

var (
	ErrInvalidUsername = errors.New("invalid username")
	ErrInvalidPassword = errors.New("invalid password")
	ErrInvalidEmail    = errors.New("invalid email")
	ErrDuplicate       = errors.New("email or username is already registered")
	ErrHashPassword    = errors.New("Hash doesn't match password")
	ErrWrongPassword   = errors.New("Password doesn't match")
	ErrUnauthorized    = errors.New("unauthorized token")
)

// auth
type AuthService struct {
	users         *repositories.UserRepository
	tokens        *services.TokenManager
	refreshTokens *repositories.RefreshTokenRepository
	refreshTTL    time.Duration
}

func NewRegistrationService(users *repositories.UserRepository, tokens *services.TokenManager) *AuthService {
	return &AuthService{users: users, tokens: tokens}
}

func NewAuthService(users *repositories.UserRepository, tokens *services.TokenManager, refreshTokens *repositories.RefreshTokenRepository, refreshTTL time.Duration) *AuthService {
	return &AuthService{users: users, tokens: tokens, refreshTokens: refreshTokens, refreshTTL: refreshTTL}
}

func (s *AuthService) Register(email, username, password string, isPrivate bool) (*repositories.Users, error) {
	email = strings.TrimSpace(email)
	username = strings.ToLower(strings.TrimSpace(username))
	password = strings.TrimSpace(password)

	//verificari
	for _, r := range username {
		if !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-') {
			return nil, ErrInvalidUsername
		}
	}

	usernameLength := utf8.RuneCountInString(username)
	if usernameLength < 5 || usernameLength > 50 {
		return nil, ErrInvalidUsername
	}
	if utf8.RuneCountInString(password) < 10 || len(password) > 1024 {
		return nil, ErrInvalidPassword
	}
	if len(email) > 100 {
		return nil, ErrInvalidEmail
	}
	_, err := mail.ParseAddress(email)
	if err != nil {
		return nil, ErrInvalidEmail
	}

	//validari
	exists, err := s.users.GetByEmail(email)
	if err != nil {
		return nil, err
	}
	if exists != nil {
		return nil, ErrDuplicate
	}

	exists, err = s.users.GetByUsername(username)
	if err != nil {
		return nil, err
	}
	if exists != nil {
		return nil, ErrDuplicate
	}

	//generare hash parola
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return nil, err
	}

	user := repositories.Users{Username: username, Email: email, PasswordHash: string(hash), Role: "member", IsPrivate: isPrivate}
	if err := s.users.CreateUser(&user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *AuthService) authenticate(email, password string) (*repositories.Users, error) {
	email = strings.TrimSpace(email)
	if len(email) > 100 || len(password) > 1024 {
		return nil, ErrWrongPassword
	}
	u, err := s.users.GetByEmail(email)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrInvalidEmail
	}

	//verificare parola
	match, err := argon2id.ComparePasswordAndHash(password, u.PasswordHash)
	if err != nil {
		return nil, err
	}
	if !match {
		return nil, ErrWrongPassword
	}
	return u, nil
}

func (s *AuthService) Login(email, password string) (string, string, error) {
	if s.refreshTokens == nil {
		return "", "", errors.New("refresh token repository is not configured")
	}

	email = strings.TrimSpace(email)
	password = strings.TrimSpace(password)
	u, err := s.authenticate(email, password)
	if err != nil {
		return "", "", err
	}
	accessToken, err := s.tokens.Generate(u.ID, u.Role)
	if err != nil {
		return "", "", err
	}
	refreshToken, record, err := s.newRefreshToken(u.ID)
	if err != nil {
		return "", "", err
	}
	if err := s.refreshTokens.Create(record); err != nil {
		return "", "", err
	}
	return accessToken, refreshToken, nil
}

func (s *AuthService) Refresh(refreshToken string) (string, string, error) {
	if s.refreshTokens == nil || refreshToken == "" {
		return "", "", ErrUnauthorized
	}
	oldHash := hashRefreshToken(refreshToken)
	old, err := s.refreshTokens.GetByHash(oldHash)
	if err != nil {
		return "", "", err
	}
	if old == nil || old.RevokedAt != nil || !old.ExpiresAt.After(time.Now()) {
		return "", "", ErrUnauthorized
	}
	user, err := s.users.GetById(old.UserID)
	if errors.Is(err, gorm.ErrRecordNotFound) || user == nil {
		return "", "", ErrUnauthorized
	}
	if err != nil {
		return "", "", err
	}
	accessToken, err := s.tokens.Generate(user.ID, user.Role)
	if err != nil {
		return "", "", err
	}
	newToken, replacement, err := s.newRefreshToken(user.ID)
	if err != nil {
		return "", "", err
	}
	if err := s.refreshTokens.Rotate(oldHash, replacement, time.Now()); err != nil {
		if errors.Is(err, repositories.ErrRefreshTokenNotActive) {
			return "", "", ErrUnauthorized
		}
		return "", "", err
	}
	return accessToken, newToken, nil
}

func (s *AuthService) Logout(refreshToken string) error {
	if s.refreshTokens == nil || refreshToken == "" {
		return nil
	}
	return s.refreshTokens.Revoke(hashRefreshToken(refreshToken), time.Now())
}

func (s *AuthService) newRefreshToken(userID uint) (string, repositories.RefreshToken, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", repositories.RefreshToken{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(bytes)
	now := time.Now()
	return token, repositories.RefreshToken{
		TokenHash: hashRefreshToken(token),
		UserID:    userID,
		CreatedAt: now,
		ExpiresAt: now.Add(s.refreshTTL),
	}, nil
}

func hashRefreshToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
