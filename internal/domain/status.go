package domain

import (
	"fmt"
	"time"
)

type ConservationProjectStatus string

const (
	ConservationProjectDraft     ConservationProjectStatus = "draft"
	ConservationProjectScheduled ConservationProjectStatus = "scheduled"
	ConservationProjectActive    ConservationProjectStatus = "active"
	ConservationProjectClosed    ConservationProjectStatus = "closed"
)

func (s ConservationProjectStatus) CanMoveTo(next ConservationProjectStatus) bool {
	switch s {
	case ConservationProjectDraft:
		return next == ConservationProjectScheduled
	case ConservationProjectScheduled:
		return next == ConservationProjectActive || next == ConservationProjectClosed
	case ConservationProjectActive:
		return next == ConservationProjectClosed
	default:
		return false
	}
}

type TreatmentTaskStatus string

const (
	TreatmentTaskQueued                 TreatmentTaskStatus = "queued"
	TreatmentTaskCompleted              TreatmentTaskStatus = "completed"
	TreatmentTaskCustodyTransferPending TreatmentTaskStatus = "custody_transfer_pending"
	TreatmentTaskAccepted               TreatmentTaskStatus = "accepted"
	TreatmentTaskInProgress             TreatmentTaskStatus = "in_progress"
	TreatmentTaskVerified               TreatmentTaskStatus = "verified"
	TreatmentTaskRejected               TreatmentTaskStatus = "rejected"
	TreatmentTaskArchived               TreatmentTaskStatus = "archived"
)

func (s TreatmentTaskStatus) CanMoveTo(next TreatmentTaskStatus) bool {
	switch s {
	case TreatmentTaskQueued:
		return next == TreatmentTaskCompleted
	case TreatmentTaskCompleted:
		return next == TreatmentTaskCustodyTransferPending
	case TreatmentTaskCustodyTransferPending:
		return next == TreatmentTaskAccepted
	case TreatmentTaskAccepted:
		return next == TreatmentTaskInProgress
	case TreatmentTaskInProgress:
		return next == TreatmentTaskVerified || next == TreatmentTaskRejected
	case TreatmentTaskRejected:
		return next == TreatmentTaskArchived
	case TreatmentTaskVerified:
		return next == TreatmentTaskArchived
	default:
		return false
	}
}

type ConservationProject struct {
	ID        string                    `json:"id"`
	Code      string                    `json:"code"`
	Name      string                    `json:"name"`
	Status    ConservationProjectStatus `json:"status"`
	Timezone  string                    `json:"timezone"`
	StartsAt  time.Time                 `json:"starts_at"`
	EndsAt    time.Time                 `json:"ends_at"`
	Version   int64                     `json:"version"`
	CreatedBy string                    `json:"created_by"`
}

func (p ConservationProject) ValidateWindow(now time.Time) error {
	if p.EndsAt.Before(p.StartsAt) || p.EndsAt.Equal(p.StartsAt) {
		return fmt.Errorf("project end must be after start: %w", ErrConflict)
	}
	if p.Timezone == "" {
		return fmt.Errorf("timezone is required: %w", ErrConflict)
	}
	if now.After(p.EndsAt) && p.Status != ConservationProjectClosed {
		return fmt.Errorf("project window has elapsed: %w", ErrExpired)
	}
	return nil
}

type TreatmentTask struct {
	ID           string              `json:"id"`
	ProjectID    string              `json:"project_id"`
	ManuscriptID string              `json:"manuscript_id"`
	TaskCode     string              `json:"task_code"`
	Status       TreatmentTaskStatus `json:"status"`
	CompletedAt  *time.Time          `json:"completed_at,omitempty"`
	AcceptedAt   *time.Time          `json:"accepted_at,omitempty"`
	ExpiresAt    time.Time           `json:"expires_at"`
	Version      int64               `json:"version"`
}

func EligibleForExecution(status TreatmentTaskStatus, expiresAt, now time.Time) bool {
	if status != TreatmentTaskAccepted {
		return false
	}
	if expiresAt.Before(now) {
		return false
	}
	return true
}

func (s TreatmentTask) Move(next TreatmentTaskStatus, now time.Time) (TreatmentTask, error) {
	if !s.Status.CanMoveTo(next) {
		return TreatmentTask{}, fmt.Errorf("%s -> %s: %w", s.Status, next, ErrInvalidTransition)
	}
	if now.After(s.ExpiresAt) && next != TreatmentTaskArchived {
		return TreatmentTask{}, fmt.Errorf("task %s expired: %w", s.TaskCode, ErrExpired)
	}
	s.Status = next
	s.Version++
	if next == TreatmentTaskCompleted {
		s.CompletedAt = &now
	}
	if next == TreatmentTaskAccepted {
		s.AcceptedAt = &now
	}
	return s, nil
}

type TreatmentBatchStatus string

const (
	TreatmentBatchQueued    TreatmentBatchStatus = "queued"
	TreatmentBatchRunning   TreatmentBatchStatus = "running"
	TreatmentBatchCompleted TreatmentBatchStatus = "completed"
	TreatmentBatchCancelled TreatmentBatchStatus = "cancelled"
)

func (s TreatmentBatchStatus) CanMoveTo(next TreatmentBatchStatus) bool {
	switch s {
	case TreatmentBatchQueued:
		return next == TreatmentBatchRunning || next == TreatmentBatchCancelled
	case TreatmentBatchRunning:
		return next == TreatmentBatchCompleted || next == TreatmentBatchCancelled
	default:
		return false
	}
}

type ConditionObservationStatus string

const (
	ConditionObservationPending  ConditionObservationStatus = "pending"
	ConditionObservationVerified ConditionObservationStatus = "verified"
	ConditionObservationRejected ConditionObservationStatus = "rejected"
)

func (r ConditionObservationStatus) Outcome(riskScore, alertThreshold float64) ConditionObservationStatus {
	if riskScore > alertThreshold {
		return ConditionObservationRejected
	}
	return ConditionObservationVerified
}
