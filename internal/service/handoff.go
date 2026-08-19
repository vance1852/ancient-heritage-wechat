package service

import (
	"context"
	"fmt"

	"manuscript-conservation/internal/domain"
	"manuscript-conservation/internal/repository"
)

func (s *Service) VerifyCustodyTransfer(ctx context.Context, taskID string) ([]repository.CustodyTransferRecord, error) {
	repo, ok := s.repo.(interface {
		ListCustodyTransfer(context.Context, string) ([]repository.CustodyTransferRecord, error)
	})
	if !ok {
		return nil, fmt.Errorf("custody_transfer repository unavailable")
	}
	items, err := repo.ListCustodyTransfer(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if err := repository.ValidateCustodyTransferSequence(items); err != nil {
		return nil, err
	}
	return append([]repository.CustodyTransferRecord(nil), items...), nil
}

func (s *Service) CustodyTransferChecked(ctx context.Context, meta RequestMeta, in repository.CustodyTransferInput, version int64) error {
	if in.RecordedAt.IsZero() {
		in.RecordedAt = s.now()
	}
	custody_transfer := domain.CustodyTransfer{TreatmentTaskID: in.TreatmentTaskID, To: in.To, Location: in.Location, RecordedAt: in.RecordedAt}
	if err := custody_transfer.Validate(); err != nil {
		return err
	}
	return s.CustodyTransferTreatmentTask(ctx, meta, in, version)
}

func (s *Service) AcceptChecked(ctx context.Context, meta RequestMeta, in repository.CustodyTransferInput, version int64) error {
	if in.RecordedAt.IsZero() {
		in.RecordedAt = s.now()
	}
	custody_transfer := domain.CustodyTransfer{TreatmentTaskID: in.TreatmentTaskID, To: in.To, Location: in.Location, RecordedAt: in.RecordedAt}
	if err := custody_transfer.Validate(); err != nil {
		return err
	}
	return s.AcceptTreatmentTask(ctx, meta, in, version)
}
