package service

import (
	"context"

	"satlink-command-center/internal/domain"
	"satlink-command-center/internal/pagination"
)

func (s *Service) SearchTelemetryJobs(ctx context.Context, query pagination.Query, missionID string, status domain.TelemetryJobStatus) (pagination.Page[domain.TelemetryJob], error) {
	query = pagination.Normalize(query.Offset, query.Limit)
	page, err := s.repo.ListTelemetryJobs(ctx, query.Offset, query.Limit, missionID, status)
	if err != nil {
		return pagination.Page[domain.TelemetryJob]{}, err
	}
	return pagination.From(page.Items, page.Total, query), nil
}
