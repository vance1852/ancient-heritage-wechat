package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"manuscript-conservation/internal/domain"
	"manuscript-conservation/internal/repository"
)

type Clock func() time.Time

type Service struct {
	repo repository.Repository
	now  Clock
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo, now: func() time.Time { return time.Now().UTC() }}
}

func (s *Service) WithClock(clock Clock) *Service {
	if clock != nil {
		s.now = clock
	}
	return s
}

type RequestMeta struct {
	RequestID     string
	ConservatorID *string
}

type CreateConservationProjectRequest struct {
	Code        string
	Name        string
	Timezone    string
	StartsAt    time.Time
	EndsAt      time.Time
	CreatedBy   string
	Manuscripts []repository.ManuscriptInput
}

type CreateConservationProjectResponse struct {
	ConservationProject domain.ConservationProject `json:"project"`
	ManuscriptIDs       []string                   `json:"manuscript_ids"`
}

func (s *Service) CreateConservationProject(ctx context.Context, meta RequestMeta, in CreateConservationProjectRequest) (CreateConservationProjectResponse, error) {
	if in.Code == "" || in.Name == "" || in.CreatedBy == "" || len(in.Manuscripts) == 0 {
		return CreateConservationProjectResponse{}, fmt.Errorf("code, name, creator and manuscripts are required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateBusinessCode(in.Code); err != nil {
		return CreateConservationProjectResponse{}, err
	}
	if err := validateCode(in.Name, "project name"); err != nil {
		return CreateConservationProjectResponse{}, err
	}
	if _, err := time.LoadLocation(in.Timezone); err != nil {
		return CreateConservationProjectResponse{}, fmt.Errorf("invalid project timezone: %w", domain.ErrConflict)
	}
	seenManuscripts := make(map[string]struct{}, len(in.Manuscripts))
	for _, manuscript := range in.Manuscripts {
		if err := (domain.Manuscript{Code: manuscript.Code, RoomLabel: manuscript.RoomLabel, RequiredTasks: manuscript.RequiredTasks}).Validate(); err != nil {
			return CreateConservationProjectResponse{}, err
		}
		if err := domain.ValidateBusinessCode(manuscript.Code); err != nil {
			return CreateConservationProjectResponse{}, err
		}
		if _, exists := seenManuscripts[manuscript.Code]; exists {
			return CreateConservationProjectResponse{}, fmt.Errorf("duplicate manuscript code %s: %w", manuscript.Code, domain.ErrConflict)
		}
		seenManuscripts[manuscript.Code] = struct{}{}
	}
	project := domain.ConservationProject{ID: uuid.NewString(), Code: in.Code, Name: in.Name, Status: domain.ConservationProjectDraft, Timezone: in.Timezone, StartsAt: in.StartsAt, EndsAt: in.EndsAt, Version: 1, CreatedBy: in.CreatedBy}
	if err := project.ValidateWindow(s.now()); err != nil {
		return CreateConservationProjectResponse{}, err
	}
	response := CreateConservationProjectResponse{ConservationProject: project, ManuscriptIDs: make([]string, 0, len(in.Manuscripts))}
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.CreateConservationProject(ctx, &project); err != nil {
			return err
		}
		for _, manuscript := range in.Manuscripts {
			manuscript.ProjectID = project.ID
			id, err := tx.CreateManuscript(ctx, manuscript)
			if err != nil {
				return err
			}
			response.ManuscriptIDs = append(response.ManuscriptIDs, id)
		}
		return tx.WriteAudit(ctx, audit(meta, "manuscript_project", project.ID, "create", "success", nil))
	})
	if err != nil {
		return CreateConservationProjectResponse{}, err
	}
	return response, nil
}

func (s *Service) ScheduleConservationProject(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advanceConservationProject(ctx, meta, id, domain.ConservationProjectScheduled, version, "schedule")
}

func (s *Service) ActivateConservationProject(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advanceConservationProject(ctx, meta, id, domain.ConservationProjectActive, version, "activate")
}

func (s *Service) CloseConservationProject(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advanceConservationProject(ctx, meta, id, domain.ConservationProjectClosed, version, "close")
}

