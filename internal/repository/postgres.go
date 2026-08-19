package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"manuscript-conservation/internal/db"
	"manuscript-conservation/internal/domain"
)

type Postgres struct {
	pool *db.Pool
}

func NewPostgres(pool *db.Pool) *Postgres { return &Postgres{pool: pool} }

func (p *Postgres) InTx(ctx context.Context, fn func(Repository) error) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	if err := fn(&transaction{tx: tx}); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

func (p *Postgres) Close() error { p.pool.Close(); return nil }

func (p *Postgres) CreateConservationProject(ctx context.Context, project *domain.ConservationProject) error {
	return createConservationProject(ctx, p.pool, project)
}

func (p *Postgres) GetConservationProject(ctx context.Context, id string) (domain.ConservationProject, error) {
	return getConservationProject(ctx, p.pool, id)
}

func (p *Postgres) AdvanceConservationProject(ctx context.Context, id string, status domain.ConservationProjectStatus, version int64) error {
	return advanceConservationProject(ctx, p.pool, id, status, version)
}

func (p *Postgres) CreateManuscript(ctx context.Context, in ManuscriptInput) (string, error) {
	return createManuscript(ctx, p.pool, in)
}
func (p *Postgres) CreateTreatmentTask(ctx context.Context, in TreatmentTaskInput) (domain.TreatmentTask, error) {
	return createTreatmentTask(ctx, p.pool, in)
}
func (p *Postgres) GetTreatmentTask(ctx context.Context, id string) (domain.TreatmentTask, error) {
	return getTreatmentTask(ctx, p.pool, id)
}
func (p *Postgres) MoveTreatmentTask(ctx context.Context, id string, status domain.TreatmentTaskStatus, version int64, now time.Time) error {
	return moveTreatmentTask(ctx, p.pool, id, status, version, now)
}
func (p *Postgres) RecordCustodyTransfer(ctx context.Context, in CustodyTransferInput) error {
	return recordCustodyTransfer(ctx, p.pool, in)
}
func (p *Postgres) CreateTreatmentBatch(ctx context.Context, in TreatmentBatchInput) (string, error) {
	return createTreatmentBatch(ctx, p.pool, in)
}
func (p *Postgres) AttachTreatmentTasks(ctx context.Context, projectBatchID string, taskIDs []string) error {
	return attachTreatmentTasks(ctx, p.pool, projectBatchID, taskIDs)
}
func (p *Postgres) CreateConditionObservation(ctx context.Context, in ConditionObservationInput) (string, error) {
	return createConditionObservation(ctx, p.pool, in)
}
func (p *Postgres) ReviewConditionObservationRecord(ctx context.Context, id string, accepted bool, version int64, now time.Time) error {
	return reviewConditionObservationRecord(ctx, p.pool, id, accepted, version, now)
}
func (p *Postgres) CreatePreservationAlert(ctx context.Context, in PreservationAlertInput) (string, error) {
	return createPreservationAlert(ctx, p.pool, in)
}
func (p *Postgres) ListTreatmentTasks(ctx context.Context, offset, limit int, projectID string, status domain.TreatmentTaskStatus) (Page, error) {
	return listTreatmentTasks(ctx, p.pool, offset, limit, projectID, status)
}
func (p *Postgres) DuePreservationAlerts(ctx context.Context, before time.Time, limit int) ([]PreservationAlertInput, error) {
	return duePreservationAlerts(ctx, p.pool, before, limit)
}
func (p *Postgres) WriteAudit(ctx context.Context, in AuditInput) error {
	return writeAudit(ctx, p.pool, in)
}

type transaction struct{ tx pgx.Tx }

