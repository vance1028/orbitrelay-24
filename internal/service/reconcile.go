package service

import (
	"context"
	"fmt"
	"time"

	"satlink-command-center/internal/domain"
	"satlink-command-center/internal/repository"
)

func (s *Service) MarkExpiredTelemetryJobs(ctx context.Context, now time.Time, limit int) (repository.ReconcileResult, error) {
	repo, ok := s.repo.(interface {
		MarkExpiredTelemetryJobs(context.Context, time.Time, int) (repository.ReconcileResult, error)
	})
	if !ok {
		return repository.ReconcileResult{}, fmt.Errorf("reconcile repository unavailable")
	}
	return repo.MarkExpiredTelemetryJobs(ctx, now, limit)
}

func (s *Service) SearchTelemetryJobsAdvanced(ctx context.Context, request domain.SearchRequest) (repository.Page, error) {
	repo, ok := s.repo.(interface {
		SearchTelemetryJobs(context.Context, domain.SearchRequest) (repository.Page, error)
	})
	if !ok {
		return repository.Page{}, fmt.Errorf("search repository unavailable")
	}
	return repo.SearchTelemetryJobs(ctx, request)
}
