package service

import (
	"context"
	"math/rand"
	"sort"

	"github.com/umut/insider-league/internal/domain"
)

// MonteCarloPredictor estimates each team's championship probability by
// replaying the remainder of the league N times. Already-played matches
// are kept as-is; unplayed matches are simulated with a fresh PoissonSimulator
// using an independent random source so the prediction does not perturb the
// real simulator's state.
type MonteCarloPredictor struct {
	matchRepo   domain.MatchRepository
	leagueRepo  domain.LeagueRepository
	teamRepo    domain.TeamRepository
	standings   *StandingsCalculator
	Iterations  int
}

func NewMonteCarloPredictor(
	matchRepo domain.MatchRepository,
	leagueRepo domain.LeagueRepository,
	teamRepo domain.TeamRepository,
	standings *StandingsCalculator,
) *MonteCarloPredictor {
	return &MonteCarloPredictor{
		matchRepo:  matchRepo,
		leagueRepo: leagueRepo,
		teamRepo:   teamRepo,
		standings:  standings,
		Iterations: 10000,
	}
}

func (p *MonteCarloPredictor) Predict(ctx context.Context, leagueID int) ([]domain.ChampionshipOdds, error) {
	matches, err := p.matchRepo.ListByLeague(ctx, leagueID)
	if err != nil {
		return nil, err
	}
	if len(matches) == 0 {
		return nil, nil
	}

	teamMap := map[int]domain.Team{}
	for _, m := range matches {
		if m.HomeTeam != nil {
			teamMap[m.HomeTeamID] = *m.HomeTeam
		}
		if m.AwayTeam != nil {
			teamMap[m.AwayTeamID] = *m.AwayTeam
		}
	}
	teams := make([]domain.Team, 0, len(teamMap))
	for _, t := range teamMap {
		teams = append(teams, t)
	}
	sort.Slice(teams, func(i, j int) bool { return teams[i].ID < teams[j].ID })

	// If everything is already decided, return a deterministic result.
	allPlayed := true
	for _, m := range matches {
		if !m.Played {
			allPlayed = false
			break
		}
	}
	if allPlayed {
		final := p.standings.Calculate(teams, matches)
		odds := make([]domain.ChampionshipOdds, 0, len(final))
		for i, s := range final {
			pct := 0.0
			if i == 0 {
				pct = 100
			}
			odds = append(odds, domain.ChampionshipOdds{
				TeamID:     s.TeamID,
				TeamName:   s.TeamName,
				Percentage: pct,
			})
		}
		return odds, nil
	}

	wins := map[int]int{}
	rng := rand.New(rand.NewSource(rand.Int63()))
	sim := NewPoissonSimulator(rng)

	// Working copy of matches; we'll overwrite scores of unplayed games per iteration.
	working := make([]domain.Match, len(matches))
	copy(working, matches)

	for iter := 0; iter < p.Iterations; iter++ {
		for i := range working {
			m := &working[i]
			if matches[i].Played {
				continue
			}
			hg, ag := sim.Simulate(*m.HomeTeam, *m.AwayTeam)
			hgCopy, agCopy := hg, ag
			m.HomeGoals = &hgCopy
			m.AwayGoals = &agCopy
			m.Played = true
		}
		final := p.standings.Calculate(teams, working)
		if len(final) > 0 {
			wins[final[0].TeamID]++
		}
	}

	odds := make([]domain.ChampionshipOdds, 0, len(teams))
	for _, t := range teams {
		odds = append(odds, domain.ChampionshipOdds{
			TeamID:     t.ID,
			TeamName:   t.Name,
			Percentage: float64(wins[t.ID]) / float64(p.Iterations) * 100,
		})
	}
	sort.Slice(odds, func(i, j int) bool { return odds[i].Percentage > odds[j].Percentage })
	return odds, nil
}
