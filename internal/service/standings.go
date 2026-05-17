package service

import (
	"sort"

	"github.com/umut/insider-league/internal/domain"
)

// StandingsCalculator builds a league table from played matches using
// Premier League rules: 3 points for a win, 1 for a draw, sorted by
// points, goal difference, goals for, then name.
type StandingsCalculator struct{}

func NewStandingsCalculator() *StandingsCalculator {
	return &StandingsCalculator{}
}

func (c *StandingsCalculator) Calculate(teams []domain.Team, matches []domain.Match) []domain.Standing {
	idx := make(map[int]*domain.Standing, len(teams))
	out := make([]domain.Standing, len(teams))
	for i, t := range teams {
		out[i] = domain.Standing{TeamID: t.ID, TeamName: t.Name}
		idx[t.ID] = &out[i]
	}

	for _, m := range matches {
		hg, ag, ok := m.Result()
		if !ok {
			continue
		}
		home, hasHome := idx[m.HomeTeamID]
		away, hasAway := idx[m.AwayTeamID]
		if !hasHome || !hasAway {
			continue
		}

		home.Played++
		away.Played++
		home.GoalsFor += hg
		home.GoalsAgainst += ag
		away.GoalsFor += ag
		away.GoalsAgainst += hg

		switch {
		case hg > ag:
			home.Won++
			home.Points += 3
			away.Lost++
		case hg < ag:
			away.Won++
			away.Points += 3
			home.Lost++
		default:
			home.Drawn++
			away.Drawn++
			home.Points++
			away.Points++
		}
	}

	for i := range out {
		out[i].GoalDifference = out[i].GoalsFor - out[i].GoalsAgainst
	}

	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Points != b.Points {
			return a.Points > b.Points
		}
		if a.GoalDifference != b.GoalDifference {
			return a.GoalDifference > b.GoalDifference
		}
		if a.GoalsFor != b.GoalsFor {
			return a.GoalsFor > b.GoalsFor
		}
		return a.TeamName < b.TeamName
	})

	return out
}
