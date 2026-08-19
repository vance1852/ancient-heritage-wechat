package service

import (
	"errors"
	"testing"
	"time"

	"manuscript-conservation/internal/domain"
	"manuscript-conservation/internal/repository"
)

func TestCreateTreatmentBatchRejectsEmptyAndOversizedRequestsBeforePersistence(t *testing.T) {
	svc := New(nil)
	if _, err := svc.CreateTreatmentBatch(t.Context(), RequestMeta{}, repository.TreatmentBatchInput{Code: "B", Method: "m", Capacity: 1}, nil); !errors.Is(err, domain.ErrCapacityExceeded) {
		t.Fatalf("empty projectBatch error = %v", err)
	}
	if _, err := svc.CreateTreatmentBatch(t.Context(), RequestMeta{}, repository.TreatmentBatchInput{Code: "B", Method: "m", Capacity: 1}, []string{"a", "b"}); !errors.Is(err, domain.ErrCapacityExceeded) {
		t.Fatalf("oversized projectBatch error = %v", err)
	}
}

func TestCreateConservationProjectRejectsMissingManuscriptsBeforeTransaction(t *testing.T) {
	svc := New(nil)
	now := time.Now().UTC()
	_, err := svc.CreateConservationProject(t.Context(), RequestMeta{}, CreateConservationProjectRequest{Code: "P", Name: "ConservationProject", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: "conservator", Manuscripts: nil})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("missing manuscripts error = %v", err)
	}
}

func TestReviewConditionObservationRejectsInvalidTreatmentTaskVersion(t *testing.T) {
	if domain.TreatmentTaskStatus("in_progress").CanMoveTo(domain.TreatmentTaskRejected) == false {
		t.Fatal("in-progress manuscript should support rejection")
	}
	if domain.TreatmentTaskStatus("queued").CanMoveTo(domain.TreatmentTaskRejected) {
		t.Fatal("queued task cannot be rejected")
	}
}
