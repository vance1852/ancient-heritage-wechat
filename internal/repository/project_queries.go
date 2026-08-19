package repository

import (
	"context"
	"fmt"

	"manuscript-conservation/internal/domain"
)

type ConservationProjectFilter struct {
	Status domain.ConservationProjectStatus
	Search string
	Limit  int
	Offset int
}

func (p *Postgres) ListConservationProjects(ctx context.Context, filter ConservationProjectFilter) ([]domain.ConservationProject, int, error) {
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 50
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	where := "WHERE TRUE"
	args := []any{filter.Limit, filter.Offset}
	if filter.Status != "" {
		args = append(args, filter.Status)
		where += fmt.Sprintf(" AND status=$%d", len(args))
	}
	if filter.Search != "" {
		args = append(args, "%"+filter.Search+"%")
		where += fmt.Sprintf(" AND (code ILIKE $%d OR name ILIKE $%d)", len(args), len(args))
	}
	rows, err := p.pool.Query(ctx, fmt.Sprintf(`SELECT id,code,name,status,timezone,starts_at,ends_at,version,created_by FROM conservation_projects %s ORDER BY starts_at DESC LIMIT $1 OFFSET $2`, where), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list projects: %w", err)
	}
	defer rows.Close()
	items := make([]domain.ConservationProject, 0)
	for rows.Next() {
		var item domain.ConservationProject
		if err := rows.Scan(&item.ID, &item.Code, &item.Name, &item.Status, &item.Timezone, &item.StartsAt, &item.EndsAt, &item.Version, &item.CreatedBy); err != nil {
			return nil, 0, fmt.Errorf("scan project: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	countArgs := args[2:]
	countWhere := "WHERE TRUE"
	if filter.Status != "" {
		countWhere += " AND status=$1"
	}
	if filter.Search != "" {
		index := 1
		if filter.Status != "" {
			index = 2
		}
		countWhere += fmt.Sprintf(" AND (code ILIKE $%d OR name ILIKE $%d)", index, index)
	}
	var total int
	if err := p.pool.QueryRow(ctx, "SELECT count(*) FROM conservation_projects "+countWhere, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count projects: %w", err)
	}
	return items, total, nil
}

func (p *Postgres) ListConservationProjectManuscripts(ctx context.Context, projectID string) ([]domain.Manuscript, error) {
	rows, err := p.pool.Query(ctx, `SELECT id,project_id,code,room_label,required_tasks,completed_tasks FROM manuscripts WHERE project_id=$1 ORDER BY code`, projectID)
	if err != nil {
		return nil, fmt.Errorf("list project manuscripts: %w", err)
	}
	defer rows.Close()
	items := make([]domain.Manuscript, 0)
	for rows.Next() {
		var item domain.Manuscript
		if err := rows.Scan(&item.ID, &item.ProjectID, &item.Code, &item.RoomLabel, &item.RequiredTasks, &item.Completed); err != nil {
			return nil, fmt.Errorf("scan manuscript: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
