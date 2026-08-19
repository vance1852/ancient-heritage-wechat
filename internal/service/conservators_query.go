package service

import (
	"context"
	"fmt"

	"manuscript-conservation/internal/domain"
	"manuscript-conservation/internal/repository"
)

func (s *Service) ListConservators(ctx context.Context, role domain.ConservatorRole, limit, offset int) ([]domain.Conservator, int, error) {
	repo, ok := s.repo.(interface {
		ListConservators(context.Context, domain.ConservatorRole, int, int) ([]domain.Conservator, int, error)
	})
	if !ok {
		return nil, 0, fmt.Errorf("conservator query repository unavailable")
	}
	items, total, err := repo.ListConservators(ctx, role, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	return append([]domain.Conservator(nil), items...), total, nil
}

func (s *Service) RenameConservator(ctx context.Context, meta RequestMeta, id, name string) error {
	if err := validateCode(name, "conservator name"); err != nil {
		return err
	}
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			RenameConservator(context.Context, string, string) error
		})
		if !ok {
			return fmt.Errorf("conservator mutation repository unavailable")
		}
		if err := repo.RenameConservator(ctx, id, name); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "conservator", id, "rename", "success", nil))
	})
}
