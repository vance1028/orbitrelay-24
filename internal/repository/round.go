package repository

import (
	"context"
	"fmt"

	"satlink-command-center/internal/domain"
)

func (p *Postgres) StartCommandWindow(ctx context.Context, id string, version int64) error {
	return changeCommandWindow(ctx, p.pool, id, domain.CommandWindowRunning, version)
}
func (p *Postgres) CompleteCommandWindow(ctx context.Context, id string, version int64) error {
	return changeCommandWindow(ctx, p.pool, id, domain.CommandWindowCompleted, version)
}
func (p *Postgres) CancelCommandWindow(ctx context.Context, id string, version int64) error {
	return changeCommandWindow(ctx, p.pool, id, domain.CommandWindowCancelled, version)
}
func (t *transaction) StartCommandWindow(ctx context.Context, id string, version int64) error {
	return changeCommandWindow(ctx, t.tx, id, domain.CommandWindowRunning, version)
}
func (t *transaction) CompleteCommandWindow(ctx context.Context, id string, version int64) error {
	return changeCommandWindow(ctx, t.tx, id, domain.CommandWindowCompleted, version)
}
func (t *transaction) CancelCommandWindow(ctx context.Context, id string, version int64) error {
	return changeCommandWindow(ctx, t.tx, id, domain.CommandWindowCancelled, version)
}

func changeCommandWindow(ctx context.Context, q sqler, id string, status domain.CommandWindowStatus, version int64) error {
	if status == domain.CommandWindowCancelled {
		var changed int
		err := q.QueryRow(ctx, `WITH changed AS (
			UPDATE command_windows SET status='cancelled',version=version+1,completed_at=now()
			WHERE id=$1 AND version=$2 AND status IN ('queued','running')
			AND NOT EXISTS (SELECT 1 FROM telemetry_readings WHERE command_window_id=$1)
			RETURNING id
		), restored AS (
			UPDATE telemetry_jobs s SET status='accepted',version=version+1
			FROM command_window_items bs, changed
			WHERE bs.command_window_id=changed.id AND s.id=bs.telemetry_job_id AND s.status='in_progress'
			RETURNING s.id
		)
		SELECT count(*) FROM changed`, id, version).Scan(&changed)
		if err != nil {
			return fmt.Errorf("cancel command_window: %w", err)
		}
		if changed != 1 {
			return domain.ErrConflict
		}
		return nil
	}
	allowedFrom := []string{}
	switch status {
	case domain.CommandWindowRunning:
		allowedFrom = []string{string(domain.CommandWindowQueued)}
	case domain.CommandWindowCompleted:
		allowedFrom = []string{string(domain.CommandWindowRunning)}
	default:
		return domain.ErrInvalidTransition
	}
	result, err := q.Exec(ctx, `UPDATE command_windows SET status=$1,version=version+1,started_at=CASE WHEN $1='running' THEN now() ELSE started_at END,completed_at=CASE WHEN $1='completed' THEN now() ELSE completed_at END
		WHERE id=$2 AND version=$3 AND status=ANY($4)
		AND ($1 <> 'completed' OR NOT EXISTS (
			SELECT 1 FROM command_window_items bs
			LEFT JOIN telemetry_readings r ON r.command_window_id=bs.command_window_id AND r.telemetry_job_id=bs.telemetry_job_id
			WHERE bs.command_window_id=$2 AND (r.id IS NULL OR r.status='pending')
		))`, status, id, version, allowedFrom)
	if err != nil {
		return fmt.Errorf("change command_window: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}
