package repository

import (
	"context"
	"fmt"
	"time"

	"manuscript-conservation/internal/domain"
)

type CustodyTransferRecord struct {
	ID              string
	TreatmentTaskID string
	From            *string
	To              string
	Location        string
	RecordedAt      time.Time
	Note            string
}

func (p *Postgres) ListCustodyTransfer(ctx context.Context, taskID string) ([]CustodyTransferRecord, error) {
	rows, err := p.pool.Query(ctx, `SELECT id,treatment_task_id,from_conservator,to_conservator,location,recorded_at,note FROM custody_events WHERE treatment_task_id=$1 ORDER BY recorded_at,id`, taskID)
	if err != nil {
		return nil, fmt.Errorf("list custody_transfer: %w", err)
	}
	defer rows.Close()
	items := make([]CustodyTransferRecord, 0)
	for rows.Next() {
		var item CustodyTransferRecord
		if err := rows.Scan(&item.ID, &item.TreatmentTaskID, &item.From, &item.To, &item.Location, &item.RecordedAt, &item.Note); err != nil {
			return nil, fmt.Errorf("scan custody_transfer: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func ValidateCustodyTransferSequence(items []CustodyTransferRecord) error {
	for i := 1; i < len(items); i++ {
		if items[i].RecordedAt.Before(items[i-1].RecordedAt) {
			return fmt.Errorf("custody_transfer sequence is not chronological: %w", domain.ErrConflict)
		}
		if items[i].From == nil || *items[i].From != items[i-1].To {
			return fmt.Errorf("custody_transfer chain has a broken custody_transfer: %w", domain.ErrConflict)
		}
	}
	return nil
}
