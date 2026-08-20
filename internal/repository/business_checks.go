package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"satlink-command-center/internal/domain"
)

func (p *Postgres) ValidateMissionSatellite(ctx context.Context, missionID, satelliteID string) error {
	return validateMissionSatellite(ctx, p.pool, missionID, satelliteID)
}

func (t *transaction) ValidateMissionSatellite(ctx context.Context, missionID, satelliteID string) error {
	return validateMissionSatellite(ctx, t.tx, missionID, satelliteID)
}

func validateMissionSatellite(ctx context.Context, q sqler, missionID, satelliteID string) error {
	var exists bool
	if err := q.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM satellites WHERE id=$1 AND mission_id=$2)`, satelliteID, missionID).Scan(&exists); err != nil {
		return fmt.Errorf("validate mission satellite: %w", err)
	}
	if !exists {
		return fmt.Errorf("satellite does not belong to mission: %w", domain.ErrConflict)
	}
	return nil
}

func (p *Postgres) ValidateTelemetryReadingTarget(ctx context.Context, taskID, command_windowID string) error {
	return validateTelemetryReadingTarget(ctx, p.pool, taskID, command_windowID)
}

func (t *transaction) ValidateTelemetryReadingTarget(ctx context.Context, taskID, command_windowID string) error {
	return validateTelemetryReadingTarget(ctx, t.tx, taskID, command_windowID)
}

func validateTelemetryReadingTarget(ctx context.Context, q sqler, taskID, command_windowID string) error {
	var taskStatus, command_windowStatus string
	err := q.QueryRow(ctx, `SELECT s.status,b.status FROM command_window_items bs JOIN telemetry_jobs s ON s.id=bs.telemetry_job_id JOIN command_windows b ON b.id=bs.command_window_id WHERE bs.telemetry_job_id=$1 AND bs.command_window_id=$2`, taskID, command_windowID).Scan(&taskStatus, &command_windowStatus)
	if err == pgx.ErrNoRows {
		return fmt.Errorf("task is not attached to command_window: %w", domain.ErrConflict)
	}
	if err != nil {
		return fmt.Errorf("validate telemetry_reading target: %w", err)
	}
	if taskStatus != string(domain.TelemetryJobInProgress) || command_windowStatus != string(domain.CommandWindowRunning) {
		return fmt.Errorf("task and satellite round are not ready for an telemetry_reading: %w", domain.ErrInvalidTransition)
	}
	return nil
}

func (p *Postgres) TelemetryReadingTaskID(ctx context.Context, telemetry_readingID string) (string, error) {
	return telemetry_readingTelemetryJobID(ctx, p.pool, telemetry_readingID)
}

func (t *transaction) TelemetryReadingTaskID(ctx context.Context, telemetry_readingID string) (string, error) {
	return telemetry_readingTelemetryJobID(ctx, t.tx, telemetry_readingID)
}

func telemetry_readingTelemetryJobID(ctx context.Context, q sqler, telemetry_readingID string) (string, error) {
	var taskID string
	if err := q.QueryRow(ctx, `SELECT telemetry_job_id FROM telemetry_readings WHERE id=$1`, telemetry_readingID).Scan(&taskID); err == pgx.ErrNoRows {
		return "", domain.ErrNotFound
	} else if err != nil {
		return "", fmt.Errorf("get telemetry_reading task: %w", err)
	}
	return taskID, nil
}
