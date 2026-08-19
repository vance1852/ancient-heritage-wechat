package repository

import (
	"context"
	"fmt"

	"manuscript-conservation/internal/domain"
)

func (p *Postgres) ListConservators(ctx context.Context, role domain.ConservatorRole, limit, offset int) ([]domain.Conservator, int, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	args := []any{limit, offset}
	where := "WHERE TRUE"
	if role != "" {
		args = append(args, role)
		where += fmt.Sprintf(" AND role=$%d", len(args))
	}
	rows, err := p.pool.Query(ctx, fmt.Sprintf(`SELECT id,name,role FROM conservators %s ORDER BY name LIMIT $1 OFFSET $2`, where), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list conservators: %w", err)
	}
	defer rows.Close()
	items := make([]domain.Conservator, 0)
	for rows.Next() {
		var item domain.Conservator
		if err := rows.Scan(&item.ID, &item.Name, &item.Role); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	var total int
	countArgs := args[2:]
	countWhere := "WHERE TRUE"
	if role != "" {
		countWhere += " AND role=$1"
	}
	if err := p.pool.QueryRow(ctx, "SELECT count(*) FROM conservators "+countWhere, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count conservators: %w", err)
	}
	return items, total, nil
}

func (p *Postgres) RenameConservator(ctx context.Context, id, name string) error {
	return renameConservator(ctx, p.pool, id, name)
}

func (t *transaction) RenameConservator(ctx context.Context, id, name string) error {
	return renameConservator(ctx, t.tx, id, name)
}

func renameConservator(ctx context.Context, q sqler, id, name string) error {
	result, err := q.Exec(ctx, `UPDATE conservators SET name=$1 WHERE id=$2`, name, id)
	if err != nil {
		return fmt.Errorf("rename conservator: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrNotFound
	}
	return nil
}
