package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

type TreatmentBatchJob struct {
	ID          string
	Attempts    int
	MaxAttempts int
}
type TreatmentBatchExecutor interface {
	Execute(context.Context, TreatmentBatchJob) error
}

type TreatmentBatchProcessor struct {
	executor TreatmentBatchExecutor
	policy   RetryPolicy
	logger   *slog.Logger
	metrics  *Metrics
}

func NewTreatmentBatchProcessor(executor TreatmentBatchExecutor, policy RetryPolicy, logger *slog.Logger, metrics *Metrics) *TreatmentBatchProcessor {
	if logger == nil {
		logger = slog.Default()
	}
	if metrics == nil {
		metrics = &Metrics{}
	}
	return &TreatmentBatchProcessor{executor: executor, policy: policy, logger: logger, metrics: metrics}
}

func (p *TreatmentBatchProcessor) Process(ctx context.Context, job TreatmentBatchJob) error {
	if job.ID == "" {
		return fmt.Errorf("projectBatch job id is required")
	}
	if p.executor == nil {
		return fmt.Errorf("projectBatch executor is nil")
	}
	policy := p.policy
	if job.MaxAttempts > 0 && policy.Attempts > job.MaxAttempts {
		policy.Attempts = job.MaxAttempts
	}
	start := time.Now()
	err := RunWithRetry(ctx, policy, func(callCtx context.Context) error { job.Attempts++; return p.executor.Execute(callCtx, job) })
	p.metrics.RecordRun()
	if err != nil {
		p.metrics.RecordFailure()
		p.logger.Error("projectBatch job failed", "treatment_batch_id", job.ID, "attempts", job.Attempts, "duration", time.Since(start), "error", err)
		return err
	}
	p.logger.Info("projectBatch job completed", "treatment_batch_id", job.ID, "attempts", job.Attempts, "duration", time.Since(start))
	return nil
}
