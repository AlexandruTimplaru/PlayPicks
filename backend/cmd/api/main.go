package main

import (
	"log"
	"os"
	"time"

	"github.com/AlexandruTimplaru/PlayPicks/auth"
	"github.com/AlexandruTimplaru/PlayPicks/database"
	"github.com/AlexandruTimplaru/PlayPicks/health"
	"github.com/AlexandruTimplaru/PlayPicks/repositories"
	"github.com/AlexandruTimplaru/PlayPicks/services"
	"github.com/gin-gonic/gin"
)

func main() {
	err := database.Connect()
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	g := gin.Default()
	api := g.Group("/api")

	health.Init(api)

	secret := os.Getenv("JWT_SECRET")
	tokens, err := services.NewTokenManager(secret, services.AccessToken)
	if err != nil {
		log.Fatalf("failed to configure token manager: %v", err)
	}

	//doar pt testari
	cookieSecure := true
	//pt codul final:
	//cookieSecure := os.Getenv("COOKIE_SECURE") == "true"
	if value, ok := os.LookupEnv("COOKIE_SECURE"); ok {
		if value == "false" {
			cookieSecure = false
		} else if value != "true" {
			log.Fatal("COOKIE_SECURE must be either true or false")
		}
	}

	userRepository := repositories.NewUserRepository(database.DB)
	refreshTokenRepository := repositories.NewRefreshTokenRepository(database.DB)
	authService := auth.NewAuthService(userRepository, tokens, refreshTokenRepository, services.RefreshToken)
	auth.Init(api, authService, cookieSecure)
	go cleanupRefreshTokens(refreshTokenRepository)

	if err := g.Run(":8080"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}

func cleanupRefreshTokens(repository *repositories.RefreshTokenRepository) {
	cleanup := func() {
		deleted, err := repository.DeleteInactive(time.Now())
		if err != nil {
			log.Printf("refresh token cleanup failed: %v", err)
			return
		}
		if deleted > 0 {
			log.Printf("deleted %d inactive refresh tokens", deleted)
		}
	}

	cleanup()
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		cleanup()
	}
}
