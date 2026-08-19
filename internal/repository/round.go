package repository

import (
	"context"
	"fmt"

	"manuscript-conservation/internal/domain"
)

func (p *Postgres) StartTreatmentBatch(ctx context.Context, id string, version int64) error {
	return changeTreatmentBatch(ctx, p.pool, id, domain.TreatmentBatchRunning, version)
}
func (p *Postgres) CompleteTreatmentBatch(ctx context.Context, id string, version int64) error {
	return changeTreatmentBatch(ctx, p.pool, id, domain.TreatmentBatchCompleted, version)
}
func (p *Postgres) CancelTreatmentBatch(ctx context.Context, id string, version int64) error {
	return changeTreatmentBatch(ctx, p.pool, id, domain.TreatmentBatchCancelled, version)
}
func (t *transaction) StartTreatmentBatch(ctx context.Context, id string, version int64) error {
	return changeTreatmentBatch(ctx, t.tx, id, domain.TreatmentBatchRunning, version)
}
func (t *transaction) CompleteTreatmentBatch(ctx context.Context, id string, version int64) error {
	return changeTreatmentBatch(ctx, t.tx, id, domain.TreatmentBatchCompleted, version)
}
func (t *transaction) CancelTreatmentBatch(ctx context.Context, id string, version int64) error {
	return changeTreatmentBatch(ctx, t.tx, id, domain.TreatmentBatchCancelled, version)
}

func changeTreatmentBatch(ctx context.Context, q sqler, id string, status domain.TreatmentBatchStatus, version int64) error {
	if status == domain.TreatmentBatchCancelled {
		var changed int
		err := q.QueryRow(ctx, `WITH changed AS (
			UPDATE treatment_batches SET status='cancelled',version=version+1,completed_at=now()
			WHERE id=$1 AND version=$2 AND status IN ('queued','running')
			AND NOT EXISTS (SELECT 1 FROM condition_observations WHERE treatment_batch_id=$1)
			RETURNING id
		), restored AS (
			UPDATE treatment_tasks s SET status='accepted',version=version+1
			FROM treatment_batch_items bs, changed
			WHERE bs.treatment_batch_id=changed.id AND s.id=bs.treatment_task_id AND s.status='in_progress'
			RETURNING s.id
		)
		SELECT count(*) FROM changed`, id, version).Scan(&changed)
		if err != nil {
			return fmt.Errorf("cancel projectBatch: %w", err)
		}
		if changed != 1 {
			return domain.ErrConflict
		}
		return nil
	}
	allowedFrom := []string{}
	switch status {
	case domain.TreatmentBatchRunning:
		allowedFrom = []string{string(domain.TreatmentBatchQueued)}
	case domain.TreatmentBatchCompleted:
		allowedFrom = []string{string(domain.TreatmentBatchRunning)}
	default:
		return domain.ErrInvalidTransition
	}
	result, err := q.Exec(ctx, `UPDATE treatment_batches SET status=$1,version=version+1,started_at=CASE WHEN $1='running' THEN now() ELSE started_at END,completed_at=CASE WHEN $1='completed' THEN now() ELSE completed_at END
		WHERE id=$2 AND version=$3 AND status=ANY($4)
		AND ($1 <> 'completed' OR NOT EXISTS (
			SELECT 1 FROM treatment_batch_items bs
			LEFT JOIN condition_observations r ON r.treatment_batch_id=bs.treatment_batch_id AND r.treatment_task_id=bs.treatment_task_id
			WHERE bs.treatment_batch_id=$2 AND (r.id IS NULL OR r.status='pending')
		))`, status, id, version, allowedFrom)
	if err != nil {
		return fmt.Errorf("change projectBatch: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}
