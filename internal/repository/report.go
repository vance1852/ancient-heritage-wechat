package repository

import (
	"context"
	"fmt"
	"time"

	"manuscript-conservation/internal/domain"
)

func (p *Postgres) OpenPreservationAlertCount(ctx context.Context, projectID string) (int, error) {
	var count int
	if err := p.pool.QueryRow(ctx, `SELECT count(*) FROM preservation_alerts d JOIN treatment_tasks s ON s.id=d.treatment_task_id WHERE s.project_id=$1 AND d.status IN ('open','in_progress')`, projectID).Scan(&count); err != nil {
		return 0, fmt.Errorf("open safety_alert count: %w", err)
	}
	return count, nil
}

func (p *Postgres) ComplianceReport(ctx context.Context, projectID string, now time.Time) (domain.ComplianceReport, error) {
	progress, err := p.ConservationProjectProgress(ctx, projectID)
	if err != nil {
		return domain.ComplianceReport{}, err
	}
	expiring, err := p.ExpiringTreatmentTasksForConservationProject(ctx, projectID, now.Add(48*time.Hour), 100)
	if err != nil {
		return domain.ComplianceReport{}, err
	}
	count, err := p.OpenPreservationAlertCount(ctx, projectID)
	if err != nil {
		return domain.ComplianceReport{}, err
	}
	return domain.ComplianceReport{ProjectID: projectID, GeneratedAt: now.UTC(), Progress: progress, Expiring: expiring, OpenPreservationAlerts: count}, nil
}
