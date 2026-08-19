package service

import (
	"context"
	"fmt"

	"manuscript-conservation/internal/domain"
	"manuscript-conservation/internal/repository"
)

func (s *Service) ListConservationProjects(ctx context.Context, filter repository.ConservationProjectFilter) ([]domain.ConservationProject, int, error) {
	repo, ok := s.repo.(interface {
		ListConservationProjects(context.Context, repository.ConservationProjectFilter) ([]domain.ConservationProject, int, error)
	})
	if !ok {
		return nil, 0, fmt.Errorf("project query repository unavailable")
	}
	items, total, err := repo.ListConservationProjects(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return append([]domain.ConservationProject(nil), items...), total, nil
}

func (s *Service) ListConservationProjectManuscripts(ctx context.Context, projectID string) ([]domain.Manuscript, error) {
	repo, ok := s.repo.(interface {
		ListConservationProjectManuscripts(context.Context, string) ([]domain.Manuscript, error)
	})
	if !ok {
		return nil, fmt.Errorf("manuscript query repository unavailable")
	}
	items, err := repo.ListConservationProjectManuscripts(ctx, projectID)
	if err != nil {
		return nil, err
	}
	return append([]domain.Manuscript(nil), items...), nil
}
