package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"manuscript-conservation/internal/domain"
)

func (p *Postgres) CreateConservator(ctx context.Context, conservator domain.Conservator) error {
	return createConservator(ctx, p.pool, conservator)
}
func (t *transaction) CreateConservator(ctx context.Context, conservator domain.Conservator) error {
	return createConservator(ctx, t.tx, conservator)
}

func (p *Postgres) GetConservator(ctx context.Context, id string) (domain.Conservator, error) {
	return getConservator(ctx, p.pool, id)
}
func (t *transaction) GetConservator(ctx context.Context, id string) (domain.Conservator, error) {
	return getConservator(ctx, t.tx, id)
}

func createConservator(ctx context.Context, q sqler, conservator domain.Conservator) error {
	if err := conservator.Validate(); err != nil {
		return err
	}
	_, err := q.Exec(ctx, `INSERT INTO conservators(id,name,role) VALUES ($1,$2,$3)`, conservator.ID, conservator.Name, conservator.Role)
	return wrapWrite(err)
}

func getConservator(ctx context.Context, q sqler, id string) (domain.Conservator, error) {
	var conservator domain.Conservator
	err := q.QueryRow(ctx, `SELECT id,name,role FROM conservators WHERE id=$1`, id).Scan(&conservator.ID, &conservator.Name, &conservator.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Conservator{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Conservator{}, fmt.Errorf("get conservator: %w", err)
	}
	return conservator, nil
}
