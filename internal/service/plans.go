package service

import (
	"context"
	"fmt"

	"satlink-command-center/internal/domain"
	"satlink-command-center/internal/repository"
)

func (s *Service) ListMissions(ctx context.Context, filter repository.MissionFilter) ([]domain.Mission, int, error) {
	repo, ok := s.repo.(interface {
		ListMissions(context.Context, repository.MissionFilter) ([]domain.Mission, int, error)
	})
	if !ok {
		return nil, 0, fmt.Errorf("mission query repository unavailable")
	}
	items, total, err := repo.ListMissions(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return append([]domain.Mission(nil), items...), total, nil
}

func (s *Service) ListMissionSatellites(ctx context.Context, missionID string) ([]domain.Satellite, error) {
	repo, ok := s.repo.(interface {
		ListMissionSatellites(context.Context, string) ([]domain.Satellite, error)
	})
	if !ok {
		return nil, fmt.Errorf("satellite query repository unavailable")
	}
	items, err := repo.ListMissionSatellites(ctx, missionID)
	if err != nil {
		return nil, err
	}
	return append([]domain.Satellite(nil), items...), nil
}
