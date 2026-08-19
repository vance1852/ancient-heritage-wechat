package domain

import (
	"fmt"
	"time"
)

type ConstraintSet struct {
	MaxTreatmentTasksPerTreatmentBatch int
	MinimumRemainingTTL                time.Duration
	RequireCustodyTransferChain        bool
}

func (c ConstraintSet) Validate() error {
	if c.MaxTreatmentTasksPerTreatmentBatch < 1 {
		return fmt.Errorf("max treatment_tasks per projectBatch must be positive: %w", ErrConflict)
	}
	if c.MinimumRemainingTTL < 0 {
		return fmt.Errorf("minimum ttl cannot be negative: %w", ErrConflict)
	}
	return nil
}

func (c ConstraintSet) AllowsTreatmentTask(task TreatmentTask, now time.Time) bool {
	if task.Status != TreatmentTaskAccepted {
		return false
	}
	return task.ExpiresAt.Sub(now) >= c.MinimumRemainingTTL
}

func SameConservationProject(treatment_tasks []TreatmentTask) bool {
	if len(treatment_tasks) < 2 {
		return true
	}
	project := treatment_tasks[0].ProjectID
	for _, task := range treatment_tasks[1:] {
		if task.ProjectID != project {
			return false
		}
	}
	return true
}