func (s *Service) advanceConservationProject(ctx context.Context, meta RequestMeta, id string, next domain.ConservationProjectStatus, version int64, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		project, err := tx.GetConservationProject(ctx, id)
		if err != nil {
			return err
		}
		if !project.Status.CanMoveTo(next) {
			return fmt.Errorf("project %s: %w", id, domain.ErrInvalidTransition)
		}
		if err := tx.AdvanceConservationProject(ctx, id, next, version); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "manuscript_project", id, action, "success", nil))
	})
}

func (s *Service) CreateTreatmentTask(ctx context.Context, meta RequestMeta, in repository.TreatmentTaskInput) (domain.TreatmentTask, error) {
	request := domain.TreatmentTaskRequest{ProjectID: in.ProjectID, ManuscriptID: in.ManuscriptID, TaskCode: in.TaskCode, ExpiresAt: in.ExpiresAt}
	if err := request.Validate(s.now()); err != nil {
		return domain.TreatmentTask{}, err
	}
	if err := domain.ValidateBusinessCode(in.TaskCode); err != nil {
		return domain.TreatmentTask{}, err
	}
	var task domain.TreatmentTask
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		placement, ok := tx.(interface {
			ValidateConservationProjectManuscript(context.Context, string, string) error
		})
		if !ok {
			return fmt.Errorf("task placement repository unavailable")
		}
		if err := placement.ValidateConservationProjectManuscript(ctx, in.ProjectID, in.ManuscriptID); err != nil {
			return err
		}
		var err error
		task, err = tx.CreateTreatmentTask(ctx, in)
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "manuscript_task", task.ID, "create", "success", nil))
	})
	return task, err
}

func (s *Service) CompleteTreatmentTask(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.moveTreatmentTask(ctx, meta, id, version, domain.TreatmentTaskCompleted, "complete")
}

func (s *Service) CustodyTransferTreatmentTask(ctx context.Context, meta RequestMeta, in repository.CustodyTransferInput, version int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.MoveTreatmentTask(ctx, in.TreatmentTaskID, domain.TreatmentTaskCustodyTransferPending, version, in.RecordedAt); err != nil {
			return err
		}
		if err := tx.RecordCustodyTransfer(ctx, in); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "manuscript_task", in.TreatmentTaskID, "custody_transfer", "success", nil))
	})
}

func (s *Service) AcceptTreatmentTask(ctx context.Context, meta RequestMeta, in repository.CustodyTransferInput, version int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.MoveTreatmentTask(ctx, in.TreatmentTaskID, domain.TreatmentTaskAccepted, version, in.RecordedAt); err != nil {
			return err
		}
		if err := tx.RecordCustodyTransfer(ctx, in); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "manuscript_task", in.TreatmentTaskID, "accept", "success", nil))
	})
}

func (s *Service) CreateTreatmentBatch(ctx context.Context, meta RequestMeta, in repository.TreatmentBatchInput, taskIDs []string) (string, error) {
	if len(taskIDs) == 0 || len(taskIDs) > in.Capacity {
		return "", domain.ErrCapacityExceeded
	}
	if err := (domain.TreatmentBatch{Code: in.Code, Method: in.Method, Capacity: in.Capacity, TreatmentTasks: taskIDs}).Validate(); err != nil {
		return "", err
	}
	if err := domain.ValidateBusinessCode(in.Code); err != nil {
		return "", err
	}
	if err := validateIDs(taskIDs); err != nil {
		return "", err
	}
	var id string
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		var err error
		id, err = tx.CreateTreatmentBatch(ctx, in)
		if err != nil {
			return err
		}
		if err := tx.AttachTreatmentTasks(ctx, id, append([]string(nil), taskIDs...)); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "project_batch", id, "create", "success", nil))
	})
	return id, err
}

