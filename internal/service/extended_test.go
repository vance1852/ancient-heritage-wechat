package service

import (
	"errors"
	"testing"
	"time"

	"manuscript-conservation/internal/domain"
	"manuscript-conservation/internal/repository"
)

func TestAuthorizeRequiresRepositoryAndPermission(t *testing.T) {
	svc := New(nil)
	if err := svc.Authorize(t.Context(), "conservator", "complete"); err == nil {
		t.Fatal("authorization succeeded without repository")
	}
}

func TestOpenPreservationAlertRejectsOldDueTime(t *testing.T) {
	svc := New(nil).WithClock(func() time.Time { return time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC) })
	_, err := svc.OpenPreservationAlert(t.Context(), RequestMeta{}, repository.PreservationAlertInput{TreatmentTaskID: "s1", Kind: "reassess", Reason: "bad", DueAt: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestValidateBulkForManuscriptRejectsMixedManuscripts(t *testing.T) {
	svc := New(nil).WithClock(time.Now)
	requests := []domain.TreatmentTaskRequest{{ProjectID: "p", ManuscriptID: "s1", TaskCode: "S-1", ExpiresAt: time.Now().Add(time.Hour)}, {ProjectID: "p", ManuscriptID: "s2", TaskCode: "S-2", ExpiresAt: time.Now().Add(time.Hour)}}
	if err := svc.ValidateBulkForManuscript(requests, "s1"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}
