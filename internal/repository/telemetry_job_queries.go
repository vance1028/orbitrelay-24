package repository

import (
	"context"
	"fmt"
	"time"

	"satlink-command-center/internal/domain"
)

type TelemetryJobCounts struct {
	Queued     int
	Completed  int
	Transit    int
	Accepted   int
	InProgress int
	Verified   int
	Rejected   int
	Archived   int
}

func (p *Postgres) TelemetryJobCounts(ctx context.Context, missionID string) (TelemetryJobCounts, error) {
	var counts TelemetryJobCounts
	err := p.pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status='queued'),count(*) FILTER (WHERE status='completed'),count(*) FILTER (WHERE status='link_handoff_pending'),count(*) FILTER (WHERE status='accepted'),count(*) FILTER (WHERE status='in_progress'),count(*) FILTER (WHERE status='verified'),count(*) FILTER (WHERE status='rejected'),count(*) FILTER (WHERE status='archived') FROM telemetry_jobs WHERE mission_id=$1`, missionID).Scan(&counts.Queued, &counts.Completed, &counts.Transit, &counts.Accepted, &counts.InProgress, &counts.Verified, &counts.Rejected, &counts.Archived)
	if err != nil {
		return TelemetryJobCounts{}, fmt.Errorf("task counts: %w", err)
	}
	return counts, nil
}

func (p *Postgres) ExpiringTelemetryJobs(ctx context.Context, before time.Time, limit int) ([]domain.TelemetryJob, error) {
	return p.expiringTelemetryJobs(ctx, "", before, limit)
}

func (p *Postgres) ExpiringTelemetryJobsForMission(ctx context.Context, missionID string, before time.Time, limit int) ([]domain.TelemetryJob, error) {
	return p.expiringTelemetryJobs(ctx, missionID, before, limit)
}

func (p *Postgres) expiringTelemetryJobs(ctx context.Context, missionID string, before time.Time, limit int) ([]domain.TelemetryJob, error) {
	if limit < 1 || limit > 1000 {
		limit = 100
	}
	query := `SELECT id,mission_id,satellite_id,task_code,status,completed_at,accepted_at,expires_at,version FROM telemetry_jobs WHERE status NOT IN ('verified','archived') AND expires_at <= $1`
	args := []any{before, limit}
	if missionID != "" {
		query += " AND mission_id=$3"
		args = append(args, missionID)
	}
	query += " ORDER BY expires_at LIMIT $2"
	rows, err := p.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("expiring telemetry_jobs: %w", err)
	}
	defer rows.Close()
	items := make([]domain.TelemetryJob, 0)
	for rows.Next() {
		var task domain.TelemetryJob
		if err := rows.Scan(&task.ID, &task.MissionID, &task.SatelliteID, &task.TaskCode, &task.Status, &task.CompletedAt, &task.AcceptedAt, &task.ExpiresAt, &task.Version); err != nil {
			return nil, fmt.Errorf("scan expiring task: %w", err)
		}
		items = append(items, task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read expiring telemetry_jobs: %w", err)
	}
	return items, nil
}
