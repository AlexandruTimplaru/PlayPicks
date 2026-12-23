package auth

import (
	"errors"
	"log"
	"net/http"

	"github.com/AlexandruTimplaru/PlayPicks/services"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service      *AuthService
	cookieSecure bool
}

func NewAuthHandler(service *AuthService, cookieSecure bool) *AuthHandler {
	return &AuthHandler{
		service:      service,
		cookieSecure: cookieSecure,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var RegisterRequest struct {
		Email     string `json:"email" binding:"required"`
		Username  string `json:"username" binding:"required"`
		Password  string `json:"password" binding:"required"`
		IsPrivate bool   `json:"isprivate"`
	}
	if err := c.ShouldBindJSON(&RegisterRequest); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "request body too large"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "provide email, username, password and isprivate as JSON"})
		return
	}

	user, err := h.service.Register(RegisterRequest.Email, RegisterRequest.Username, RegisterRequest.Password, RegisterRequest.IsPrivate)
	switch {
	case errors.Is(err, ErrInvalidUsername):
		c.JSON(http.StatusBadRequest, gin.H{"error": "username must be 5-50 characters"})
	case errors.Is(err, ErrInvalidEmail):
		c.JSON(http.StatusBadRequest, gin.H{"error": "email must be valid"})
	case errors.Is(err, ErrInvalidPassword):
		c.JSON(http.StatusBadRequest, gin.H{"error": "password must be at least 10 characters"})
	case errors.Is(err, ErrDuplicate):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not register user"})
	default:
		c.JSON(http.StatusCreated, gin.H{"id": user.ID, "email": user.Email, "username": user.Username, "isPrivate": user.IsPrivate})
	}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var LoginRequest struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&LoginRequest); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "request body too large"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "email and password are required"})
		return
	}

	token, refreshToken, err := h.service.Login(LoginRequest.Email, LoginRequest.Password)
	switch {
	case errors.Is(err, ErrInvalidEmail), errors.Is(err, ErrWrongPassword):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
	case err != nil:
		log.Printf("login: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	default:
		h.setAuthCookies(c, token, refreshToken)
		c.JSON(http.StatusOK, gin.H{"message": "logged in"})
	}
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie("RefreshToken")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "refresh token required"})
		return
	}

	token, replacement, err := h.service.Refresh(refreshToken)
	switch {
	case errors.Is(err, ErrUnauthorized):
		h.clearAuthCookies(c)
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired refresh token"})
	case err != nil:
		log.Printf("refresh token: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	default:
		h.setAuthCookies(c, token, replacement)
		c.JSON(http.StatusOK, gin.H{"message": "session refreshed"})
	}
}

func (h *AuthHandler) Logout(c *gin.Context) {
	refreshToken, _ := c.Cookie("RefreshToken")
	if err := h.service.Logout(refreshToken); err != nil {
		log.Printf("logout: %v", err)
		h.clearAuthCookies(c)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to revoke refresh token"})
		return
	}
	h.clearAuthCookies(c)
	c.JSON(http.StatusOK, gin.H{"message": "logged out"})
}

func (h *AuthHandler) setAuthCookies(c *gin.Context, accessToken, refreshToken string) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("AuccessToken", accessToken, int(services.AccessToken.Seconds()), "/", "", h.cookieSecure, true)
	c.SetCookie("RefreshToken", refreshToken, int(services.RefreshToken.Seconds()), "/api", "", h.cookieSecure, true)
}

func (h *AuthHandler) clearAuthCookies(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie("AccessToken", "", -1, "/", "", h.cookieSecure, true)
	c.SetCookie("RefreshToken", "", -1, "/api", "", h.cookieSecure, true)
}
