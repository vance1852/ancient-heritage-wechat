package service

import (
	"context"
	"errors"
	"testing"

	"manuscript-conservation/internal/domain"
	"manuscript-conservation/internal/repository"
)

type conservatorTransactionRepository struct {
	repository.Repository
	conservators map[string]domain.Conservator
	auditErr     error
}

func (r *conservatorTransactionRepository) InTx(ctx context.Context, fn func(repository.Repository) error) error {
	pending := make(map[string]domain.Conservator, len(r.conservators))
	for id, conservator := range r.conservators {
		pending[id] = conservator
	}
	tx := &conservatorTransactionRepository{conservators: pending, auditErr: r.auditErr}
	if err := fn(tx); err != nil {
		return err
	}
	r.conservators = pending
	return nil
}

func (r *conservatorTransactionRepository) CreateConservatorOutsideTransaction(_ context.Context, conservator domain.Conservator) error {
	r.conservators[conservator.ID] = conservator
	return nil
}

func (r *conservatorTransactionRepository) CreateConservator(_ context.Context, conservator domain.Conservator) error {
	r.conservators[conservator.ID] = conservator
	return nil
}

func (r *conservatorTransactionRepository) WriteAudit(context.Context, repository.AuditInput) error {
	return r.auditErr
}

func TestConservatorRegistrationRollsBackWhenAuditFails(t *testing.T) {
	repo := &conservatorTransactionRepository{conservators: map[string]domain.Conservator{}, auditErr: errors.New("audit rejected")}
	_, err := New(repo).RegisterConservator(t.Context(), RequestMeta{RequestID: "conservator-create"}, "Rollback Conservator", domain.RoleSafetySupervisor)
	if err == nil {
		t.Fatal("conservator registration succeeded despite audit failure")
	}
	if len(repo.conservators) != 0 {
		t.Fatalf("persisted conservators=%d", len(repo.conservators))
	}
}
