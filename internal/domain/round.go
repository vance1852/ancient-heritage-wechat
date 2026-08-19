package domain

import (
	"fmt"
	"strings"
)

type TreatmentBatch struct {
	ID             string
	Code           string
	Status         TreatmentBatchStatus
	Method         string
	Capacity       int
	TreatmentTasks []string
	Version        int64
}

func (b TreatmentBatch) Validate() error {
	if strings.TrimSpace(b.Code) == "" || strings.TrimSpace(b.Method) == "" {
		return fmt.Errorf("manuscript round code and method are required: %w", ErrConflict)
	}
	if b.Capacity < 1 {
		return fmt.Errorf("manuscript round capacity must be positive: %w", ErrConflict)
	}
	if len(b.TreatmentTasks) > b.Capacity {
		return ErrCapacityExceeded
	}
	return nil
}

func (b TreatmentBatch) AddTreatmentTasks(ids []string) (TreatmentBatch, error) {
	seen := make(map[string]struct{}, len(b.TreatmentTasks))
	for _, id := range b.TreatmentTasks {
		seen[id] = struct{}{}
	}
	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			return TreatmentBatch{}, fmt.Errorf("task id is empty: %w", ErrConflict)
		}
		if _, exists := seen[id]; exists {
			return TreatmentBatch{}, fmt.Errorf("duplicate task in manuscript round: %w", ErrConflict)
		}
		seen[id] = struct{}{}
	}
	if len(b.TreatmentTasks)+len(ids) > b.Capacity {
		return TreatmentBatch{}, ErrCapacityExceeded
	}
	b.TreatmentTasks = append(append([]string(nil), b.TreatmentTasks...), ids...)
	return b, nil
}
