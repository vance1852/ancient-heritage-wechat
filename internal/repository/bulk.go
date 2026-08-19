package repository

import (
	"context"
	"fmt"

	"manuscript-conservation/internal/domain"
)

func (p *Postgres) CreateTreatmentTasksBulk(ctx context.Context, inputs []TreatmentTaskInput) ([]domain.TreatmentTask, error) {
	var treatment_tasks []domain.TreatmentTask
	err := p.InTx(ctx, func(tx Repository) error {
		for _, input := range inputs {
			task, err := tx.CreateTreatmentTask(ctx, input)
			if err != nil {
				return fmt.Errorf("create task %s: %w", input.TaskCode, err)
			}
			treatment_tasks = append(treatment_tasks, task)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return append([]domain.TreatmentTask(nil), treatment_tasks...), nil
}

func ValidateBulkCapacity(inputs []TreatmentTaskInput, capacity int) error {
	if capacity < 1 || len(inputs) > capacity {
		return domain.ErrCapacityExceeded
	}
	return nil
}
