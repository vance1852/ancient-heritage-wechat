package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"manuscript-conservation/internal/domain"
)

func (p *Postgres) ClosePreservationAlert(ctx context.Context, id string, now time.Time) error {
	return closePreservationAlert(ctx, p.pool, id, now)
}
func (t *transaction) ClosePreservationAlert(ctx context.Context, id string, now time.Time) error {
	return closePreservationAlert(ctx, t.tx, id, now)
}

func (p *Postgres) GetPreservationAlert(ctx context.Context, id string) (domain.PreservationAlert, error) {
	var d domain.PreservationAlert
	err := p.pool.QueryRow(ctx, `SELECT id,treatment_task_id,kind,status,reason,due_at,closed_at FROM preservation_alerts WHERE id=$1`, id).Scan(&d.ID, &d.TreatmentTaskID, &d.Kind, &d.Status, &d.Reason, &d.DueAt, &d.ClosedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.PreservationAlert{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.PreservationAlert{}, fmt.Errorf("get safety_alert: %w", err)
	}
	return d, nil
}

func closePreservationAlert(ctx context.Context, q sqler, id string, now time.Time) error {
	result, err := q.Exec(ctx, `UPDATE preservation_alerts SET status='closed',closed_at=$1 WHERE id=$2 AND status IN ('open','in_progress')`, now, id)
	if err != nil {
		return fmt.Errorf("close safety_alert: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func (p *Postgres) MarkPreservationAlertInProgress(ctx context.Context, id string) error {
	return markPreservationAlertInProgress(ctx, p.pool, id)
}

func (t *transaction) MarkPreservationAlertInProgress(ctx context.Context, id string) error {
	return markPreservationAlertInProgress(ctx, t.tx, id)
}

func markPreservationAlertInProgress(ctx context.Context, q sqler, id string) error {
	result, err := q.Exec(ctx, `UPDATE preservation_alerts SET status='in_progress' WHERE id=$1 AND status='open'`, id)
	if err != nil {
		return fmt.Errorf("mark safety_alert in progress: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}
