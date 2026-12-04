package games

import (
	"github.com/AlexandruTimplaru/PlayPicks/repositories"
	"github.com/gin-gonic/gin"
)

func Init(api *gin.RouterGroup, repository *repositories.GameRepository) {
	repo = repository

	api.GET("/games", query)
	api.GET("/game/:id", get)
}
