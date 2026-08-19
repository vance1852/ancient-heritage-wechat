package service

import (
	"context"
	"fmt"
	"time"

	"manuscript-conservation/internal/domain"
)

func (s *Service) ComplianceReport(ctx context.Context, projectID string) (domain.ComplianceReport, error) {
	if _, err := s.repo.GetConservationProject(ctx, projectID); err != nil {
		return domain.ComplianceReport{}, err
	}
	repo, ok := s.repo.(interface {
		ComplianceReport(context.Context, string, time.Time) (domain.ComplianceReport, error)
	})
	if !ok {
		return domain.ComplianceReport{}, fmt.Errorf("report repository unavailable")
	}
	return repo.ComplianceReport(ctx, projectID, s.now())
}

func (s *Service) PublicTreatmentTask(task domain.TreatmentTask) map[string]any {
	return map[string]any{"id": task.ID, "task_code": domain.RedactTaskCode(task.TaskCode), "status": task.Status, "expires_at": task.ExpiresAt, "version": task.Version}
}
