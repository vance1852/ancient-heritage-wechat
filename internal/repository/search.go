package repository

import (
	"context"
	"fmt"

	"manuscript-conservation/internal/domain"
)

func (p *Postgres) SearchTreatmentTasks(ctx context.Context, request domain.SearchRequest) (Page, error) {
	request = request.Normalize()
	where := "WHERE TRUE"
	args := []any{request.Limit, request.Offset}
	countArgs := make([]any, 0, 3)
	countWhere := "WHERE TRUE"
	if request.Filter.ProjectID != "" {
		args = append(args, request.Filter.ProjectID)
		where += fmt.Sprintf(" AND project_id=$%d", len(args))
		countArgs = append(countArgs, request.Filter.ProjectID)
		countWhere += fmt.Sprintf(" AND project_id=$%d", len(countArgs))
	}
	if request.Filter.Status != "" {
		args = append(args, request.Filter.Status)
		where += fmt.Sprintf(" AND status=$%d", len(args))
		countArgs = append(countArgs, request.Filter.Status)
		countWhere += fmt.Sprintf(" AND status=$%d", len(countArgs))
	}
	if request.Filter.Search != "" {
		args = append(args, "%"+request.Filter.Search+"%")
		where += fmt.Sprintf(" AND lower(task_code) LIKE lower($%d)", len(args))
		countArgs = append(countArgs, "%"+request.Filter.Search+"%")
		countWhere += fmt.Sprintf(" AND lower(task_code) LIKE lower($%d)", len(countArgs))
	}
	order := "created_at"
	switch request.Sort {
	case domain.SortExpiry:
		order = "expires_at"
	case domain.SortCode:
		order = "task_code"
	}
	direction := "ASC"
	if request.Desc {
		direction = "DESC"
	}
	query := fmt.Sprintf(`SELECT id,project_id,manuscript_id,task_code,status,completed_at,accepted_at,expires_at,version FROM treatment_tasks %s ORDER BY %s %s LIMIT $1 OFFSET $2`, where, order, direction)
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return Page{}, fmt.Errorf("search treatment_tasks: %w", err)
	}
	defer rows.Close()
	page := Page{Items: make([]domain.TreatmentTask, 0), Offset: request.Offset, Limit: request.Limit}
	for rows.Next() {
		var item domain.TreatmentTask
		if err := rows.Scan(&item.ID, &item.ProjectID, &item.ManuscriptID, &item.TaskCode, &item.Status, &item.CompletedAt, &item.AcceptedAt, &item.ExpiresAt, &item.Version); err != nil {
			return Page{}, err
		}
		page.Items = append(page.Items, item)
	}
	if err := rows.Err(); err != nil {
		return Page{}, err
	}
	countQuery := fmt.Sprintf("SELECT count(*) FROM treatment_tasks %s", countWhere)
	if err := p.pool.QueryRow(ctx, countQuery, countArgs...).Scan(&page.Total); err != nil {
		return Page{}, fmt.Errorf("count treatment_tasks: %w", err)
	}
	return page, nil
}
