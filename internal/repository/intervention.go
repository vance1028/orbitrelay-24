package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"satlink-command-center/internal/domain"
)

func (p *Postgres) CloseTelemetryAlert(ctx context.Context, id string, now time.Time) error {
	return closeTelemetryAlert(ctx, p.pool, id, now)
}
func (t *transaction) CloseTelemetryAlert(ctx context.Context, id string, now time.Time) error {
	return closeTelemetryAlert(ctx, t.tx, id, now)
}

func (p *Postgres) GetTelemetryAlert(ctx context.Context, id string) (domain.TelemetryAlert, error) {
	var d domain.TelemetryAlert
	err := p.pool.QueryRow(ctx, `SELECT id,telemetry_job_id,kind,status,reason,due_at,closed_at FROM telemetry_alerts WHERE id=$1`, id).Scan(&d.ID, &d.TelemetryJobID, &d.Kind, &d.Status, &d.Reason, &d.DueAt, &d.ClosedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.TelemetryAlert{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.TelemetryAlert{}, fmt.Errorf("get safety_alert: %w", err)
	}
	return d, nil
}

func closeTelemetryAlert(ctx context.Context, q sqler, id string, now time.Time) error {
	result, err := q.Exec(ctx, `UPDATE telemetry_alerts SET status='closed',closed_at=$1 WHERE id=$2 AND status IN ('open','in_progress')`, now, id)
	if err != nil {
		return fmt.Errorf("close safety_alert: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func (p *Postgres) MarkTelemetryAlertInProgress(ctx context.Context, id string) error {
	return markTelemetryAlertInProgress(ctx, p.pool, id)
}

func (t *transaction) MarkTelemetryAlertInProgress(ctx context.Context, id string) error {
	return markTelemetryAlertInProgress(ctx, t.tx, id)
}

func markTelemetryAlertInProgress(ctx context.Context, q sqler, id string) error {
	result, err := q.Exec(ctx, `UPDATE telemetry_alerts SET status='in_progress' WHERE id=$1 AND status='open'`, id)
	if err != nil {
		return fmt.Errorf("mark safety_alert in progress: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}
