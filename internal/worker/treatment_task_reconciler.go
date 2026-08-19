package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"manuscript-conservation/internal/domain"
)

type TreatmentTaskExpiryRepository interface {
	ExpiringTreatmentTasks(context.Context, time.Time, int) ([]domain.TreatmentTask, error)
}

type TreatmentTaskExpiryReconciler struct {
	repo    TreatmentTaskExpiryRepository
	log     *slog.Logger
	metrics *Metrics
}

func NewTreatmentTaskExpiryReconciler(repo TreatmentTaskExpiryRepository, logger *slog.Logger, metrics *Metrics) *TreatmentTaskExpiryReconciler {
	if logger == nil {
		logger = slog.Default()
	}
	if metrics == nil {
		metrics = &Metrics{}
	}
	return &TreatmentTaskExpiryReconciler{repo: repo, log: logger, metrics: metrics}
}

func (r *TreatmentTaskExpiryReconciler) Reconcile(ctx context.Context, now time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if r.repo == nil {
		return fmt.Errorf("task expiry repository is nil")
	}
	r.metrics.RecordRun()
	items, err := r.repo.ExpiringTreatmentTasks(ctx, now, 100)
	if err != nil {
		r.metrics.RecordFailure()
		return err
	}
	r.metrics.RecordDue(len(items))
	for _, item := range items {
		r.log.Warn("task is near expiry", "treatment_task_id", item.ID, "task_code", item.TaskCode, "expires_at", item.ExpiresAt)
	}
	return nil
}
