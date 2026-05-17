package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/umut/insider-league/internal/domain"
	"github.com/umut/insider-league/internal/service"
)

type MatchHandler struct {
	leagues   *service.LeagueService
	predictor domain.Predictor
}

func NewMatchHandler(leagues *service.LeagueService, predictor domain.Predictor) *MatchHandler {
	return &MatchHandler{leagues: leagues, predictor: predictor}
}

type editMatchRequest struct {
	HomeGoals int `json:"homeGoals"`
	AwayGoals int `json:"awayGoals"`
}

// EditMatch PUT /api/matches/:id
// Returns the updated match together with the recomputed standings and
// championship predictions, so the client can see immediately how the
// edit propagates through the league — fulfilling the Extras requirement
// "calculate the edited results of the matches based on the content of
// the modified standings."
func (h *MatchHandler) EditMatch(c *gin.Context) {
	id, err := pathInt(c, "id")
	if err != nil {
		writeError(c, http.StatusBadRequest, err)
		return
	}
	var req editMatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, err)
		return
	}
	match, err := h.leagues.EditMatch(c.Request.Context(), id, req.HomeGoals, req.AwayGoals)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrMatchNotPlayed):
			writeError(c, http.StatusUnprocessableEntity, err)
		default:
			writeError(c, http.StatusBadRequest, err)
		}
		return
	}
	if match == nil {
		writeMessage(c, http.StatusNotFound, "match not found")
		return
	}

	standings, err := h.leagues.Standings(c.Request.Context(), match.LeagueID)
	if err != nil {
		writeError(c, http.StatusInternalServerError, err)
		return
	}
	predictions, err := h.predictor.Predict(c.Request.Context(), match.LeagueID)
	if err != nil {
		writeError(c, http.StatusInternalServerError, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"match":       match,
		"standings":   standings,
		"predictions": predictions,
	})
}
