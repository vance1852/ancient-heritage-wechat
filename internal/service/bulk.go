package service

import (
	"context"
	"fmt"

	"manuscript-conservation/internal/domain"
	"manuscript-conservation/internal/repository"
)

func (s *Service) CreateTreatmentTasksBulk(ctx context.Context, meta RequestMeta, requests []domain.TreatmentTaskRequest) ([]domain.BulkItemResult, error) {
	now := s.now()
	if len(requests) == 0 {
		return nil, fmt.Errorf("at least one task is required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateBulkRequests(requests, now); err != nil {
		return nil, err
	}
	inputs := make([]repository.TreatmentTaskInput, len(requests))
	for i, request := range requests {
		inputs[i] = repository.TreatmentTaskInput{ProjectID: request.ProjectID, ManuscriptID: request.ManuscriptID, TaskCode: request.TaskCode, ExpiresAt: request.ExpiresAt}
	}
	var treatment_tasks []domain.TreatmentTask
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		for _, input := range inputs {
			placement, ok := tx.(interface {
				ValidateConservationProjectManuscript(context.Context, string, string) error
			})
			if !ok {
				return fmt.Errorf("task placement repository unavailable")
			}
			if err := placement.ValidateConservationProjectManuscript(ctx, input.ProjectID, input.ManuscriptID); err != nil {
				return err
			}
			task, err := tx.CreateTreatmentTask(ctx, input)
			if err != nil {
				return err
			}
			treatment_tasks = append(treatment_tasks, task)
		}
		return tx.WriteAudit(ctx, audit(meta, "task_projectBatch", requests[0].ProjectID, "create_bulk", "success", nil))
	})
	if err != nil {
		return nil, err
	}
	result := make([]domain.BulkItemResult, len(treatment_tasks))
	for i, task := range treatment_tasks {
		result[i] = domain.BulkItemResult{Index: i, TaskCode: task.TaskCode, TreatmentTaskID: task.ID}
	}
	return result, nil
}

func (s *Service) ValidateBulkForManuscript(requests []domain.TreatmentTaskRequest, manuscriptID string) error {
	if err := domain.ValidateBulkRequests(requests, s.now()); err != nil {
		return err
	}
	for _, request := range requests {
		if request.ManuscriptID != manuscriptID {
			return fmt.Errorf("task manuscript differs from projectBatch manuscript: %w", domain.ErrConflict)
		}
	}
	return nil
}