func (s *Service) SubmitConditionObservation(ctx context.Context, meta RequestMeta, in repository.ConditionObservationInput) (string, error) {
	if in.TreatmentTaskID == "" || in.TreatmentBatchID == "" || in.RecorderID == "" || in.ObservedAt.IsZero() {
		return "", fmt.Errorf("condition_record identifiers and observed_at are required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateConditionObservation(in.RiskScore, in.AlertThreshold, in.Scale); err != nil {
		return "", err
	}
	var id string
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		target, ok := tx.(interface {
			ValidateConditionObservationTarget(context.Context, string, string) error
			GetConservator(context.Context, string) (domain.Conservator, error)
		})
		if !ok {
			return fmt.Errorf("condition_record target repository unavailable")
		}
		if err := target.ValidateConditionObservationTarget(ctx, in.TreatmentTaskID, in.TreatmentBatchID); err != nil {
			return err
		}
		recorder, err := target.GetConservator(ctx, in.RecorderID)
		if err != nil {
			return err
		}
		if !recorder.CanRecordConditionObservation() {
			return fmt.Errorf("conservator role %s cannot record condition_observations: %w", recorder.Role, domain.ErrConflict)
		}
		id, err = tx.CreateConditionObservation(ctx, in)
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "condition_record", id, "record", "success", nil))
	})
	return id, err
}

func (s *Service) ReviewConditionObservation(ctx context.Context, meta RequestMeta, condition_recordID, taskID string, accepted bool, condition_recordVersion, taskVersion int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		condition_record, ok := tx.(interface {
			ConditionObservationTaskID(context.Context, string) (string, error)
		})
		if !ok {
			return fmt.Errorf("condition_record query repository unavailable")
		}
		actualTreatmentTaskID, err := condition_record.ConditionObservationTaskID(ctx, condition_recordID)
		if err != nil {
			return err
		}
		if actualTreatmentTaskID != taskID {
			return fmt.Errorf("condition_record and task do not match: %w", domain.ErrConflict)
		}
		if err := tx.ReviewConditionObservationRecord(ctx, condition_recordID, accepted, condition_recordVersion, s.now()); err != nil {
			return err
		}
		next := domain.TreatmentTaskVerified
		if !accepted {
			next = domain.TreatmentTaskRejected
		}
		if err := tx.MoveTreatmentTask(ctx, taskID, next, taskVersion, s.now()); err != nil {
			return err
		}
		if !accepted {
			safety_alertID, err := tx.CreatePreservationAlert(ctx, repository.PreservationAlertInput{TreatmentTaskID: taskID, Kind: "reassess", Reason: "risk score exceeded the alert threshold", DueAt: s.now().Add(72 * time.Hour)})
			if err != nil {
				return err
			}
			if err := tx.WriteAudit(ctx, audit(meta, "safety_alert", safety_alertID, "open", "success", nil)); err != nil {
				return err
			}
		}
		return tx.WriteAudit(ctx, audit(meta, "condition_record", condition_recordID, "review", "success", nil))
	})
}

func (s *Service) ArchiveTreatmentTask(ctx context.Context, meta RequestMeta, taskID string, version int64) error {
	return s.moveTreatmentTask(ctx, meta, taskID, version, domain.TreatmentTaskArchived, "archive")
}

func (s *Service) ListTreatmentTasks(ctx context.Context, offset, limit int, projectID string, status domain.TreatmentTaskStatus) (repository.Page, error) {
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return s.repo.ListTreatmentTasks(ctx, offset, limit, projectID, status)
}

func (s *Service) DuePreservationAlerts(ctx context.Context, before time.Time, limit int) ([]repository.PreservationAlertInput, error) {
	return s.repo.DuePreservationAlerts(ctx, before, limit)
}

func (s *Service) moveTreatmentTask(ctx context.Context, meta RequestMeta, id string, version int64, next domain.TreatmentTaskStatus, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		task, err := tx.GetTreatmentTask(ctx, id)
		if err != nil {
			return err
		}
		if next == domain.TreatmentTaskCompleted {
			project, err := tx.GetConservationProject(ctx, task.ProjectID)
			if err != nil {
				return err
			}
			if !project.CanExecuteAt(s.now()) {
				return fmt.Errorf("project is not active for task execution: %w", domain.ErrInvalidTransition)
			}
		}
		updated, err := task.Move(next, s.now())
		if err != nil {
			return err
		}
		if err := tx.MoveTreatmentTask(ctx, id, updated.Status, version, s.now()); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "manuscript_task", id, action, "success", nil))
	})
}

func audit(meta RequestMeta, objectType, objectID, action, outcome string, detail []byte) repository.AuditInput {
	return repository.AuditInput{RequestID: meta.RequestID, ConservatorID: meta.ConservatorID, ObjectType: objectType, ObjectID: objectID, Action: action, Outcome: outcome, Detail: detail}
}
