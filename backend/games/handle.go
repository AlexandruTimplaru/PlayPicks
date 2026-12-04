package games

import (
	"log"
	"net/http"
	"strconv"

	"github.com/AlexandruTimplaru/PlayPicks/repositories"
	"github.com/gin-gonic/gin"
)

var repo *repositories.GameRepository

func query(c *gin.Context) {
	offset, err := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input for offset"})
		return
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input for limit"})
		return
	}

	if offset < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "offset must be >=0"})
		return
	}

	if limit < 0 || limit > 2000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit not in range (0-2000)"})
		return
	}

	games, err := repo.List(c.Request.Context(), repositories.GameQueryParameters{
		Offset: offset,
		Limit:  limit,
		Search: c.Query("search"),
		Sort:   c.Query("sort"),
	})
	if err != nil {
		log.Print(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, games)
}

func get(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input for id"})
		return
	}

	game, err := repo.GetByID(c, id)
	if err == repositories.ErrNotFound {
		c.JSON(http.StatusNotFound, gin.H{"error": "game not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}

	c.JSON(http.StatusOK, game)
}