func (t *transaction) InTx(_ context.Context, _ func(Repository) error) error {
	return errors.New("nested transaction")
}
func (t *transaction) Close() error { return nil }
func (t *transaction) CreateConservationProject(ctx context.Context, p *domain.ConservationProject) error {
	return createConservationProject(ctx, t.tx, p)
}
func (t *transaction) GetConservationProject(ctx context.Context, id string) (domain.ConservationProject, error) {
	return getConservationProject(ctx, t.tx, id)
}
func (t *transaction) AdvanceConservationProject(ctx context.Context, id string, s domain.ConservationProjectStatus, v int64) error {
	return advanceConservationProject(ctx, t.tx, id, s, v)
}
func (t *transaction) CreateManuscript(ctx context.Context, in ManuscriptInput) (string, error) {
	return createManuscript(ctx, t.tx, in)
}
func (t *transaction) CreateTreatmentTask(ctx context.Context, in TreatmentTaskInput) (domain.TreatmentTask, error) {
	return createTreatmentTask(ctx, t.tx, in)
}
func (t *transaction) GetTreatmentTask(ctx context.Context, id string) (domain.TreatmentTask, error) {
	return getTreatmentTask(ctx, t.tx, id)
}
func (t *transaction) MoveTreatmentTask(ctx context.Context, id string, s domain.TreatmentTaskStatus, v int64, now time.Time) error {
	return moveTreatmentTask(ctx, t.tx, id, s, v, now)
}
func (t *transaction) RecordCustodyTransfer(ctx context.Context, in CustodyTransferInput) error {
	return recordCustodyTransfer(ctx, t.tx, in)
}
func (t *transaction) CreateTreatmentBatch(ctx context.Context, in TreatmentBatchInput) (string, error) {
	return createTreatmentBatch(ctx, t.tx, in)
}
func (t *transaction) AttachTreatmentTasks(ctx context.Context, id string, ids []string) error {
	return attachTreatmentTasks(ctx, t.tx, id, ids)
}
func (t *transaction) CreateConditionObservation(ctx context.Context, in ConditionObservationInput) (string, error) {
	return createConditionObservation(ctx, t.tx, in)
}
func (t *transaction) ReviewConditionObservationRecord(ctx context.Context, id string, accepted bool, v int64, now time.Time) error {
	return reviewConditionObservationRecord(ctx, t.tx, id, accepted, v, now)
}
func (t *transaction) CreatePreservationAlert(ctx context.Context, in PreservationAlertInput) (string, error) {
	return createPreservationAlert(ctx, t.tx, in)
}
func (t *transaction) ListTreatmentTasks(ctx context.Context, offset, limit int, projectID string, status domain.TreatmentTaskStatus) (Page, error) {
	return listTreatmentTasks(ctx, t.tx, offset, limit, projectID, status)
}
func (t *transaction) DuePreservationAlerts(ctx context.Context, before time.Time, limit int) ([]PreservationAlertInput, error) {
	return duePreservationAlerts(ctx, t.tx, before, limit)
}
func (t *transaction) WriteAudit(ctx context.Context, in AuditInput) error {
	return writeAudit(ctx, t.tx, in)
}

type sqler interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func createConservationProject(ctx context.Context, q sqler, project *domain.ConservationProject) error {
	_, err := q.Exec(ctx, `INSERT INTO conservation_projects(id,code,name,status,timezone,starts_at,ends_at,version,created_by) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, project.ID, project.Code, project.Name, project.Status, project.Timezone, project.StartsAt, project.EndsAt, project.Version, project.CreatedBy)
	return wrapWrite(err)
}

func getConservationProject(ctx context.Context, q sqler, id string) (domain.ConservationProject, error) {
	var p domain.ConservationProject
	err := q.QueryRow(ctx, `SELECT id,code,name,status,timezone,starts_at,ends_at,version,created_by FROM conservation_projects WHERE id=$1`, id).Scan(&p.ID, &p.Code, &p.Name, &p.Status, &p.Timezone, &p.StartsAt, &p.EndsAt, &p.Version, &p.CreatedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ConservationProject{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.ConservationProject{}, fmt.Errorf("get project: %w", err)
	}
	return p, nil
}

func advanceConservationProject(ctx context.Context, q sqler, id string, status domain.ConservationProjectStatus, version int64) error {
	result, err := q.Exec(ctx, `UPDATE conservation_projects SET status=$1,version=version+1 WHERE id=$2 AND version=$3`, status, id, version)
	if err != nil {
		return fmt.Errorf("advance project: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func createManuscript(ctx context.Context, q sqler, in ManuscriptInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO manuscripts(id,project_id,code,room_label,required_tasks) VALUES ($1,$2,$3,$4,$5)`, id, in.ProjectID, in.Code, in.RoomLabel, in.RequiredTasks)
	return wrapID(err, id)
}

func createTreatmentTask(ctx context.Context, q sqler, in TreatmentTaskInput) (domain.TreatmentTask, error) {
	s := domain.TreatmentTask{ID: uuid.NewString(), ProjectID: in.ProjectID, ManuscriptID: in.ManuscriptID, TaskCode: in.TaskCode, Status: domain.TreatmentTaskQueued, ExpiresAt: in.ExpiresAt, Version: 1}
	_, err := q.Exec(ctx, `INSERT INTO treatment_tasks(id,project_id,manuscript_id,task_code,status,expires_at,version) VALUES ($1,$2,$3,$4,$5,$6,$7)`, s.ID, s.ProjectID, s.ManuscriptID, s.TaskCode, s.Status, s.ExpiresAt, s.Version)
	return wrapTreatmentTask(err, s)
}

