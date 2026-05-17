package service

import (
	"context"
	"errors"
	"testing"

	"github.com/umut/insider-league/internal/domain"
)

// fakeMatchRepo only needs to satisfy the read methods the predictor calls.
// Write methods panic so misuse is loud during tests.
type fakeMatchRepo struct {
	matches []domain.Match
}

func (f *fakeMatchRepo) ListByLeague(_ context.Context, _ int) ([]domain.Match, error) {
	return f.matches, nil
}
func (f *fakeMatchRepo) BulkInsert(context.Context, []domain.Match) error {
	panic("not implemented")
}
func (f *fakeMatchRepo) UpdateScore(context.Context, int, int, int) error {
	panic("not implemented")
}
func (f *fakeMatchRepo) ResetByLeague(context.Context, int) error { panic("not implemented") }
func (f *fakeMatchRepo) ListByWeek(context.Context, int, int) ([]domain.Match, error) {
	return nil, errors.New("not implemented")
}
func (f *fakeMatchRepo) GetByID(context.Context, int) (*domain.Match, error) {
	return nil, errors.New("not implemented")
}

func g(v int) *int { return &v }

func TestPredictor_AllMatchesPlayed_Deterministic(t *testing.T) {
	// 3 teams, season fully played: Alpha clearly champions.
	teamA := &domain.Team{ID: 1, Name: "Alpha", Strength: 80}
	teamB := &domain.Team{ID: 2, Name: "Bravo", Strength: 70}
	teamC := &domain.Team{ID: 3, Name: "Charlie", Strength: 60}

	matches := []domain.Match{
		{ID: 1, LeagueID: 1, Week: 1, HomeTeamID: 1, AwayTeamID: 2, HomeGoals: g(3), AwayGoals: g(0), Played: true, HomeTeam: teamA, AwayTeam: teamB},
		{ID: 2, LeagueID: 1, Week: 2, HomeTeamID: 1, AwayTeamID: 3, HomeGoals: g(2), AwayGoals: g(1), Played: true, HomeTeam: teamA, AwayTeam: teamC},
		{ID: 3, LeagueID: 1, Week: 3, HomeTeamID: 2, AwayTeamID: 3, HomeGoals: g(1), AwayGoals: g(1), Played: true, HomeTeam: teamB, AwayTeam: teamC},
	}

	predictor := NewMonteCarloPredictor(
		&fakeMatchRepo{matches: matches},
		nil, nil,
		NewStandingsCalculator(),
	)

	odds, err := predictor.Predict(context.Background(), 1)
	if err != nil {
		t.Fatalf("Predict: %v", err)
	}
	if len(odds) != 3 {
		t.Fatalf("want 3 entries, got %d", len(odds))
	}
	if odds[0].TeamName != "Alpha" || odds[0].Percentage != 100 {
		t.Errorf("leader: want Alpha 100%%, got %s %.2f", odds[0].TeamName, odds[0].Percentage)
	}
	for _, o := range odds[1:] {
		if o.Percentage != 0 {
			t.Errorf("non-leader %s should be 0%%, got %.2f", o.TeamName, o.Percentage)
		}
	}
}

func TestPredictor_SumsTo100Percent(t *testing.T) {
	teamA := &domain.Team{ID: 1, Name: "Alpha", Strength: 80}
	teamB := &domain.Team{ID: 2, Name: "Bravo", Strength: 70}
	teamC := &domain.Team{ID: 3, Name: "Charlie", Strength: 60}
	teamD := &domain.Team{ID: 4, Name: "Delta", Strength: 50}

	// Empty fixture (all unplayed) — predictor simulates everything.
	matches := []domain.Match{
		{ID: 1, LeagueID: 1, Week: 1, HomeTeamID: 1, AwayTeamID: 2, Played: false, HomeTeam: teamA, AwayTeam: teamB},
		{ID: 2, LeagueID: 1, Week: 1, HomeTeamID: 3, AwayTeamID: 4, Played: false, HomeTeam: teamC, AwayTeam: teamD},
		{ID: 3, LeagueID: 1, Week: 2, HomeTeamID: 1, AwayTeamID: 3, Played: false, HomeTeam: teamA, AwayTeam: teamC},
		{ID: 4, LeagueID: 1, Week: 2, HomeTeamID: 2, AwayTeamID: 4, Played: false, HomeTeam: teamB, AwayTeam: teamD},
	}

	predictor := NewMonteCarloPredictor(
		&fakeMatchRepo{matches: matches},
		nil, nil,
		NewStandingsCalculator(),
	)
	predictor.Iterations = 500 // keep test fast; correctness, not precision

	odds, err := predictor.Predict(context.Background(), 1)
	if err != nil {
		t.Fatalf("Predict: %v", err)
	}

	var total float64
	for _, o := range odds {
		total += o.Percentage
	}
	// Ties can be split between teams across iterations, so total is exactly 100.
	if total < 99.5 || total > 100.5 {
		t.Errorf("percentages sum = %.2f, want ≈100", total)
	}

	// Strongest team should have the highest probability.
	if odds[0].TeamName != "Alpha" {
		t.Errorf("leader = %s, want Alpha", odds[0].TeamName)
	}
}
