package games

import (
	"github.com/AlexandruTimplaru/PlayPicks/repositories"
	"github.com/gin-gonic/gin"
)

func Init(api *gin.RouterGroup, repository *repositories.GameRepository) {
	repo = repository

	api.GET("/games", queryGames)
	api.GET("/game/:id", getGame)
	api.GET("/games/platforms", queryPlatforms)
	api.GET("/games/companies", queryCompanies)
	api.GET("/games/genres", queryGenres)
	api.GET("/games/images", queryGameImages)
}
