package service

import (
	"context"
	"fmt"

	"satlink-command-center/internal/domain"
	"satlink-command-center/internal/repository"
)

func (s *Service) CreateTelemetryJobsBulk(ctx context.Context, meta RequestMeta, requests []domain.TelemetryJobRequest) ([]domain.BulkItemResult, error) {
	now := s.now()
	if len(requests) == 0 {
		return nil, fmt.Errorf("at least one task is required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateBulkRequests(requests, now); err != nil {
		return nil, err
	}
	inputs := make([]repository.TelemetryJobInput, len(requests))
	for i, request := range requests {
		inputs[i] = repository.TelemetryJobInput{MissionID: request.MissionID, SatelliteID: request.SatelliteID, TaskCode: request.TaskCode, ExpiresAt: request.ExpiresAt}
	}
	var telemetry_jobs []domain.TelemetryJob
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		for _, input := range inputs {
			placement, ok := tx.(interface {
				ValidateMissionSatellite(context.Context, string, string) error
			})
			if !ok {
				return fmt.Errorf("task placement repository unavailable")
			}
			if err := placement.ValidateMissionSatellite(ctx, input.MissionID, input.SatelliteID); err != nil {
				return err
			}
			task, err := tx.CreateTelemetryJob(ctx, input)
			if err != nil {
				return err
			}
			telemetry_jobs = append(telemetry_jobs, task)
		}
		return tx.WriteAudit(ctx, audit(meta, "task_command_window", requests[0].MissionID, "create_bulk", "success", nil))
	})
	if err != nil {
		return nil, err
	}
	result := make([]domain.BulkItemResult, len(telemetry_jobs))
	for i, task := range telemetry_jobs {
		result[i] = domain.BulkItemResult{Index: i, TaskCode: task.TaskCode, TelemetryJobID: task.ID}
	}
	return result, nil
}

func (s *Service) ValidateBulkForSatellite(requests []domain.TelemetryJobRequest, satelliteID string) error {
	if err := domain.ValidateBulkRequests(requests, s.now()); err != nil {
		return err
	}
	for _, request := range requests {
		if request.SatelliteID != satelliteID {
			return fmt.Errorf("task satellite differs from command_window satellite: %w", domain.ErrConflict)
		}
	}
	return nil
}
