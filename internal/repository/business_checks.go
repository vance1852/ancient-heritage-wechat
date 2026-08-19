package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"manuscript-conservation/internal/domain"
)

func (p *Postgres) ValidateConservationProjectManuscript(ctx context.Context, projectID, manuscriptID string) error {
	return validateConservationProjectManuscript(ctx, p.pool, projectID, manuscriptID)
}

func (t *transaction) ValidateConservationProjectManuscript(ctx context.Context, projectID, manuscriptID string) error {
	return validateConservationProjectManuscript(ctx, t.tx, projectID, manuscriptID)
}

func validateConservationProjectManuscript(ctx context.Context, q sqler, projectID, manuscriptID string) error {
	var exists bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM manuscripts WHERE id=$1 AND project_id=$2)`, manuscriptID, projectID).Scan(&exists); err != nil {
		return fmt.Errorf("validate project manuscript: %w", err)
	}
	if !exists {
		return fmt.Errorf("manuscript does not belong to project: %w", domain.ErrConflict)
	}
	return nil
}

func (p *Postgres) ValidateConditionObservationTarget(ctx context.Context, taskID, projectBatchID string) error {
	return validateConditionObservationTarget(ctx, p.pool, taskID, projectBatchID)
}

func (t *transaction) ValidateConditionObservationTarget(ctx context.Context, taskID, projectBatchID string) error {
	return validateConditionObservationTarget(ctx, t.tx, taskID, projectBatchID)
}

func validateConditionObservationTarget(ctx context.Context, q sqler, taskID, projectBatchID string) error {
	var taskStatus, projectBatchStatus string
	err := q.QueryRow(ctx, `SELECT s.status,b.status FROM treatment_batch_items bs JOIN treatment_tasks s ON s.id=bs.treatment_task_id JOIN treatment_batches b ON b.id=bs.treatment_batch_id WHERE bs.treatment_task_id=$1 AND bs.treatment_batch_id=$2`, taskID, projectBatchID).Scan(&taskStatus, &projectBatchStatus)
	if err == pgx.ErrNoRows {
		return fmt.Errorf("task is not attached to projectBatch: %w", domain.ErrConflict)
	}
	if err != nil {
		return fmt.Errorf("validate condition_record target: %w", err)
	}
	if taskStatus != string(domain.TreatmentTaskInProgress) || projectBatchStatus != string(domain.TreatmentBatchRunning) {
		return fmt.Errorf("task and manuscript round are not ready for an condition_record: %w", domain.ErrInvalidTransition)
	}
	return nil
}

func (p *Postgres) ConditionObservationTaskID(ctx context.Context, condition_recordID string) (string, error) {
	return condition_recordTreatmentTaskID(ctx, p.pool, condition_recordID)
}

func (t *transaction) ConditionObservationTaskID(ctx context.Context, condition_recordID string) (string, error) {
	return condition_recordTreatmentTaskID(ctx, t.tx, condition_recordID)
}

func condition_recordTreatmentTaskID(ctx context.Context, q sqler, condition_recordID string) (string, error) {
	var taskID string
	if err := q.QueryRow(ctx, `SELECT treatment_task_id FROM condition_observations WHERE id=$1`, condition_recordID).Scan(&taskID); err == pgx.ErrNoRows {
		return "", domain.ErrNotFound
	} else if err != nil {
		return "", fmt.Errorf("get condition_record task: %w", err)
	}
	return taskID, nil
}
