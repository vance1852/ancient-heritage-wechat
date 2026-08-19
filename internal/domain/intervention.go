package domain

import (
	"fmt"
	"strings"
	"time"
)

type PreservationAlertStatus string

const (
	PreservationAlertOpen       PreservationAlertStatus = "open"
	PreservationAlertInProgress PreservationAlertStatus = "in_progress"
	PreservationAlertClosed     PreservationAlertStatus = "closed"
)

type PreservationAlert struct {
	ID              string
	TreatmentTaskID string
	Kind            string
	Status          PreservationAlertStatus
	Reason          string
	DueAt           time.Time
	ClosedAt        *time.Time
}

func (d PreservationAlert) Validate(now time.Time) error {
	if d.TreatmentTaskID == "" || strings.TrimSpace(d.Kind) == "" || strings.TrimSpace(d.Reason) == "" {
		return fmt.Errorf("safety_alert fields are required: %w", ErrConflict)
	}
	switch d.Kind {
	case "reassess", "repeat_manuscript", "safety_adjustment", "close_record":
	default:
		return fmt.Errorf("safety_alert kind is invalid: %w", ErrConflict)
	}
	if d.DueAt.Before(now.Add(-24 * time.Hour)) {
		return fmt.Errorf("safety_alert due time is too old: %w", ErrConflict)
	}
	if d.Status == PreservationAlertClosed && d.ClosedAt == nil {
		return fmt.Errorf("closed safety_alert needs closed_at: %w", ErrConflict)
	}
	return nil
}

func (d PreservationAlert) IsDue(now time.Time) bool {
	return d.Status != PreservationAlertClosed && !d.DueAt.After(now)
}
