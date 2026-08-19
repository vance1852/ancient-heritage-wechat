package domain

import (
	"errors"
	"testing"
)

func TestTreatmentBatchAddsTreatmentTasksWithoutSharingSlice(t *testing.T) {
	b := TreatmentBatch{Code: "B-1", Method: "water-ph", Capacity: 3, TreatmentTasks: []string{"s1"}}
	updated, err := b.AddTreatmentTasks([]string{"s2"})
	if err != nil {
		t.Fatal(err)
	}
	updated.TreatmentTasks[0] = "changed"
	if b.TreatmentTasks[0] != "s1" {
		t.Fatal("projectBatch input slice was polluted")
	}
	if len(updated.TreatmentTasks) != 2 {
		t.Fatalf("treatment_tasks = %v", updated.TreatmentTasks)
	}
}

func TestTreatmentBatchRejectsDuplicateAndCapacityOverflow(t *testing.T) {
	b := TreatmentBatch{Code: "B-1", Method: "water-ph", Capacity: 2, TreatmentTasks: []string{"s1"}}
	if _, err := b.AddTreatmentTasks([]string{"s1"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate error = %v", err)
	}
	if _, err := b.AddTreatmentTasks([]string{"s2", "s3"}); !errors.Is(err, ErrCapacityExceeded) {
		t.Fatalf("capacity error = %v", err)
	}
}

func TestTreatmentBatchValidation(t *testing.T) {
	if err := (TreatmentBatch{Code: "B", Method: "m", Capacity: 1}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (TreatmentBatch{Code: "B", Method: "m", Capacity: 0}).Validate(); !errors.Is(err, ErrConflict) {
		t.Fatalf("invalid capacity error = %v", err)
	}
}
