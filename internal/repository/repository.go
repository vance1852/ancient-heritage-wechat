package repository

import (
	"context"
	"time"

	"manuscript-conservation/internal/domain"
)

type Page struct {
	Items  []domain.TreatmentTask `json:"items"`
	Total  int                    `json:"total"`
	Offset int                    `json:"offset"`
	Limit  int                    `json:"limit"`
}

type ManuscriptInput struct {
	ProjectID     string `json:"project_id"`
	Code          string `json:"code"`
	RoomLabel     string `json:"room_label"`
	RequiredTasks int    `json:"required_tasks"`
}

type TreatmentTaskInput struct {
	ProjectID    string    `json:"project_id"`
	ManuscriptID string    `json:"manuscript_id"`
	TaskCode     string    `json:"task_code"`
	ExpiresAt    time.Time `json:"expires_at"`
}

type CustodyTransferInput struct {
	TreatmentTaskID string
	From            *string
	To              string
	Location        string
	RecordedAt      time.Time
	Note            string
}

type TreatmentBatchInput struct {
	Code     string `json:"code"`
	Method   string `json:"method"`
	Capacity int    `json:"capacity"`
}

type ConditionObservationInput struct {
	TreatmentTaskID  string    `json:"treatment_task_id"`
	TreatmentBatchID string    `json:"treatment_batch_id"`
	RecorderID       string    `json:"recorded_by"`
	RiskScore        float64   `json:"risk_score"`
	Scale            string    `json:"scale"`
	AlertThreshold   float64   `json:"alert_threshold"`
	ObservedAt       time.Time `json:"observed_at"`
}

type PreservationAlertInput struct {
	TreatmentTaskID string    `json:"treatment_task_id"`
	Kind            string    `json:"kind"`
	Reason          string    `json:"reason"`
	DueAt           time.Time `json:"due_at"`
}

type AuditInput struct {
	RequestID     string
	ConservatorID *string
	ObjectType    string
	ObjectID      string
	Action        string
	Outcome       string
	Detail        []byte
}

type Repository interface {
	InTx(context.Context, func(Repository) error) error
	CreateConservationProject(context.Context, *domain.ConservationProject) error
	GetConservationProject(context.Context, string) (domain.ConservationProject, error)
	AdvanceConservationProject(context.Context, string, domain.ConservationProjectStatus, int64) error
	CreateManuscript(context.Context, ManuscriptInput) (string, error)
	CreateTreatmentTask(context.Context, TreatmentTaskInput) (domain.TreatmentTask, error)
	GetTreatmentTask(context.Context, string) (domain.TreatmentTask, error)
	MoveTreatmentTask(context.Context, string, domain.TreatmentTaskStatus, int64, time.Time) error
	RecordCustodyTransfer(context.Context, CustodyTransferInput) error
	CreateTreatmentBatch(context.Context, TreatmentBatchInput) (string, error)
	AttachTreatmentTasks(context.Context, string, []string) error
	CreateConditionObservation(context.Context, ConditionObservationInput) (string, error)
	ReviewConditionObservationRecord(context.Context, string, bool, int64, time.Time) error
	CreatePreservationAlert(context.Context, PreservationAlertInput) (string, error)
	ListTreatmentTasks(context.Context, int, int, string, domain.TreatmentTaskStatus) (Page, error)
	DuePreservationAlerts(context.Context, time.Time, int) ([]PreservationAlertInput, error)
	WriteAudit(context.Context, AuditInput) error
	Close() error
}
