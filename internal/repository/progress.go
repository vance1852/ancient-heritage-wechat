package repository

import (
	"context"
	"fmt"

	"manuscript-conservation/internal/domain"
)

func (p *Postgres) ConservationProjectProgress(ctx context.Context, projectID string) (domain.ConservationProjectProgress, error) {
	return projectProgress(ctx, p.pool, projectID)
}

func projectProgress(ctx context.Context, q sqler, projectID string) (domain.ConservationProjectProgress, error) {
	var progress domain.ConservationProjectProgress
	progress.ProjectID = projectID
	err := q.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM manuscripts WHERE project_id=$1),
		COALESCE((SELECT sum(required_tasks) FROM manuscripts WHERE project_id=$1),0),
		count(*) FILTER (WHERE status='completed'),
		count(*) FILTER (WHERE status='accepted'),
		count(*) FILTER (WHERE status='in_progress'),
		count(*) FILTER (WHERE status='verified'),
		count(*) FILTER (WHERE status='rejected'),
		count(*) FILTER (WHERE status='archived')
		FROM treatment_tasks WHERE project_id=$1`, projectID).Scan(&progress.Manuscripts, &progress.Required, &progress.Completed, &progress.Accepted, &progress.InProgress, &progress.Verified, &progress.Rejected, &progress.Archived)
	if err != nil {
		return domain.ConservationProjectProgress{}, fmt.Errorf("project progress: %w", err)
	}
	return progress, nil
}
