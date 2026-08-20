package repository

import (
	"context"
	"fmt"
	"time"

	"satlink-command-center/internal/domain"
)

func (p *Postgres) OpenTelemetryAlertCount(ctx context.Context, missionID string) (int, error) {
	var count int
	if err := p.pool.QueryRow(ctx, `SELECT count(*) FROM telemetry_alerts d JOIN telemetry_jobs s ON s.id=d.telemetry_job_id WHERE s.mission_id=$1 AND d.status IN ('open','in_progress')`, missionID).Scan(&count); err != nil {
		return 0, fmt.Errorf("open safety_alert count: %w", err)
	}
	return count, nil
}

func (p *Postgres) ComplianceReport(ctx context.Context, missionID string, now time.Time) (domain.ComplianceReport, error) {
	progress, err := p.MissionProgress(ctx, missionID)
	if err != nil {
		return domain.ComplianceReport{}, err
	}
	expiring, err := p.ExpiringTelemetryJobsForMission(ctx, missionID, now.Add(48*time.Hour), 100)
	if err != nil {
		return domain.ComplianceReport{}, err
	}
	count, err := p.OpenTelemetryAlertCount(ctx, missionID)
	if err != nil {
		return domain.ComplianceReport{}, err
	}
	return domain.ComplianceReport{MissionID: missionID, GeneratedAt: now.UTC(), Progress: progress, Expiring: expiring, OpenTelemetryAlerts: count}, nil
}
