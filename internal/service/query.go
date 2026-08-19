package service

import (
	"context"

	"manuscript-conservation/internal/domain"
	"manuscript-conservation/internal/pagination"
)

func (s *Service) SearchTreatmentTasks(ctx context.Context, query pagination.Query, projectID string, status domain.TreatmentTaskStatus) (pagination.Page[domain.TreatmentTask], error) {
	query = pagination.Normalize(query.Offset, query.Limit)
	page, err := s.repo.ListTreatmentTasks(ctx, query.Offset, query.Limit, projectID, status)
	if err != nil {
		return pagination.Page[domain.TreatmentTask]{}, err
	}
	return pagination.From(page.Items, page.Total, query), nil
}
