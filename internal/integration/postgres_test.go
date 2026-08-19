package integration

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"manuscript-conservation/internal/db"
	"manuscript-conservation/internal/domain"
	"manuscript-conservation/internal/repository"
	"manuscript-conservation/internal/service"
)

func openDatabase(t *testing.T) (*db.Pool, context.Context) {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL is required for PostgreSQL integration tests")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, url, 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx, pool); err != nil {
		pool.Close()
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `TRUNCATE TABLE audit_events, preservation_alerts, condition_observations, treatment_batch_items, treatment_batches, custody_events, treatment_tasks, manuscripts, conservation_projects, conservators, idempotency_keys CASCADE`); err != nil {
		pool.Close()
		t.Fatal(err)
	}
	return pool, ctx
}

func insertConservator(t *testing.T, ctx context.Context, pool *db.Pool, role string) string {
	t.Helper()
	id := uuid.NewString()
	if _, err := pool.Exec(ctx, `INSERT INTO conservators(id,name,role) VALUES ($1,$2,$3)`, id, "Test Conservator", role); err != nil {
		t.Fatal(err)
	}
	return id
}

func createWorkflow(t *testing.T, ctx context.Context, svc *service.Service, conservator string) (service.CreateConservationProjectResponse, domain.TreatmentTask) {
	t.Helper()
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	svc.WithClock(func() time.Time { return now })
	project, err := svc.CreateConservationProject(ctx, service.RequestMeta{RequestID: "req-create"}, service.CreateConservationProjectRequest{
		Code: "PLAN-001", Name: "North river survey", Timezone: "Asia/Shanghai", StartsAt: now, EndsAt: now.Add(24 * time.Hour), CreatedBy: conservator,
		Manuscripts: []repository.ManuscriptInput{{Code: "N-01", RoomLabel: "A-101", RequiredTasks: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.ScheduleConservationProject(ctx, service.RequestMeta{RequestID: "req-schedule"}, project.ConservationProject.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.ActivateConservationProject(ctx, service.RequestMeta{RequestID: "req-collect"}, project.ConservationProject.ID, 2); err != nil {
		t.Fatal(err)
	}
	task, err := svc.CreateTreatmentTask(ctx, service.RequestMeta{RequestID: "req-task"}, repository.TreatmentTaskInput{ProjectID: project.ConservationProject.ID, ManuscriptID: project.ManuscriptIDs[0], TaskCode: "S-001", ExpiresAt: now.Add(12 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.CompleteTreatmentTask(ctx, service.RequestMeta{RequestID: "req-collect-task"}, task.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.CustodyTransferTreatmentTask(ctx, service.RequestMeta{RequestID: "req-custody_transfer"}, repository.CustodyTransferInput{TreatmentTaskID: task.ID, To: conservator, Location: "A-101", RecordedAt: now}, 2); err != nil {
		t.Fatal(err)
	}
	if err := svc.AcceptTreatmentTask(ctx, service.RequestMeta{RequestID: "req-receive"}, repository.CustodyTransferInput{TreatmentTaskID: task.ID, To: conservator, Location: "Manuscript bay", RecordedAt: now}, 3); err != nil {
		t.Fatal(err)
	}
	page, err := svc.ListTreatmentTasks(ctx, 0, 10, project.ConservationProject.ID, domain.TreatmentTaskAccepted)
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("task listing = %+v, %v", page, err)
	}
	return project, page.Items[0]
}

func TestTreatmentTaskWorkflowPersistsAcrossOperations(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	conservator := insertConservator(t, ctx, pool, "manuscript_conservator")
	svc := service.New(repository.NewPostgres(pool))
	project, task := createWorkflow(t, ctx, svc, conservator)
	if project.ConservationProject.Status != domain.ConservationProjectDraft {
		t.Fatalf("created project status = %s", project.ConservationProject.Status)
	}
	if task.Status != domain.TreatmentTaskAccepted {
		t.Fatalf("task status = %s", task.Status)
	}
	if task.Version != 4 {
		t.Fatalf("task version = %d", task.Version)
	}
	var auditCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE object_id=$1`, task.ID).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount != 4 {
		t.Fatalf("audit count = %d, want 4", auditCount)
	}
}

func TestConservationProjectCreationRollsBackWhenASecondManuscriptViolatesConstraint(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	conservator := insertConservator(t, ctx, pool, "safety_supervisor")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	_, err := svc.CreateConservationProject(ctx, service.RequestMeta{RequestID: "req-rollback"}, service.CreateConservationProjectRequest{
		Code: "PLAN-ROLLBACK", Name: "Rollback test", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: conservator,
		Manuscripts: []repository.ManuscriptInput{{Code: "GOOD", RoomLabel: "A", RequiredTasks: 1}, {Code: "BAD", RoomLabel: "B", RequiredTasks: 0}},
	})
	if err == nil {
		t.Fatal("invalid second manuscript was accepted")
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM conservation_projects WHERE code='PLAN-ROLLBACK'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("project survived rollback: %d", count)
	}
}

func TestConcurrentTreatmentTaskTransitionAllowsOnlyOneVersionWinner(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	conservator := insertConservator(t, ctx, pool, "manuscript_conservator")
	svc := service.New(repository.NewPostgres(pool))
	repo := repository.NewPostgres(pool)
	project, task := createWorkflow(t, ctx, svc, conservator)
	_ = project
	// The workflow leaves the task at received/version 4. Two workers race to start testing.
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- repo.MoveTreatmentTask(ctx, task.ID, domain.TreatmentTaskInProgress, 4, time.Now().UTC())
		}()
	}
	wg.Wait()
	close(results)
	var success, conflict int
	for err := range results {
		if err == nil {
			success++
		} else if errors.Is(err, domain.ErrConflict) {
			conflict++
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatalf("success=%d conflict=%d", success, conflict)
	}
}

func TestMigrationAndStateSurviveDatabaseReopen(t *testing.T) {
	pool, ctx := openDatabase(t)
	conservator := insertConservator(t, ctx, pool, "manuscript_conservator")
	svc := service.New(repository.NewPostgres(pool))
	_, task := createWorkflow(t, ctx, svc, conservator)
	pool.Close()
	url := os.Getenv("DATABASE_URL")
	reopened, err := db.Open(ctx, url, 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	loaded, err := repository.NewPostgres(reopened).GetTreatmentTask(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.TaskCode != "S-001" || loaded.Status != domain.TreatmentTaskAccepted {
		t.Fatalf("reopened task = %+v", loaded)
	}
}
