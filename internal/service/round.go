package service

import (
	"context"
	"fmt"

	"manuscript-conservation/internal/domain"
	"manuscript-conservation/internal/repository"
)

func (s *Service) StartTreatmentBatch(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeTreatmentBatch(ctx, meta, id, version, domain.TreatmentBatchRunning, "start")
}

func (s *Service) CompleteTreatmentBatch(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeTreatmentBatch(ctx, meta, id, version, domain.TreatmentBatchCompleted, "complete")
}

func (s *Service) CancelTreatmentBatch(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeTreatmentBatch(ctx, meta, id, version, domain.TreatmentBatchCancelled, "cancel")
}

func (s *Service) changeTreatmentBatch(ctx context.Context, meta RequestMeta, id string, version int64, next domain.TreatmentBatchStatus, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			StartTreatmentBatch(context.Context, string, int64) error
			CompleteTreatmentBatch(context.Context, string, int64) error
			CancelTreatmentBatch(context.Context, string, int64) error
		})
		if !ok {
			return fmt.Errorf("projectBatch repository unavailable")
		}
		var err error
		switch next {
		case domain.TreatmentBatchRunning:
			err = repo.StartTreatmentBatch(ctx, id, version)
		case domain.TreatmentBatchCompleted:
			err = repo.CompleteTreatmentBatch(ctx, id, version)
		case domain.TreatmentBatchCancelled:
			err = repo.CancelTreatmentBatch(ctx, id, version)
		}
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "project_batch", id, action, "success", nil))
	})
}
