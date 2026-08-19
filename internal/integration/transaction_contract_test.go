package integration

import (
	"testing"

	"github.com/google/uuid"
	"manuscript-conservation/internal/domain"
	"manuscript-conservation/internal/repository"
	"manuscript-conservation/internal/service"
)

func TestConservatorCreationRollsBackWhenAuditWriteFails(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	svc := service.New(repository.NewPostgres(pool))
	missingConservator := uuid.NewString()
	_, err := svc.RegisterConservator(ctx, service.RequestMeta{RequestID: "rollback", ConservatorID: &missingConservator}, "Rollback Conservator", domain.RoleSafetySupervisor)
	if err == nil {
		t.Fatal("conservator creation succeeded despite rejected audit event")
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM conservators WHERE name='Rollback Conservator'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("conservator survived audit rollback: %d", count)
	}
}

func TestTreatmentBatchTransitionRollsBackWhenAuditWriteFails(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	repo := repository.NewPostgres(pool)
	projectBatchID, err := repo.CreateTreatmentBatch(ctx, repository.TreatmentBatchInput{Code: "ROLLBACK-ROUND", Method: "daily-manuscript", Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	missingConservator := uuid.NewString()
	err = service.New(repo).StartTreatmentBatch(ctx, service.RequestMeta{RequestID: "rollback", ConservatorID: &missingConservator}, projectBatchID, 1)
	if err == nil {
		t.Fatal("projectBatch transition succeeded despite rejected audit event")
	}
	var status string
	var version int64
	if err := pool.QueryRow(ctx, `SELECT status,version FROM treatment_batches WHERE id=$1`, projectBatchID).Scan(&status, &version); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.TreatmentBatchQueued) || version != 1 {
		t.Fatalf("projectBatch survived audit rollback: status=%s version=%d", status, version)
	}
}
