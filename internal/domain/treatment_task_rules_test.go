package domain

import (
	"errors"
	"testing"
	"time"
)

func TestCustodyTransferValidation(t *testing.T) {
	c := CustodyTransfer{TreatmentTaskID: "s1", To: "conservator-2", Location: "lab", RecordedAt: time.Now().UTC()}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (CustodyTransfer{TreatmentTaskID: "s1"}).Validate(); !errors.Is(err, ErrConflict) {
		t.Fatalf("missing custody_transfer fields = %v", err)
	}
}

func TestTreatmentTaskInProgressRequiresAcceptedAndUnexpired(t *testing.T) {
	now := time.Now().UTC()
	s := TreatmentTask{Status: TreatmentTaskAccepted, ExpiresAt: now.Add(time.Hour)}
	if err := s.CanBePerformed(now); err != nil {
		t.Fatal(err)
	}
	s.Status = TreatmentTaskCompleted
	if err := s.CanBePerformed(now); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("status error = %v", err)
	}
	s.Status = TreatmentTaskAccepted
	if err := s.CanBePerformed(now.Add(2 * time.Hour)); !errors.Is(err, ErrExpired) {
		t.Fatalf("expiry error = %v", err)
	}
}

func TestConditionObservationDecisionRejectsNegativeLimit(t *testing.T) {
	status, err := ConditionObservationDecision(1, 2)
	if err != nil || status != ConditionObservationVerified {
		t.Fatalf("decision = %s, %v", status, err)
	}
	if _, err := ConditionObservationDecision(1, -1); !errors.Is(err, ErrConflict) {
		t.Fatalf("negative limit error = %v", err)
	}
}
