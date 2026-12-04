package main

import (
	"log"
	"os"
	"time"

	"github.com/AlexandruTimplaru/PlayPicks/database"
	"github.com/AlexandruTimplaru/PlayPicks/handlers"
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
	tokens, err := services.NewTokenManager(secret, 24*time.Hour)
	if err != nil {
		log.Fatalf("failed to configure token manager: %v", err)
	}
	cookieSecure := os.Getenv("COOKIE_SECURE") == "true"

	userRepository := repositories.NewUserRepository(database.DB)
	registrationService := services.NewRegistrationService(userRepository, tokens)
	authHandler := handlers.NewAuthHandler(registrationService, cookieSecure)
	api.POST("/register", authHandler.Register)
	api.POST("/login", authHandler.Login)
	api.POST("/logout", authHandler.Logout)

	if err := g.Run(":8080"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
