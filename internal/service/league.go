package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/umut/insider-league/internal/domain"
)

// LeagueService orchestrates the simulation lifecycle: creating a league
// from a set of teams, advancing weeks, replaying the entire season,
// editing match results, and resetting state. It depends on repositories
// and the simulator strictly through their interface contracts, so the
// concrete implementations can be swapped (e.g. for tests or a different DB).
type LeagueService struct {
	leagueRepo domain.LeagueRepository
	matchRepo  domain.MatchRepository
	teamRepo   domain.TeamRepository
	fixtures   *FixtureGenerator
	simulator  domain.MatchSimulator
	standings  *StandingsCalculator
}

func NewLeagueService(
	leagueRepo domain.LeagueRepository,
	matchRepo domain.MatchRepository,
	teamRepo domain.TeamRepository,
	fixtures *FixtureGenerator,
	simulator domain.MatchSimulator,
	standings *StandingsCalculator,
) *LeagueService {
	return &LeagueService{
		leagueRepo: leagueRepo,
		matchRepo:  matchRepo,
		teamRepo:   teamRepo,
		fixtures:   fixtures,
		simulator:  simulator,
		standings:  standings,
	}
}

type CreateLeagueInput struct {
	Name    string
	TeamIDs []int
}

func (s *LeagueService) Create(ctx context.Context, in CreateLeagueInput) (*domain.League, error) {
	if len(in.TeamIDs) < 2 || len(in.TeamIDs)%2 != 0 {
		return nil, errors.New("team count must be an even number ≥ 2")
	}
	teams, err := s.teamRepo.GetByIDs(ctx, in.TeamIDs)
	if err != nil {
		return nil, err
	}
	if len(teams) != len(in.TeamIDs) {
		return nil, errors.New("one or more team IDs not found")
	}

	weeks := TotalWeeks(len(in.TeamIDs))
	league := &domain.League{
		Name:        in.Name,
		CurrentWeek: 0,
		TotalWeeks:  weeks,
		Status:      domain.LeaguePending,
	}
	id, err := s.leagueRepo.Create(ctx, league)
	if err != nil {
		return nil, err
	}
	league.ID = id

	matches := s.fixtures.Generate(id, in.TeamIDs)
	if err := s.matchRepo.BulkInsert(ctx, matches); err != nil {
		return nil, err
	}
	return league, nil
}

func (s *LeagueService) Get(ctx context.Context, leagueID int) (*domain.League, error) {
	return s.leagueRepo.Get(ctx, leagueID)
}

func (s *LeagueService) Standings(ctx context.Context, leagueID int) ([]domain.Standing, error) {
	teams, matches, err := s.teamsAndMatches(ctx, leagueID)
	if err != nil {
		return nil, err
	}
	return s.standings.Calculate(teams, matches), nil
}

func (s *LeagueService) Matches(ctx context.Context, leagueID int, week *int) ([]domain.Match, error) {
	if week != nil {
		return s.matchRepo.ListByWeek(ctx, leagueID, *week)
	}
	return s.matchRepo.ListByLeague(ctx, leagueID)
}

// PlayNext simulates every match in the upcoming week and returns those
// results. Returns an error if the league has already finished.
func (s *LeagueService) PlayNext(ctx context.Context, leagueID int) ([]domain.Match, error) {
	league, err := s.leagueRepo.Get(ctx, leagueID)
	if err != nil {
		return nil, err
	}
	if league == nil {
		return nil, errors.New("league not found")
	}
	if league.CurrentWeek >= league.TotalWeeks {
		return nil, errors.New("league already completed")
	}

	nextWeek := league.CurrentWeek + 1
	week, err := s.matchRepo.ListByWeek(ctx, leagueID, nextWeek)
	if err != nil {
		return nil, err
	}

	played := make([]domain.Match, 0, len(week))
	for i := range week {
		m := &week[i]
		if m.HomeTeam == nil || m.AwayTeam == nil {
			return nil, fmt.Errorf("match %d missing team data", m.ID)
		}
		hg, ag := s.simulator.Simulate(*m.HomeTeam, *m.AwayTeam)
		if err := s.matchRepo.UpdateScore(ctx, m.ID, hg, ag); err != nil {
			return nil, err
		}
		m.HomeGoals = &hg
		m.AwayGoals = &ag
		m.Played = true
		played = append(played, *m)
	}

	status := domain.LeagueInProgress
	if nextWeek == league.TotalWeeks {
		status = domain.LeagueCompleted
	}
	if err := s.leagueRepo.UpdateProgress(ctx, leagueID, nextWeek, status); err != nil {
		return nil, err
	}

	return played, nil
}

// PlayAll simulates every remaining week and returns the results grouped
// by week, fulfilling the "play the matches automatically until the end
// of the league" requirement from the case study.
func (s *LeagueService) PlayAll(ctx context.Context, leagueID int) (map[int][]domain.Match, error) {
	league, err := s.leagueRepo.Get(ctx, leagueID)
	if err != nil {
		return nil, err
	}
	if league == nil {
		return nil, errors.New("league not found")
	}

	results := map[int][]domain.Match{}
	for league.CurrentWeek < league.TotalWeeks {
		week, err := s.PlayNext(ctx, leagueID)
		if err != nil {
			return nil, err
		}
		if len(week) > 0 {
			results[week[0].Week] = week
		}
		league.CurrentWeek++
	}
	return results, nil
}

// Reset clears every result and sets the league back to week 0.
func (s *LeagueService) Reset(ctx context.Context, leagueID int) error {
	league, err := s.leagueRepo.Get(ctx, leagueID)
	if err != nil {
		return err
	}
	if league == nil {
		return errors.New("league not found")
	}
	if err := s.matchRepo.ResetByLeague(ctx, leagueID); err != nil {
		return err
	}
	return s.leagueRepo.UpdateProgress(ctx, leagueID, 0, domain.LeaguePending)
}

// ErrMatchNotPlayed is returned by EditMatch when a caller attempts to
// modify the result of a fixture that has not been played yet. The PDF's
// Extras section talks about editing "the results of the matches" — there
// is no result to edit until the match has been simulated. Handlers map
// this to HTTP 422 Unprocessable Entity.
var ErrMatchNotPlayed = errors.New("match has not been played yet; play the week first")

// EditMatch updates an already-played match score. Standings and
// predictions read from these rows, so they reflect the edit immediately.
func (s *LeagueService) EditMatch(ctx context.Context, matchID, home, away int) (*domain.Match, error) {
	if home < 0 || away < 0 {
		return nil, errors.New("goals must be non-negative")
	}
	existing, err := s.matchRepo.GetByID(ctx, matchID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, errors.New("match not found")
	}
	if !existing.Played {
		return nil, ErrMatchNotPlayed
	}
	if err := s.matchRepo.UpdateScore(ctx, matchID, home, away); err != nil {
		return nil, err
	}
	return s.matchRepo.GetByID(ctx, matchID)
}

func (s *LeagueService) teamsAndMatches(ctx context.Context, leagueID int) ([]domain.Team, []domain.Match, error) {
	matches, err := s.matchRepo.ListByLeague(ctx, leagueID)
	if err != nil {
		return nil, nil, err
	}
	teamSet := make(map[int]domain.Team)
	for _, m := range matches {
		if m.HomeTeam != nil {
			teamSet[m.HomeTeamID] = *m.HomeTeam
		}
		if m.AwayTeam != nil {
			teamSet[m.AwayTeamID] = *m.AwayTeam
		}
	}
	teams := make([]domain.Team, 0, len(teamSet))
	for _, t := range teamSet {
		teams = append(teams, t)
	}
	return teams, matches, nil
}
