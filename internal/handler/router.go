package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func NewRouter(league *LeagueHandler, match *MatchHandler) *gin.Engine {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api")
	{
		api.GET("/teams", league.ListTeams)

		api.POST("/leagues", league.CreateLeague)
		api.GET("/leagues/:id", league.GetLeague)
		api.GET("/leagues/:id/standings", league.GetStandings)
		api.GET("/leagues/:id/matches", league.GetMatches)
		api.POST("/leagues/:id/play-next", league.PlayNext)
		api.POST("/leagues/:id/play-all", league.PlayAll)
		api.GET("/leagues/:id/predictions", league.Predictions)
		api.POST("/leagues/:id/reset", league.Reset)

		api.PUT("/matches/:id", match.EditMatch)
	}

	return r
}

func pathInt(c *gin.Context, key string) (int, error) {
	return strconv.Atoi(c.Param(key))
}

func writeError(c *gin.Context, status int, err error) {
	c.JSON(status, gin.H{"error": err.Error()})
}

func writeMessage(c *gin.Context, status int, msg string) {
	c.JSON(status, gin.H{"error": msg})
}
