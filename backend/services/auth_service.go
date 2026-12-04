package services

import (
	"errors"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"github.com/AlexandruTimplaru/PlayPicks/models"
	"github.com/AlexandruTimplaru/PlayPicks/repositories"
	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidUsername = errors.New("invalid username")
	ErrInvalidPassword = errors.New("invalid password")
	ErrInvalidEmail    = errors.New("invalid email")
	ErrDuplicate       = errors.New("email or username is already registered")
	ErrHashPassword    = errors.New("Hash doesn't match password")
	ErrWrongPassword   = errors.New("Password doesn't match")
)

type TokenManager struct {
	secret []byte
	ttl    time.Duration
}

func NewTokenManager(secret string, ttl time.Duration) (*TokenManager, error) {
	if len(secret) < 32 {
		return nil, errors.New("JWT secret must be at least 32 characters")
	}
	return &TokenManager{secret: []byte(secret), ttl: ttl}, nil
}

type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func (t *TokenManager) Generate(userID uint, role string) (string, error) {
	now := time.Now()
	claims := Claims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(uint64(userID), 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(t.ttl)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.secret)
}

type AuthService struct {
	users  *repositories.UserRepository
	tokens *TokenManager
}

func NewRegistrationService(users *repositories.UserRepository, tokens *TokenManager) *AuthService {
	return &AuthService{users: users, tokens: tokens}
}

func (s *AuthService) Register(email, username, password string, isPrivate bool) (*models.Users, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	password = strings.TrimSpace(password)

	//verificari
	if len(username) < 5 || len(username) > 30 {
		return nil, ErrInvalidUsername
	}
	if len(password) < 10 {
		return nil, ErrInvalidPassword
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

	user := models.Users{Username: username, Email: email, PasswordHash: string(hash), Role: "member", IsPrivate: isPrivate}
	if err := s.users.CreateUser(user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *AuthService) Login(email, password string) (string, error) {
	u, err := s.users.GetByEmail(email)
	if err != nil {
		return "", err
	}
	if u == nil {
		return "", ErrInvalidEmail
	}

	//verificare parola
	if err != nil {
		return "", err
	}
	match, err := argon2id.ComparePasswordAndHash(password, *&u.PasswordHash)
	if err != nil {
		return "", err
	}
	if !match {
		return "", ErrWrongPassword
	}

	return s.tokens.Generate(u.ID, u.Role)
}
