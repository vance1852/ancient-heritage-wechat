package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"manuscript-conservation/internal/domain"
	"manuscript-conservation/internal/repository"
)

func (s *Service) RegisterConservator(ctx context.Context, meta RequestMeta, name string, role domain.ConservatorRole) (domain.Conservator, error) {
	conservator := domain.Conservator{ID: uuid.NewString(), Name: name, Role: role}
	if err := conservator.Validate(); err != nil {
		return domain.Conservator{}, err
	}
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			CreateConservator(context.Context, domain.Conservator) error
		})
		if !ok {
			return fmt.Errorf("conservator repository unavailable")
		}
		if err := repo.CreateConservator(ctx, conservator); err != nil {
			return fmt.Errorf("register conservator: %w", err)
		}
		return tx.WriteAudit(ctx, audit(meta, "conservator", conservator.ID, "create", "success", nil))
	})
	if err != nil {
		return domain.Conservator{}, err
	}
	return conservator, nil
}

func (s *Service) LoadConservator(ctx context.Context, id string) (domain.Conservator, error) {
	if repo, ok := s.repo.(interface {
		GetConservator(context.Context, string) (domain.Conservator, error)
	}); ok {
		return repo.GetConservator(ctx, id)
	}
	return domain.Conservator{}, fmt.Errorf("conservator repository unavailable")
}

var _ repository.Repository = (*repository.Postgres)(nil)
