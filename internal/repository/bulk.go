package repository

import (
	"context"
	"fmt"

	"satlink-command-center/internal/domain"
)

func (p *Postgres) CreateTelemetryJobsBulk(ctx context.Context, inputs []TelemetryJobInput) ([]domain.TelemetryJob, error) {
	var telemetry_jobs []domain.TelemetryJob
	err := p.InTx(ctx, func(tx Repository) error {
		for _, input := range inputs {
			task, err := tx.CreateTelemetryJob(ctx, input)
			if err != nil {
				return fmt.Errorf("create task %s: %w", input.TaskCode, err)
			}
			telemetry_jobs = append(telemetry_jobs, task)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return append([]domain.TelemetryJob(nil), telemetry_jobs...), nil
}

func ValidateBulkCapacity(inputs []TelemetryJobInput, capacity int) error {
	if capacity < 1 || len(inputs) > capacity {
		return domain.ErrCapacityExceeded
	}
	return nil
}
