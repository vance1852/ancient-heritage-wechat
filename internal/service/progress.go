package service

import (
	"context"
	"fmt"

	"manuscript-conservation/internal/domain"
)

func (s *Service) ConservationProjectProgress(ctx context.Context, projectID string) (domain.ConservationProjectProgress, error) {
	if _, err := s.repo.GetConservationProject(ctx, projectID); err != nil {
		return domain.ConservationProjectProgress{}, err
	}
	repo, ok := s.repo.(interface {
		ConservationProjectProgress(context.Context, string) (domain.ConservationProjectProgress, error)
	})
	if !ok {
		return domain.ConservationProjectProgress{}, fmt.Errorf("progress repository unavailable")
	}
	return repo.ConservationProjectProgress(ctx, projectID)
}

func (s *Service) AuditHistory(ctx context.Context, objectType, objectID string, limit int) ([]domain.AuditSummary, error) {
	repo, ok := s.repo.(interface {
		AuditHistory(context.Context, string, string, int) ([]domain.AuditSummary, error)
	})
	if !ok {
		return nil, fmt.Errorf("audit repository unavailable")
	}
	return repo.AuditHistory(ctx, objectType, objectID, limit)
}
