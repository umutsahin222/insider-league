package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/umut/insider-league/internal/domain"
)

type LeagueRepo struct {
	pool *pgxpool.Pool
}

func NewLeagueRepo(pool *pgxpool.Pool) *LeagueRepo {
	return &LeagueRepo{pool: pool}
}

func (r *LeagueRepo) Create(ctx context.Context, l *domain.League) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO leagues (name, current_week, total_weeks, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, l.Name, l.CurrentWeek, l.TotalWeeks, string(l.Status)).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert league: %w", err)
	}
	return id, nil
}

func (r *LeagueRepo) Get(ctx context.Context, id int) (*domain.League, error) {
	var l domain.League
	var status string
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, current_week, total_weeks, status
		FROM leagues WHERE id = $1
	`, id).Scan(&l.ID, &l.Name, &l.CurrentWeek, &l.TotalWeeks, &status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	l.Status = domain.LeagueStatus(status)
	return &l, nil
}

func (r *LeagueRepo) UpdateProgress(ctx context.Context, id, currentWeek int, status domain.LeagueStatus) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE leagues SET current_week = $2, status = $3 WHERE id = $1
	`, id, currentWeek, string(status))
	return err
}
