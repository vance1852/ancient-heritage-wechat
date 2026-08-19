package repository

import (
	"context"
	"fmt"

	"manuscript-conservation/internal/domain"
)

func (p *Postgres) ChangeConservatorRole(ctx context.Context, id string, role domain.ConservatorRole) error {
	if err := (domain.Conservator{ID: id, Name: "valid", Role: role}).Validate(); err != nil {
		return err
	}
	result, err := p.pool.Exec(ctx, `UPDATE conservators SET role=$1 WHERE id=$2`, role, id)
	if err != nil {
		return fmt.Errorf("change conservator role: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrNotFound
	}
	return nil
}

func (p *Postgres) ConservatorsForRole(ctx context.Context, role domain.ConservatorRole) ([]domain.Conservator, error) {
	rows, err := p.pool.Query(ctx, `SELECT id,name,role FROM conservators WHERE role=$1 ORDER BY name`, role)
	if err != nil {
		return nil, fmt.Errorf("conservators for role: %w", err)
	}
	defer rows.Close()
	items := make([]domain.Conservator, 0)
	for rows.Next() {
		var item domain.Conservator
		if err := rows.Scan(&item.ID, &item.Name, &item.Role); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
