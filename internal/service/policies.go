package service

import (
	"context"
	"fmt"

	"manuscript-conservation/internal/domain"
)

func (s *Service) Authorize(ctx context.Context, conservatorID, action string) error {
	conservator, err := s.LoadConservator(ctx, conservatorID)
	if err != nil {
		return err
	}
	if !conservator.Can(action) {
		return fmt.Errorf("conservator cannot %s: %w", action, domain.ErrConflict)
	}
	return nil
}

func RequireSupervisor(ctx context.Context, s *Service, conservatorID string) error {
	return s.Authorize(ctx, conservatorID, "close_project")
}

func RequireReviewer(ctx context.Context, s *Service, conservatorID string) error {
	return s.Authorize(ctx, conservatorID, "review_condition_record")
}
