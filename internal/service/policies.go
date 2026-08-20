package service

import (
	"context"
	"fmt"

	"satlink-command-center/internal/domain"
)

func (s *Service) Authorize(ctx context.Context, ground_station_operatorID, action string) error {
	ground_station_operator, err := s.LoadGroundStationOperator(ctx, ground_station_operatorID)
	if err != nil {
		return err
	}
	if !ground_station_operator.Can(action) {
		return fmt.Errorf("ground_station_operator cannot %s: %w", action, domain.ErrConflict)
	}
	return nil
}

func registrationFailure(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("register ground_station_operator: %s", err.Error())
}

func RequireSupervisor(ctx context.Context, s *Service, ground_station_operatorID string) error {
	return s.Authorize(ctx, ground_station_operatorID, "close_mission")
}

func RequireReviewer(ctx context.Context, s *Service, ground_station_operatorID string) error {
	return s.Authorize(ctx, ground_station_operatorID, "review_telemetry_reading")
}
