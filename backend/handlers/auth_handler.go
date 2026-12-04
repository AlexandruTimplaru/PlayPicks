package handlers

import (
	"errors"
	"log"
	"net/http"

	"github.com/AlexandruTimplaru/PlayPicks/services"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service      *services.AuthService
	cookieSecure bool
}

func NewAuthHandler(service *services.AuthService, cookieSecure bool) *AuthHandler {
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
		c.JSON(http.StatusBadRequest, gin.H{"error": "provide email, username, password and isprivate as JSON"})
		return
	}

	user, err := h.service.Register(RegisterRequest.Email, RegisterRequest.Username, RegisterRequest.Password, RegisterRequest.IsPrivate)
	switch {
	case errors.Is(err, services.ErrInvalidUsername):
		c.JSON(http.StatusBadRequest, gin.H{"error": "username must be 5-50 characters"})
	case errors.Is(err, services.ErrInvalidEmail):
		c.JSON(http.StatusBadRequest, gin.H{"error": "email must be valid"})
	case errors.Is(err, services.ErrInvalidPassword):
		c.JSON(http.StatusBadRequest, gin.H{"error": "password must be at least 10 characters"})
	case errors.Is(err, services.ErrDuplicate):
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
		c.JSON(http.StatusBadRequest, gin.H{"error": "email and password are required"})
		return
	}

	token, err := h.service.Login(LoginRequest.Email, LoginRequest.Password)
	switch {
	case errors.Is(err, services.ErrInvalidEmail), errors.Is(err, services.ErrWrongPassword):
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
	case err != nil:
		log.Printf("login: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	default:
		c.SetSameSite(http.SameSiteLaxMode)
		c.SetCookie(
			"Authorization",
			token,
			24*60*60,
			"/",
			"",
			h.cookieSecure,
			true,
		)
		c.JSON(http.StatusOK, gin.H{"message": "logged in"})
	}
}

func (h *AuthHandler) Logout(c *gin.Context) {
	c.SetCookie("Authorization", "", -1, "/", "", h.cookieSecure, true)
	c.Status(http.StatusNoContent)
	c.JSON(http.StatusOK, gin.H{"message": "logged out"})
}
