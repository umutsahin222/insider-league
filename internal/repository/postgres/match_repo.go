package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/umut/insider-league/internal/domain"
)

type MatchRepo struct {
	pool *pgxpool.Pool
}

func NewMatchRepo(pool *pgxpool.Pool) *MatchRepo {
	return &MatchRepo{pool: pool}
}

func (r *MatchRepo) BulkInsert(ctx context.Context, matches []domain.Match) error {
	if len(matches) == 0 {
		return nil
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	batch := &pgx.Batch{}
	for _, m := range matches {
		batch.Queue(`
			INSERT INTO matches (league_id, week, home_team_id, away_team_id, played)
			VALUES ($1, $2, $3, $4, FALSE)
		`, m.LeagueID, m.Week, m.HomeTeamID, m.AwayTeamID)
	}
	br := tx.SendBatch(ctx, batch)
	for range matches {
		if _, err := br.Exec(); err != nil {
			br.Close()
			return fmt.Errorf("bulk insert match: %w", err)
		}
	}
	if err := br.Close(); err != nil {
		return fmt.Errorf("close batch: %w", err)
	}
	return tx.Commit(ctx)
}

func (r *MatchRepo) UpdateScore(ctx context.Context, id int, home, away int) error {
	ct, err := r.pool.Exec(ctx, `
		UPDATE matches
		SET home_goals = $2, away_goals = $3, played = TRUE
		WHERE id = $1
	`, id, home, away)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errors.New("match not found")
	}
	return nil
}

func (r *MatchRepo) ResetByLeague(ctx context.Context, leagueID int) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE matches
		SET home_goals = NULL, away_goals = NULL, played = FALSE
		WHERE league_id = $1
	`, leagueID)
	return err
}

func (r *MatchRepo) ListByLeague(ctx context.Context, leagueID int) ([]domain.Match, error) {
	return r.queryMatches(ctx, `
		SELECT m.id, m.league_id, m.week, m.home_team_id, m.away_team_id,
		       m.home_goals, m.away_goals, m.played,
		       ht.id, ht.name, ht.strength,
		       at.id, at.name, at.strength
		FROM matches m
		JOIN teams ht ON ht.id = m.home_team_id
		JOIN teams at ON at.id = m.away_team_id
		WHERE m.league_id = $1
		ORDER BY m.week ASC, m.id ASC
	`, leagueID)
}

func (r *MatchRepo) ListByWeek(ctx context.Context, leagueID, week int) ([]domain.Match, error) {
	return r.queryMatches(ctx, `
		SELECT m.id, m.league_id, m.week, m.home_team_id, m.away_team_id,
		       m.home_goals, m.away_goals, m.played,
		       ht.id, ht.name, ht.strength,
		       at.id, at.name, at.strength
		FROM matches m
		JOIN teams ht ON ht.id = m.home_team_id
		JOIN teams at ON at.id = m.away_team_id
		WHERE m.league_id = $1 AND m.week = $2
		ORDER BY m.id ASC
	`, leagueID, week)
}

func (r *MatchRepo) GetByID(ctx context.Context, id int) (*domain.Match, error) {
	matches, err := r.queryMatches(ctx, `
		SELECT m.id, m.league_id, m.week, m.home_team_id, m.away_team_id,
		       m.home_goals, m.away_goals, m.played,
		       ht.id, ht.name, ht.strength,
		       at.id, at.name, at.strength
		FROM matches m
		JOIN teams ht ON ht.id = m.home_team_id
		JOIN teams at ON at.id = m.away_team_id
		WHERE m.id = $1
	`, id)
	if err != nil {
		return nil, err
	}
	if len(matches) == 0 {
		return nil, nil
	}
	return &matches[0], nil
}

func (r *MatchRepo) queryMatches(ctx context.Context, sql string, args ...any) ([]domain.Match, error) {
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var matches []domain.Match
	for rows.Next() {
		var (
			m  domain.Match
			ht domain.Team
			at domain.Team
		)
		if err := rows.Scan(
			&m.ID, &m.LeagueID, &m.Week, &m.HomeTeamID, &m.AwayTeamID,
			&m.HomeGoals, &m.AwayGoals, &m.Played,
			&ht.ID, &ht.Name, &ht.Strength,
			&at.ID, &at.Name, &at.Strength,
		); err != nil {
			return nil, err
		}
		m.HomeTeam = &ht
		m.AwayTeam = &at
		matches = append(matches, m)
	}
	return matches, rows.Err()
}