func getTreatmentTask(ctx context.Context, q sqler, id string) (domain.TreatmentTask, error) {
	var s domain.TreatmentTask
	err := q.QueryRow(ctx, `SELECT id,project_id,manuscript_id,task_code,status,completed_at,accepted_at,expires_at,version FROM treatment_tasks WHERE id=$1`, id).Scan(&s.ID, &s.ProjectID, &s.ManuscriptID, &s.TaskCode, &s.Status, &s.CompletedAt, &s.AcceptedAt, &s.ExpiresAt, &s.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.TreatmentTask{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.TreatmentTask{}, fmt.Errorf("get task: %w", err)
	}
	return s, nil
}

func moveTreatmentTask(ctx context.Context, q sqler, id string, status domain.TreatmentTaskStatus, version int64, now time.Time) error {
	if status == domain.TreatmentTaskCompleted {
		result, err := q.Exec(ctx, `WITH eligible_manuscript AS (
			SELECT id FROM manuscripts WHERE id=(SELECT manuscript_id FROM treatment_tasks WHERE id=$3) AND completed_tasks < required_tasks FOR UPDATE
		), updated AS (
			UPDATE treatment_tasks SET status=$1,version=version+1,completed_at=$2 WHERE id=$3 AND version=$4 AND EXISTS (SELECT 1 FROM eligible_manuscript) RETURNING manuscript_id
		)
		UPDATE manuscripts SET completed_tasks=completed_tasks+1 WHERE id IN (SELECT manuscript_id FROM updated)`, status, now, id, version)
		if err != nil {
			return fmt.Errorf("complete task: %w", err)
		}
		if result.RowsAffected() != 1 {
			return domain.ErrConflict
		}
		return nil
	}
	result, err := q.Exec(ctx, `UPDATE treatment_tasks SET status=$1,version=version+1,completed_at=CASE WHEN $1='completed' THEN $2 ELSE completed_at END,accepted_at=CASE WHEN $1='accepted' THEN $2 ELSE accepted_at END WHERE id=$3 AND version=$4`, status, now, id, version)
	if err != nil {
		return fmt.Errorf("move task: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func recordCustodyTransfer(ctx context.Context, q sqler, in CustodyTransferInput) error {
	_, err := q.Exec(ctx, `INSERT INTO custody_events(id,treatment_task_id,from_conservator,to_conservator,location,recorded_at,note) VALUES ($1,$2,$3,$4,$5,$6,$7)`, uuid.NewString(), in.TreatmentTaskID, in.From, in.To, in.Location, in.RecordedAt, in.Note)
	return wrapWrite(err)
}

func createTreatmentBatch(ctx context.Context, q sqler, in TreatmentBatchInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO treatment_batches(id,code,status,method,capacity) VALUES ($1,$2,'queued',$3,$4)`, id, in.Code, in.Method, in.Capacity)
	return wrapID(err, id)
}

func attachTreatmentTasks(ctx context.Context, q sqler, projectBatchID string, taskIDs []string) error {
	for _, taskID := range taskIDs {
		if _, err := q.Exec(ctx, `INSERT INTO treatment_batch_items(treatment_batch_id,treatment_task_id) VALUES ($1,$2)`, projectBatchID, taskID); err != nil {
			return wrapWrite(err)
		}
		result, err := q.Exec(ctx, `UPDATE treatment_tasks SET status='in_progress',version=version+1 WHERE id=$1 AND status='accepted' AND expires_at >= now()`, taskID)
		if err != nil {
			return wrapWrite(err)
		}
		if result.RowsAffected() != 1 {
			return fmt.Errorf("task %s is not eligible for manuscript-round execution: %w", taskID, domain.ErrInvalidTransition)
		}
	}
	return nil
}

func createConditionObservation(ctx context.Context, q sqler, in ConditionObservationInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO condition_observations(id,treatment_task_id,treatment_batch_id,recorded_by,status,risk_score,scale,alert_threshold,observed_at) VALUES ($1,$2,$3,$4,'pending',$5,$6,$7,$8)`, id, in.TreatmentTaskID, in.TreatmentBatchID, in.RecorderID, in.RiskScore, in.Scale, in.AlertThreshold, in.ObservedAt)
	return wrapID(err, id)
}

func reviewConditionObservationRecord(ctx context.Context, q sqler, id string, accepted bool, version int64, now time.Time) error {
	status := domain.ConditionObservationVerified
	if !accepted {
		status = domain.ConditionObservationRejected
	}
	result, err := q.Exec(ctx, `UPDATE condition_observations SET status=$1,reviewed_at=$2,version=version+1 WHERE id=$3 AND status='pending' AND version=$4`, status, now, id, version)
	if err != nil {
		return fmt.Errorf("review condition_record: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func createPreservationAlert(ctx context.Context, q sqler, in PreservationAlertInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO preservation_alerts(id,treatment_task_id,kind,status,reason,due_at) VALUES ($1,$2,$3,'open',$4,$5)`, id, in.TreatmentTaskID, in.Kind, in.Reason, in.DueAt)
	return wrapID(err, id)
}

func listTreatmentTasks(ctx context.Context, q sqler, offset, limit int, projectID string, status domain.TreatmentTaskStatus) (Page, error) {
	page := Page{Offset: offset, Limit: limit, Items: make([]domain.TreatmentTask, 0)}
	args := []any{limit, offset}
	where := "WHERE TRUE"
	if projectID != "" {
		args = append(args, projectID)
		where += fmt.Sprintf(" AND project_id=$%d", len(args))
	}
	if status != "" {
		args = append(args, status)
		where += fmt.Sprintf(" AND status=$%d", len(args))
	}
	query := fmt.Sprintf(`SELECT id,project_id,manuscript_id,task_code,status,completed_at,accepted_at,expires_at,version FROM treatment_tasks %s ORDER BY created_at DESC LIMIT $1 OFFSET $2`, where)
	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return Page{}, fmt.Errorf("list treatment_tasks: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var s domain.TreatmentTask
		if err := rows.Scan(&s.ID, &s.ProjectID, &s.ManuscriptID, &s.TaskCode, &s.Status, &s.CompletedAt, &s.AcceptedAt, &s.ExpiresAt, &s.Version); err != nil {
			return Page{}, fmt.Errorf("scan task: %w", err)
		}
		page.Items = append(page.Items, s)
	}
	if err := rows.Err(); err != nil {
		return Page{}, fmt.Errorf("list task rows: %w", err)
	}
	countWhere := "WHERE TRUE"
	countArgs := make([]any, 0, len(args)-2)
	if projectID != "" {
		countArgs = append(countArgs, projectID)
		countWhere += fmt.Sprintf(" AND project_id=$%d", len(countArgs))
	}
	if status != "" {
		countArgs = append(countArgs, status)
		countWhere += fmt.Sprintf(" AND status=$%d", len(countArgs))
	}
	countQuery := fmt.Sprintf("SELECT count(*) FROM treatment_tasks %s", countWhere)
	if err := q.QueryRow(ctx, countQuery, countArgs...).Scan(&page.Total); err != nil {
		return Page{}, fmt.Errorf("count treatment_tasks: %w", err)
	}
	return page, nil
}

func duePreservationAlerts(ctx context.Context, q sqler, before time.Time, limit int) ([]PreservationAlertInput, error) {
	rows, err := q.Query(ctx, `SELECT treatment_task_id,kind,reason,due_at FROM preservation_alerts WHERE status IN ('open','in_progress') AND due_at <= $1 ORDER BY due_at LIMIT $2`, before, limit)
	if err != nil {
		return nil, fmt.Errorf("due preservation_alerts: %w", err)
	}
	defer rows.Close()
	out := make([]PreservationAlertInput, 0)
	for rows.Next() {
		var item PreservationAlertInput
		if err := rows.Scan(&item.TreatmentTaskID, &item.Kind, &item.Reason, &item.DueAt); err != nil {
			return nil, fmt.Errorf("scan safety_alert: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func writeAudit(ctx context.Context, q sqler, in AuditInput) error {
	detail := in.Detail
	if len(detail) == 0 {
		detail = []byte(`{}`)
	}
	if !json.Valid(detail) {
		return fmt.Errorf("invalid audit detail: %w", domain.ErrConflict)
	}
	_, err := q.Exec(ctx, `INSERT INTO audit_events(id,request_id,conservator_id,object_type,object_id,action,outcome,detail) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, uuid.NewString(), in.RequestID, in.ConservatorID, in.ObjectType, in.ObjectID, in.Action, in.Outcome, detail)
	return wrapWrite(err)
}

func wrapWrite(err error) error {
	if err == nil {
		return nil
	}
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "22003", "22P02", "23502", "23503", "23505", "23514":
			return fmt.Errorf("repository write: %w: %w", err, domain.ErrConflict)
		}
	}
	return fmt.Errorf("repository write: %w", err)
}
func wrapID(err error, id string) (string, error) {
	if err != nil {
		return "", wrapWrite(err)
	}
	return id, nil
}
func wrapTreatmentTask(err error, s domain.TreatmentTask) (domain.TreatmentTask, error) {
	if err != nil {
		return domain.TreatmentTask{}, wrapWrite(err)
	}
	return s, nil
}
