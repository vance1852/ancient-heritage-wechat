package integration

import (
	"errors"
	"testing"
	"time"

	"manuscript-conservation/internal/domain"
	"manuscript-conservation/internal/repository"
	"manuscript-conservation/internal/service"
)

func TestConservationProjectProgressCountsEachManuscriptRequirementOnce(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	conservator := insertConservator(t, ctx, pool, "manuscript_conservator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	project, err := svc.CreateConservationProject(ctx, service.RequestMeta{RequestID: "progress"}, service.CreateConservationProjectRequest{
		Code: "PROGRESS", Name: "Progress", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: conservator,
		Manuscripts: []repository.ManuscriptInput{{Code: "P-1", RoomLabel: "A", RequiredTasks: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	repo := repository.NewPostgres(pool)
	for _, code := range []string{"P-S1", "P-S2"} {
		if _, err := repo.CreateTreatmentTask(ctx, repository.TreatmentTaskInput{ProjectID: project.ConservationProject.ID, ManuscriptID: project.ManuscriptIDs[0], TaskCode: code, ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	progress, err := repo.ConservationProjectProgress(ctx, project.ConservationProject.ID)
	if err != nil {
		t.Fatal(err)
	}
	if progress.Manuscripts != 1 || progress.Required != 2 {
		t.Fatalf("progress=%+v", progress)
	}
}

func TestComplianceReportContainsOnlyItsConservationProjectTreatmentTasks(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	conservator := insertConservator(t, ctx, pool, "manuscript_conservator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	create := func(code string) service.CreateConservationProjectResponse {
		project, err := svc.CreateConservationProject(ctx, service.RequestMeta{RequestID: code}, service.CreateConservationProjectRequest{
			Code: code, Name: code, Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: conservator,
			Manuscripts: []repository.ManuscriptInput{{Code: code + "-MANUSCRIPT", RoomLabel: "A", RequiredTasks: 1}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return project
	}
	first, second := create("REPORT-A"), create("REPORT-B")
	repo := repository.NewPostgres(pool)
	for _, item := range []struct{ project, manuscript, code string }{{first.ConservationProject.ID, first.ManuscriptIDs[0], "REPORT-S1"}, {second.ConservationProject.ID, second.ManuscriptIDs[0], "REPORT-S2"}} {
		if _, err := repo.CreateTreatmentTask(ctx, repository.TreatmentTaskInput{ProjectID: item.project, ManuscriptID: item.manuscript, TaskCode: item.code, ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	report, err := repo.ComplianceReport(ctx, first.ConservationProject.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Expiring) != 1 || report.Expiring[0].ProjectID != first.ConservationProject.ID {
		t.Fatalf("expiring=%+v", report.Expiring)
	}
}

func TestTreatmentBatchRejectsTreatmentTasksThatAreNotReadyForInProgress(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	conservator := insertConservator(t, ctx, pool, "manuscript_conservator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	project, err := svc.CreateConservationProject(ctx, service.RequestMeta{RequestID: "projectBatch"}, service.CreateConservationProjectRequest{
		Code: "ROUND-READY", Name: "TreatmentBatch", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: conservator,
		Manuscripts: []repository.ManuscriptInput{{Code: "B-1", RoomLabel: "A", RequiredTasks: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	task, err := svc.CreateTreatmentTask(ctx, service.RequestMeta{RequestID: "task"}, repository.TreatmentTaskInput{ProjectID: project.ConservationProject.ID, ManuscriptID: project.ManuscriptIDs[0], TaskCode: "B-S1", ExpiresAt: now.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.CreateTreatmentBatch(ctx, service.RequestMeta{RequestID: "projectBatch-create"}, repository.TreatmentBatchInput{Code: "B-1", Method: "daily-manuscript", Capacity: 1}, []string{task.ID})
	if !errors.Is(err, domain.ErrInvalidTransition) {
		t.Fatalf("err=%v", err)
	}
	var treatment_batches int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM treatment_batches WHERE code='B-1'`).Scan(&treatment_batches); err != nil {
		t.Fatal(err)
	}
	if treatment_batches != 0 {
		t.Fatalf("partial projectBatch count=%d", treatment_batches)
	}
}

func TestTreatmentBatchAndAssignmentRejectSkippedStates(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	repo := repository.NewPostgres(pool)
	projectBatchID, err := repo.CreateTreatmentBatch(ctx, repository.TreatmentBatchInput{Code: "STATE-B", Method: "daily-manuscript", Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.CompleteTreatmentBatch(ctx, projectBatchID, 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("projectBatch err=%v", err)
	}
	conservator := insertConservator(t, ctx, pool, "manuscript_conservator")
	svc := service.New(repo)
	now := time.Now().UTC()
	project, err := svc.CreateConservationProject(ctx, service.RequestMeta{RequestID: "assignment"}, service.CreateConservationProjectRequest{
		Code: "ASSIGN-STATE", Name: "Assignment", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: conservator,
		Manuscripts: []repository.ManuscriptInput{{Code: "A-1", RoomLabel: "A", RequiredTasks: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	assignment := repository.NewAssignment(project.ConservationProject.ID, project.ManuscriptIDs[0], conservator, now, now.Add(time.Hour))
	if err := repo.CreateAssignment(ctx, assignment); err != nil {
		t.Fatal(err)
	}
	if err := repo.AdvanceAssignment(ctx, assignment.ID, "completed", 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("assignment err=%v", err)
	}
}

func TestTreatmentTaskRejectsManuscriptFromAnotherConservationProject(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	conservator := insertConservator(t, ctx, pool, "manuscript_conservator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	create := func(code string) service.CreateConservationProjectResponse {
		project, err := svc.CreateConservationProject(ctx, service.RequestMeta{RequestID: code}, service.CreateConservationProjectRequest{
			Code: code, Name: code, Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: conservator,
			Manuscripts: []repository.ManuscriptInput{{Code: code + "-MANUSCRIPT", RoomLabel: "A", RequiredTasks: 1}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return project
	}
	first := create("MANUSCRIPT-PLAN-A")
	second := create("MANUSCRIPT-PLAN-B")
	_, err := svc.CreateTreatmentTask(ctx, service.RequestMeta{RequestID: "mismatch"}, repository.TreatmentTaskInput{
		ProjectID: first.ConservationProject.ID, ManuscriptID: second.ManuscriptIDs[0], TaskCode: "MISMATCH-01", ExpiresAt: now.Add(time.Hour),
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM treatment_tasks WHERE task_code='MISMATCH-01'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("mismatched task persisted: %d", count)
	}
}

func TestExpiredTreatmentTaskReconciliationWritesAudit(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	conservator := insertConservator(t, ctx, pool, "manuscript_conservator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	project, err := svc.CreateConservationProject(ctx, service.RequestMeta{RequestID: "expiry-project"}, service.CreateConservationProjectRequest{
		Code: "EXPIRY-PLAN", Name: "Expiry", Timezone: "UTC", StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), CreatedBy: conservator,
		Manuscripts: []repository.ManuscriptInput{{Code: "EXPIRY-MANUSCRIPT", RoomLabel: "A", RequiredTasks: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var taskID string
	if err := pool.QueryRow(ctx, `INSERT INTO treatment_tasks(id,project_id,manuscript_id,task_code,status,expires_at,version) VALUES (gen_random_uuid(),$1,$2,'EXPIRED-01','queued',$3,1) RETURNING id`, project.ConservationProject.ID, project.ManuscriptIDs[0], now.Add(-time.Minute)).Scan(&taskID); err != nil {
		t.Fatal(err)
	}
	result, err := svc.MarkExpiredTreatmentTasks(ctx, now, 10)
	if err != nil {
		t.Fatal(err)
	}
	if result.Marked != 1 || result.Failed != 0 {
		t.Fatalf("result=%+v", result)
	}
	var status string
	var audits int
	if err := pool.QueryRow(ctx, `SELECT status FROM treatment_tasks WHERE id=$1`, taskID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE object_id=$1 AND action='expire'`, taskID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.TreatmentTaskRejected) || audits != 1 {
		t.Fatalf("status=%s audits=%d", status, audits)
	}
}
