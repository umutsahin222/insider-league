package service

import (
	"sort"

	"github.com/umut/insider-league/internal/domain"
)

// StandingsCalculator builds a league table from played matches using
// Premier League rules. Sort order matches premierleague.com/tables:
// points → goal difference → goals scored → head-to-head record between
// the tied clubs → team name (deterministic final tiebreaker).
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
		// Head-to-head between the two tied clubs across all their meetings.
		hA, hB := headToHead(a.TeamID, b.TeamID, matches)
		if hA != hB {
			return hA > hB
		}
		return a.TeamName < b.TeamName
	})

	return out
}

// headToHead returns the points each side has earned in matches played
// directly against the other. Drawn matches still count (1-1 each).
func headToHead(teamA, teamB int, matches []domain.Match) (a, b int) {
	for _, m := range matches {
		hg, ag, ok := m.Result()
		if !ok {
			continue
		}
		switch {
		case m.HomeTeamID == teamA && m.AwayTeamID == teamB:
			a, b = addH2H(a, b, hg, ag)
		case m.HomeTeamID == teamB && m.AwayTeamID == teamA:
			b, a = addH2H(b, a, hg, ag)
		}
	}
	return a, b
}

func addH2H(home, away, hg, ag int) (int, int) {
	switch {
	case hg > ag:
		return home + 3, away
	case hg < ag:
		return home, away + 3
	default:
		return home + 1, away + 1
	}
}
