package domain

import (
	"fmt"
	"strings"
	"time"
)

type CustodyTransfer struct {
	TreatmentTaskID string
	From            string
	To              string
	Location        string
	RecordedAt      time.Time
}

func (c CustodyTransfer) Validate() error {
	if strings.TrimSpace(c.TreatmentTaskID) == "" || strings.TrimSpace(c.To) == "" || strings.TrimSpace(c.Location) == "" {
		return fmt.Errorf("custody_transfer task, receiver and location are required: %w", ErrConflict)
	}
	if !c.RecordedAt.IsZero() && c.RecordedAt.After(time.Now().UTC().Add(5*time.Minute)) {
		return fmt.Errorf("custody_transfer timestamp is in the future: %w", ErrConflict)
	}
	return nil
}

func (s TreatmentTask) CanBePerformed(now time.Time) error {
	if s.Status != TreatmentTaskAccepted {
		return fmt.Errorf("task is not accepted: %w", ErrInvalidTransition)
	}
	if now.After(s.ExpiresAt) {
		return ErrExpired
	}
	return nil
}

func (s TreatmentTask) CanBeArchived() bool {
	return s.Status == TreatmentTaskVerified || s.Status == TreatmentTaskRejected
}

func ConditionObservationDecision(riskScore, alertThreshold float64) (ConditionObservationStatus, error) {
	if alertThreshold < 0 {
		return "", fmt.Errorf("alert threshold cannot be negative: %w", ErrConflict)
	}
	if riskScore > alertThreshold {
		return ConditionObservationRejected, nil
	}
	return ConditionObservationVerified, nil
}
