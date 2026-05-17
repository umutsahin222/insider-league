package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/umut/insider-league/internal/domain"
	"github.com/umut/insider-league/internal/service"
)

type LeagueHandler struct {
	teams     domain.TeamRepository
	leagues   *service.LeagueService
	predictor domain.Predictor
}

func NewLeagueHandler(
	teams domain.TeamRepository,
	leagues *service.LeagueService,
	predictor domain.Predictor,
) *LeagueHandler {
	return &LeagueHandler{teams: teams, leagues: leagues, predictor: predictor}
}

// ListTeams GET /api/teams
func (h *LeagueHandler) ListTeams(c *gin.Context) {
	teams, err := h.teams.List(c.Request.Context())
	if err != nil {
		writeError(c, http.StatusInternalServerError, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"teams": teams})
}

type createLeagueRequest struct {
	Name    string `json:"name"`
	TeamIDs []int  `json:"teamIds"`
}

// CreateLeague POST /api/leagues
func (h *LeagueHandler) CreateLeague(c *gin.Context) {
	var req createLeagueRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeError(c, http.StatusBadRequest, err)
		return
	}
	if req.Name == "" {
		req.Name = "Insider Premier League"
	}
	// Default: all teams in the DB.
	if len(req.TeamIDs) == 0 {
		teams, err := h.teams.List(c.Request.Context())
		if err != nil {
			writeError(c, http.StatusInternalServerError, err)
			return
		}
		for _, t := range teams {
			req.TeamIDs = append(req.TeamIDs, t.ID)
		}
	}

	league, err := h.leagues.Create(c.Request.Context(), service.CreateLeagueInput{
		Name:    req.Name,
		TeamIDs: req.TeamIDs,
	})
	if err != nil {
		writeError(c, http.StatusBadRequest, err)
		return
	}
	c.JSON(http.StatusCreated, league)
}

// GetLeague GET /api/leagues/:id
func (h *LeagueHandler) GetLeague(c *gin.Context) {
	id, err := pathInt(c, "id")
	if err != nil {
		writeError(c, http.StatusBadRequest, err)
		return
	}
	league, err := h.leagues.Get(c.Request.Context(), id)
	if err != nil {
		writeError(c, http.StatusInternalServerError, err)
		return
	}
	if league == nil {
		writeMessage(c, http.StatusNotFound, "league not found")
		return
	}
	c.JSON(http.StatusOK, league)
}

// GetStandings GET /api/leagues/:id/standings
func (h *LeagueHandler) GetStandings(c *gin.Context) {
	id, err := pathInt(c, "id")
	if err != nil {
		writeError(c, http.StatusBadRequest, err)
		return
	}
	standings, err := h.leagues.Standings(c.Request.Context(), id)
	if err != nil {
		writeError(c, http.StatusInternalServerError, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"leagueId": id, "standings": standings})
}

// GetMatches GET /api/leagues/:id/matches?week=N
func (h *LeagueHandler) GetMatches(c *gin.Context) {
	id, err := pathInt(c, "id")
	if err != nil {
		writeError(c, http.StatusBadRequest, err)
		return
	}
	var weekPtr *int
	if w := c.Query("week"); w != "" {
		week, err := strconv.Atoi(w)
		if err != nil {
			writeError(c, http.StatusBadRequest, err)
			return
		}
		weekPtr = &week
	}
	matches, err := h.leagues.Matches(c.Request.Context(), id, weekPtr)
	if err != nil {
		writeError(c, http.StatusInternalServerError, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"leagueId": id, "matches": matches})
}

// PlayNext POST /api/leagues/:id/play-next
func (h *LeagueHandler) PlayNext(c *gin.Context) {
	id, err := pathInt(c, "id")
	if err != nil {
		writeError(c, http.StatusBadRequest, err)
		return
	}
	played, err := h.leagues.PlayNext(c.Request.Context(), id)
	if err != nil {
		writeError(c, http.StatusBadRequest, err)
		return
	}
	standings, _ := h.leagues.Standings(c.Request.Context(), id)
	week := 0
	if len(played) > 0 {
		week = played[0].Week
	}
	c.JSON(http.StatusOK, gin.H{
		"leagueId":  id,
		"week":      week,
		"matches":   played,
		"standings": standings,
	})
}

// PlayAll POST /api/leagues/:id/play-all
func (h *LeagueHandler) PlayAll(c *gin.Context) {
	id, err := pathInt(c, "id")
	if err != nil {
		writeError(c, http.StatusBadRequest, err)
		return
	}
	grouped, err := h.leagues.PlayAll(c.Request.Context(), id)
	if err != nil {
		writeError(c, http.StatusBadRequest, err)
		return
	}
	weeks := make([]gin.H, 0, len(grouped))
	for week, matches := range grouped {
		weeks = append(weeks, gin.H{"week": week, "matches": matches})
	}
	// Sort by week ascending for a stable response shape.
	for i := 0; i < len(weeks); i++ {
		for j := i + 1; j < len(weeks); j++ {
			if weeks[i]["week"].(int) > weeks[j]["week"].(int) {
				weeks[i], weeks[j] = weeks[j], weeks[i]
			}
		}
	}
	standings, _ := h.leagues.Standings(c.Request.Context(), id)
	c.JSON(http.StatusOK, gin.H{
		"leagueId":  id,
		"weeks":     weeks,
		"standings": standings,
	})
}

// Predictions GET /api/leagues/:id/predictions
func (h *LeagueHandler) Predictions(c *gin.Context) {
	id, err := pathInt(c, "id")
	if err != nil {
		writeError(c, http.StatusBadRequest, err)
		return
	}
	odds, err := h.predictor.Predict(c.Request.Context(), id)
	if err != nil {
		writeError(c, http.StatusInternalServerError, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"leagueId": id, "predictions": odds})
}

// Reset POST /api/leagues/:id/reset
func (h *LeagueHandler) Reset(c *gin.Context) {
	id, err := pathInt(c, "id")
	if err != nil {
		writeError(c, http.StatusBadRequest, err)
		return
	}
	if err := h.leagues.Reset(c.Request.Context(), id); err != nil {
		writeError(c, http.StatusBadRequest, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"leagueId": id, "status": "reset"})
}
