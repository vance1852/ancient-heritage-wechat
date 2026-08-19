package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"manuscript-conservation/internal/repository"
)

type cancellationRepository struct {
	repository.Repository
}

func (cancellationRepository) DuePreservationAlerts(ctx context.Context, _ time.Time, _ int) ([]repository.PreservationAlertInput, error) {
	return nil, ctx.Err()
}

func (cancellationRepository) DuePreservationAlertsDetached(context.Context, time.Time, int) ([]repository.PreservationAlertInput, error) {
	return nil, nil
}

func TestDuePreservationAlertQueryPreservesCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := New(cancellationRepository{}).DuePreservationAlerts(ctx, time.Now().UTC(), 10)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error=%v", err)
	}
}
