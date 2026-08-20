package service

import (
	"context"
	"fmt"
	"time"

	"satlink-command-center/internal/domain"
)

type Summary struct {
	Mission  domain.Mission
	Progress domain.MissionProgress
	Counts   any
}

func (s *Service) MissionSummary(ctx context.Context, missionID string) (Summary, error) {
	mission, err := s.repo.GetMission(ctx, missionID)
	if err != nil {
		return Summary{}, err
	}
	progress, err := s.MissionProgress(ctx, missionID)
	if err != nil {
		return Summary{}, fmt.Errorf("summary progress: %w", err)
	}
	return Summary{Mission: mission, Progress: progress, Counts: progress}, nil
}

func (s *Service) ExpiringTelemetryJobs(ctx context.Context, beforeUnix int64, limit int) ([]domain.TelemetryJob, error) {
	repo, ok := s.repo.(interface {
		ExpiringTelemetryJobs(context.Context, time.Time, int) ([]domain.TelemetryJob, error)
	})
	if !ok {
		return nil, fmt.Errorf("task query repository unavailable")
	}
	return repo.ExpiringTelemetryJobs(ctx, time.Unix(beforeUnix, 0).UTC(), limit)
}
