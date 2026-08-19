package service

import (
	"context"
	"fmt"
	"time"

	"manuscript-conservation/internal/domain"
)

type Summary struct {
	ConservationProject domain.ConservationProject
	Progress            domain.ConservationProjectProgress
	Counts              any
}

func (s *Service) ConservationProjectSummary(ctx context.Context, projectID string) (Summary, error) {
	project, err := s.repo.GetConservationProject(ctx, projectID)
	if err != nil {
		return Summary{}, err
	}
	progress, err := s.ConservationProjectProgress(ctx, projectID)
	if err != nil {
		return Summary{}, fmt.Errorf("summary progress: %w", err)
	}
	return Summary{ConservationProject: project, Progress: progress, Counts: progress}, nil
}

func (s *Service) ExpiringTreatmentTasks(ctx context.Context, beforeUnix int64, limit int) ([]domain.TreatmentTask, error) {
	repo, ok := s.repo.(interface {
		ExpiringTreatmentTasks(context.Context, time.Time, int) ([]domain.TreatmentTask, error)
	})
	if !ok {
		return nil, fmt.Errorf("task query repository unavailable")
	}
	return repo.ExpiringTreatmentTasks(ctx, time.Unix(beforeUnix, 0).UTC(), limit)
}
