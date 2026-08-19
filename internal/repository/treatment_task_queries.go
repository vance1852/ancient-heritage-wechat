package repository

import (
	"context"
	"fmt"
	"time"

	"manuscript-conservation/internal/domain"
)

type TreatmentTaskCounts struct {
	Queued     int
	Completed  int
	Transit    int
	Accepted   int
	InProgress int
	Verified   int
	Rejected   int
	Archived   int
}

func (p *Postgres) TreatmentTaskCounts(ctx context.Context, projectID string) (TreatmentTaskCounts, error) {
	var counts TreatmentTaskCounts
	err := p.pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status='queued'),count(*) FILTER (WHERE status='completed'),count(*) FILTER (WHERE status='custody_transfer_pending'),count(*) FILTER (WHERE status='accepted'),count(*) FILTER (WHERE status='in_progress'),count(*) FILTER (WHERE status='verified'),count(*) FILTER (WHERE status='rejected'),count(*) FILTER (WHERE status='archived') FROM treatment_tasks WHERE project_id=$1`, projectID).Scan(&counts.Queued, &counts.Completed, &counts.Transit, &counts.Accepted, &counts.InProgress, &counts.Verified, &counts.Rejected, &counts.Archived)
	if err != nil {
		return TreatmentTaskCounts{}, fmt.Errorf("task counts: %w", err)
	}
	return counts, nil
}

func (p *Postgres) ExpiringTreatmentTasks(ctx context.Context, before time.Time, limit int) ([]domain.TreatmentTask, error) {
	return p.expiringTreatmentTasks(ctx, "", before, limit)
}

func (p *Postgres) ExpiringTreatmentTasksForConservationProject(ctx context.Context, projectID string, before time.Time, limit int) ([]domain.TreatmentTask, error) {
	return p.expiringTreatmentTasks(ctx, projectID, before, limit)
}

func (p *Postgres) expiringTreatmentTasks(ctx context.Context, projectID string, before time.Time, limit int) ([]domain.TreatmentTask, error) {
	if limit < 1 || limit > 1000 {
		limit = 100
	}
	query := `SELECT id,project_id,manuscript_id,task_code,status,completed_at,accepted_at,expires_at,version FROM treatment_tasks WHERE status NOT IN ('verified','archived') AND expires_at <= $1`
	args := []any{before, limit}
	if projectID != "" {
		query += " AND project_id=$3"
		args = append(args, projectID)
	}
	query += " ORDER BY expires_at LIMIT $2"
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("expiring treatment_tasks: %w", err)
	}
	defer rows.Close()
	items := make([]domain.TreatmentTask, 0)
	for rows.Next() {
		var task domain.TreatmentTask
		if err := rows.Scan(&task.ID, &task.ProjectID, &task.ManuscriptID, &task.TaskCode, &task.Status, &task.CompletedAt, &task.AcceptedAt, &task.ExpiresAt, &task.Version); err != nil {
			return nil, fmt.Errorf("scan expiring task: %w", err)
		}
		items = append(items, task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read expiring treatment_tasks: %w", err)
	}
	return items, nil
}
