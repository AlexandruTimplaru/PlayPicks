package games

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/AlexandruTimplaru/PlayPicks/repositories"
	"github.com/gin-gonic/gin"
)

var repo *repositories.GameRepository

var internalError = gin.H{"error": "internal server error"}

func queryGames(c *gin.Context) {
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
		c.JSON(http.StatusInternalServerError, internalError)
		return
	}
	c.JSON(http.StatusOK, games)
}

func getGame(c *gin.Context) {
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
		c.JSON(http.StatusInternalServerError, internalError)
		return
	}

	c.JSON(http.StatusOK, game)
}

type IDsQuery struct {
	IDs []int64 `form:"id" binding:"required,min=1,max=100"`
}

func simpleIDQuery[T any](c *gin.Context, listFn func(c context.Context, ids []int64) ([]T, error)) {
	var q IDsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid query format"})
		return
	}

	items, err := listFn(c.Request.Context(), q.IDs)
	if err != nil {
		fmt.Println(err)
		c.JSON(http.StatusInternalServerError, internalError)
		return
	}

	c.JSON(http.StatusOK, items)
}
func queryGenres(c *gin.Context) {
	simpleIDQuery(c, repo.ListGenres)
}

func queryCompanies(c *gin.Context) {
	simpleIDQuery(c, repo.ListCompanies)
}

func queryPlatforms(c *gin.Context) {
	simpleIDQuery(c, repo.ListPlatforms)
}

func queryGameImages(c *gin.Context) {
	simpleIDQuery(c, repo.ListGameImages)
}
