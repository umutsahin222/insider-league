package domain

import "context"

type TeamRepository interface {
	List(ctx context.Context) ([]Team, error)
	GetByIDs(ctx context.Context, ids []int) ([]Team, error)
	GetByID(ctx context.Context, id int) (*Team, error)
}

type MatchRepository interface {
	BulkInsert(ctx context.Context, matches []Match) error
	UpdateScore(ctx context.Context, id int, home, away int) error
	ResetByLeague(ctx context.Context, leagueID int) error
	ListByLeague(ctx context.Context, leagueID int) ([]Match, error)
	ListByWeek(ctx context.Context, leagueID, week int) ([]Match, error)
	GetByID(ctx context.Context, id int) (*Match, error)
}

type LeagueRepository interface {
	Create(ctx context.Context, l *League) (int, error)
	Get(ctx context.Context, id int) (*League, error)
	UpdateProgress(ctx context.Context, id, currentWeek int, status LeagueStatus) error
}

type MatchSimulator interface {
	Simulate(home, away Team) (homeGoals, awayGoals int)
}

type StandingsCalculator interface {
	Calculate(teams []Team, matches []Match) []Standing
}

type Predictor interface {
	Predict(ctx context.Context, leagueID int) ([]ChampionshipOdds, error)
}

type FixtureGenerator interface {
	Generate(leagueID int, teamIDs []int) []Match
}
