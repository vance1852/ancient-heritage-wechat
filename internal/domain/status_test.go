package domain

import (
	"errors"
	"testing"
	"time"
)

func TestConservationProjectTransitions(t *testing.T) {
	cases := []struct {
		from, to ConservationProjectStatus
		want     bool
	}{
		{ConservationProjectDraft, ConservationProjectScheduled, true},
		{ConservationProjectScheduled, ConservationProjectActive, true},
		{ConservationProjectActive, ConservationProjectClosed, true},
		{ConservationProjectDraft, ConservationProjectActive, false},
		{ConservationProjectClosed, ConservationProjectDraft, false},
	}
	for _, tc := range cases {
		if got := tc.from.CanMoveTo(tc.to); got != tc.want {
			t.Errorf("%s -> %s = %v, want %v", tc.from, tc.to, got, tc.want)
		}
	}
}

func TestTreatmentTaskMoveSetsTimestampsAndVersion(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	task := TreatmentTask{ID: "s1", TaskCode: "S-1", Status: TreatmentTaskQueued, ExpiresAt: now.Add(time.Hour), Version: 3}
	updated, err := task.Move(TreatmentTaskCompleted, now)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != TreatmentTaskCompleted || updated.Version != 4 || updated.CompletedAt == nil || !updated.CompletedAt.Equal(now) {
		t.Fatalf("unexpected collected task: %+v", updated)
	}
}

func TestTreatmentTaskRejectsInvalidMoveAndExpiredTreatmentTask(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	task := TreatmentTask{TaskCode: "S-1", Status: TreatmentTaskQueued, ExpiresAt: now.Add(-time.Minute), Version: 1}
	if _, err := task.Move(TreatmentTaskAccepted, now); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("invalid transition error = %v", err)
	}
	task.Status = TreatmentTaskCompleted
	if _, err := task.Move(TreatmentTaskCustodyTransferPending, now); !errors.Is(err, ErrExpired) {
		t.Fatalf("expired error = %v", err)
	}
}

func TestConditionObservationOutcomeUsesInclusiveThreshold(t *testing.T) {
	if ConditionObservationVerified != ConditionObservationStatus("verified") {
		t.Fatal("approved value changed")
	}
	if ConditionObservationStatus(ConditionObservationVerified).Outcome(10, 10) != ConditionObservationVerified {
		t.Fatal("value at limit should be approved")
	}
	if ConditionObservationStatus(ConditionObservationVerified).Outcome(10.01, 10) != ConditionObservationRejected {
		t.Fatal("value over limit should be rejected")
	}
}
