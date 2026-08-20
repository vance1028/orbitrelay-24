package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"satlink-command-center/internal/db"
	"satlink-command-center/internal/domain"
)

type Postgres struct {
	pool *db.Pool
}

func NewPostgres(pool *db.Pool) *Postgres { return &Postgres{pool: pool} }

func (p *Postgres) InTx(ctx context.Context, fn func(Repository) error) error {
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	if err := fn(&transaction{tx: tx}); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

func (p *Postgres) Close() error { p.pool.Close(); return nil }

func (p *Postgres) CreateMission(ctx context.Context, mission *domain.Mission) error {
	return createMission(ctx, p.pool, mission)
}

func (p *Postgres) GetMission(ctx context.Context, id string) (domain.Mission, error) {
	return getMission(ctx, p.pool, id)
}

func (p *Postgres) AdvanceMission(ctx context.Context, id string, status domain.MissionStatus, version int64) error {
	return advanceMission(ctx, p.pool, id, status, version)
}

func (p *Postgres) CreateSatellite(ctx context.Context, in SatelliteInput) (string, error) {
	return createSatellite(ctx, p.pool, in)
}
func (p *Postgres) CreateTelemetryJob(ctx context.Context, in TelemetryJobInput) (domain.TelemetryJob, error) {
	return createTelemetryJob(ctx, p.pool, in)
}
func (p *Postgres) GetTelemetryJob(ctx context.Context, id string) (domain.TelemetryJob, error) {
	return getTelemetryJob(ctx, p.pool, id)
}
func (p *Postgres) MoveTelemetryJob(ctx context.Context, id string, status domain.TelemetryJobStatus, version int64, now time.Time) error {
	return moveTelemetryJob(ctx, p.pool, id, status, version, now)
}
func (p *Postgres) RecordLinkHandoff(ctx context.Context, in LinkHandoffInput) error {
	return recordLinkHandoff(ctx, p.pool, in)
}
func (p *Postgres) CreateCommandWindow(ctx context.Context, in CommandWindowInput) (string, error) {
	return createCommandWindow(ctx, p.pool, in)
}
func (p *Postgres) AttachTelemetryJobs(ctx context.Context, command_windowID string, taskIDs []string) error {
	return attachTelemetryJobs(ctx, p.pool, command_windowID, taskIDs)
}
func (p *Postgres) CreateTelemetryReading(ctx context.Context, in TelemetryReadingInput) (string, error) {
	return createTelemetryReading(ctx, p.pool, in)
}
func (p *Postgres) ReviewTelemetryReadingRecord(ctx context.Context, id string, accepted bool, version int64, now time.Time) error {
	return reviewTelemetryReadingRecord(ctx, p.pool, id, accepted, version, now)
}
func (p *Postgres) CreateTelemetryAlert(ctx context.Context, in TelemetryAlertInput) (string, error) {
	return createTelemetryAlert(ctx, p.pool, in)
}
func (p *Postgres) ListTelemetryJobs(ctx context.Context, offset, limit int, missionID string, status domain.TelemetryJobStatus) (Page, error) {
	return listTelemetryJobs(ctx, p.pool, offset, limit, missionID, status)
}
func (p *Postgres) DueTelemetryAlerts(ctx context.Context, before time.Time, limit int) ([]TelemetryAlertInput, error) {
	return dueTelemetryAlerts(ctx, p.pool, before, limit)
}
func (p *Postgres) WriteAudit(ctx context.Context, in AuditInput) error {
	return writeAudit(ctx, p.pool, in)
}

type transaction struct{ tx pgx.Tx }

func (t *transaction) InTx(_ context.Context, _ func(Repository) error) error {
	return errors.New("nested transaction")
}
func (t *transaction) Close() error { return nil }
func (t *transaction) CreateMission(ctx context.Context, p *domain.Mission) error {
	return createMission(ctx, t.tx, p)
}
func (t *transaction) GetMission(ctx context.Context, id string) (domain.Mission, error) {
	return getMission(ctx, t.tx, id)
}
func (t *transaction) AdvanceMission(ctx context.Context, id string, s domain.MissionStatus, v int64) error {
	return advanceMission(ctx, t.tx, id, s, v)
}
func (t *transaction) CreateSatellite(ctx context.Context, in SatelliteInput) (string, error) {
	return createSatellite(ctx, t.tx, in)
}
func (t *transaction) CreateTelemetryJob(ctx context.Context, in TelemetryJobInput) (domain.TelemetryJob, error) {
	return createTelemetryJob(ctx, t.tx, in)
}
func (t *transaction) GetTelemetryJob(ctx context.Context, id string) (domain.TelemetryJob, error) {
	return getTelemetryJob(ctx, t.tx, id)
}
func (t *transaction) MoveTelemetryJob(ctx context.Context, id string, s domain.TelemetryJobStatus, v int64, now time.Time) error {
	return moveTelemetryJob(ctx, t.tx, id, s, v, now)
}
func (t *transaction) RecordLinkHandoff(ctx context.Context, in LinkHandoffInput) error {
	return recordLinkHandoff(ctx, t.tx, in)
}
func (t *transaction) CreateCommandWindow(ctx context.Context, in CommandWindowInput) (string, error) {
	return createCommandWindow(ctx, t.tx, in)
}
func (t *transaction) AttachTelemetryJobs(ctx context.Context, id string, ids []string) error {
	return attachTelemetryJobs(ctx, t.tx, id, ids)
}
func (t *transaction) CreateTelemetryReading(ctx context.Context, in TelemetryReadingInput) (string, error) {
	return createTelemetryReading(ctx, t.tx, in)
}
func (t *transaction) ReviewTelemetryReadingRecord(ctx context.Context, id string, accepted bool, v int64, now time.Time) error {
	return reviewTelemetryReadingRecord(ctx, t.tx, id, accepted, v, now)
}
func (t *transaction) CreateTelemetryAlert(ctx context.Context, in TelemetryAlertInput) (string, error) {
	return createTelemetryAlert(ctx, t.tx, in)
}
func (t *transaction) ListTelemetryJobs(ctx context.Context, offset, limit int, missionID string, status domain.TelemetryJobStatus) (Page, error) {
	return listTelemetryJobs(ctx, t.tx, offset, limit, missionID, status)
}
func (t *transaction) DueTelemetryAlerts(ctx context.Context, before time.Time, limit int) ([]TelemetryAlertInput, error) {
	return dueTelemetryAlerts(ctx, t.tx, before, limit)
}
func (t *transaction) WriteAudit(ctx context.Context, in AuditInput) error {
	return writeAudit(ctx, t.tx, in)
}

type sqler interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func createMission(ctx context.Context, q sqler, mission *domain.Mission) error {
	_, err := q.Exec(ctx, `INSERT INTO missions(id,code,name,status,timezone,starts_at,ends_at,version,created_by) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, mission.ID, mission.Code, mission.Name, mission.Status, mission.Timezone, mission.StartsAt, mission.EndsAt, mission.Version, mission.CreatedBy)
	return wrapWrite(err)
}

func getMission(ctx context.Context, q sqler, id string) (domain.Mission, error) {
	var p domain.Mission
	err := q.QueryRow(ctx, `SELECT id,code,name,status,timezone,starts_at,ends_at,version,created_by FROM missions WHERE id=$1`, id).Scan(&p.ID, &p.Code, &p.Name, &p.Status, &p.Timezone, &p.StartsAt, &p.EndsAt, &p.Version, &p.CreatedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Mission{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Mission{}, fmt.Errorf("get mission: %w", err)
	}
	return p, nil
}

func advanceMission(ctx context.Context, q sqler, id string, status domain.MissionStatus, version int64) error {
	result, err := q.Exec(ctx, `UPDATE missions SET status=$1,version=version+1 WHERE id=$2 AND version=$3`, status, id, version)
	if err != nil {
		return fmt.Errorf("advance mission: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func createSatellite(ctx context.Context, q sqler, in SatelliteInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO satellites(id,mission_id,code,ground_station_slot,required_passes) VALUES ($1,$2,$3,$4,$5)`, id, in.MissionID, in.Code, in.GroundStationSlot, in.RequiredPasses)
	return wrapID(err, id)
}

func createTelemetryJob(ctx context.Context, q sqler, in TelemetryJobInput) (domain.TelemetryJob, error) {
	s := domain.TelemetryJob{ID: uuid.NewString(), MissionID: in.MissionID, SatelliteID: in.SatelliteID, TaskCode: in.TaskCode, Status: domain.TelemetryJobQueued, ExpiresAt: in.ExpiresAt, Version: 1}
	_, err := q.Exec(ctx, `INSERT INTO telemetry_jobs(id,mission_id,satellite_id,task_code,status,expires_at,version) VALUES ($1,$2,$3,$4,$5,$6,$7)`, s.ID, s.MissionID, s.SatelliteID, s.TaskCode, s.Status, s.ExpiresAt, s.Version)
	return wrapTelemetryJob(err, s)
}

func getTelemetryJob(ctx context.Context, q sqler, id string) (domain.TelemetryJob, error) {
	var s domain.TelemetryJob
	err := q.QueryRow(ctx, `SELECT id,mission_id,satellite_id,task_code,status,completed_at,accepted_at,expires_at,version FROM telemetry_jobs WHERE id=$1`, id).Scan(&s.ID, &s.MissionID, &s.SatelliteID, &s.TaskCode, &s.Status, &s.CompletedAt, &s.AcceptedAt, &s.ExpiresAt, &s.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.TelemetryJob{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.TelemetryJob{}, fmt.Errorf("get task: %w", err)
	}
	return s, nil
}

func moveTelemetryJob(ctx context.Context, q sqler, id string, status domain.TelemetryJobStatus, version int64, now time.Time) error {
	if status == domain.TelemetryJobCompleted {
		result, err := q.Exec(ctx, `WITH eligible_satellite AS (
			SELECT id FROM satellites WHERE id=(SELECT satellite_id FROM telemetry_jobs WHERE id=$3) AND completed_passes < required_passes FOR UPDATE
		), updated AS (
			UPDATE telemetry_jobs SET status=$1,version=version+1,completed_at=$2 WHERE id=$3 AND version=$4 AND EXISTS (SELECT 1 FROM eligible_satellite) RETURNING satellite_id
		)
		UPDATE satellites SET completed_passes=completed_passes+1 WHERE id IN (SELECT satellite_id FROM updated)`, status, now, id, version)
		if err != nil {
			return fmt.Errorf("complete task: %w", err)
		}
		if result.RowsAffected() != 1 {
			return domain.ErrConflict
		}
		return nil
	}
	result, err := q.Exec(ctx, `UPDATE telemetry_jobs SET status=$1,version=version+1,completed_at=CASE WHEN $1='completed' THEN $2 ELSE completed_at END,accepted_at=CASE WHEN $1='accepted' THEN $2 ELSE accepted_at END WHERE id=$3 AND version=$4`, status, now, id, version)
	if err != nil {
		return fmt.Errorf("move task: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func recordLinkHandoff(ctx context.Context, q sqler, in LinkHandoffInput) error {
	_, err := q.Exec(ctx, `INSERT INTO link_handoff_events(id,telemetry_job_id,from_operator,to_operator,location,recorded_at,note) VALUES ($1,$2,$3,$4,$5,$6,$7)`, uuid.NewString(), in.TelemetryJobID, in.From, in.To, in.Location, in.RecordedAt, in.Note)
	return wrapWrite(err)
}

func createCommandWindow(ctx context.Context, q sqler, in CommandWindowInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO command_windows(id,code,status,method,capacity) VALUES ($1,$2,'queued',$3,$4)`, id, in.Code, in.Method, in.Capacity)
	return wrapID(err, id)
}

func attachTelemetryJobs(ctx context.Context, q sqler, command_windowID string, taskIDs []string) error {
	for _, taskID := range taskIDs {
		if _, err := q.Exec(ctx, `INSERT INTO command_window_items(command_window_id,telemetry_job_id) VALUES ($1,$2)`, command_windowID, taskID); err != nil {
			return wrapWrite(err)
		}
		result, err := q.Exec(ctx, `UPDATE telemetry_jobs SET status='in_progress',version=version+1 WHERE id=$1 AND status='accepted' AND expires_at >= now()`, taskID)
		if err != nil {
			return wrapWrite(err)
		}
		if result.RowsAffected() != 1 {
			return fmt.Errorf("task %s is not eligible for satellite-round execution: %w", taskID, domain.ErrInvalidTransition)
		}
	}
	return nil
}

func createTelemetryReading(ctx context.Context, q sqler, in TelemetryReadingInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO telemetry_readings(id,telemetry_job_id,command_window_id,recorded_by,status,risk_score,scale,alert_threshold,observed_at) VALUES ($1,$2,$3,$4,'pending',$5,$6,$7,$8)`, id, in.TelemetryJobID, in.CommandWindowID, in.RecorderID, in.RiskScore, in.Scale, in.AlertThreshold, in.ObservedAt)
	return wrapID(err, id)
}

func reviewTelemetryReadingRecord(ctx context.Context, q sqler, id string, accepted bool, version int64, now time.Time) error {
	status := domain.TelemetryReadingVerified
	if !accepted {
		status = domain.TelemetryReadingRejected
	}
	result, err := q.Exec(ctx, `UPDATE telemetry_readings SET status=$1,reviewed_at=$2,version=version+1 WHERE id=$3 AND status='pending' AND version=$4`, status, now, id, version)
	if err != nil {
		return fmt.Errorf("review telemetry_reading: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrConflict
	}
	return nil
}

func createTelemetryAlert(ctx context.Context, q sqler, in TelemetryAlertInput) (string, error) {
	id := uuid.NewString()
	_, err := q.Exec(ctx, `INSERT INTO telemetry_alerts(id,telemetry_job_id,kind,status,reason,due_at) VALUES ($1,$2,$3,'open',$4,$5)`, id, in.TelemetryJobID, in.Kind, in.Reason, in.DueAt)
	return wrapID(err, id)
}

func listTelemetryJobs(ctx context.Context, q sqler, offset, limit int, missionID string, status domain.TelemetryJobStatus) (Page, error) {
	page := Page{Offset: offset, Limit: limit, Items: make([]domain.TelemetryJob, 0)}
	args := []any{limit, offset}
	where := "WHERE TRUE"
	if missionID != "" {
		args = append(args, missionID)
		where += fmt.Sprintf(" AND mission_id=$%d", len(args))
	}
	if status != "" {
		args = append(args, status)
		where += fmt.Sprintf(" AND status=$%d", len(args))
	}
	query := fmt.Sprintf(`SELECT id,mission_id,satellite_id,task_code,status,completed_at,accepted_at,expires_at,version FROM telemetry_jobs %s ORDER BY created_at DESC LIMIT $1 OFFSET $2`, where)
	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return Page{}, fmt.Errorf("list telemetry_jobs: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var s domain.TelemetryJob
		if err := rows.Scan(&s.ID, &s.MissionID, &s.SatelliteID, &s.TaskCode, &s.Status, &s.CompletedAt, &s.AcceptedAt, &s.ExpiresAt, &s.Version); err != nil {
			return Page{}, fmt.Errorf("scan task: %w", err)
		}
		page.Items = append(page.Items, s)
	}
	if err := rows.Err(); err != nil {
		return Page{}, fmt.Errorf("list task rows: %w", err)
	}
	countWhere := "WHERE TRUE"
	countArgs := make([]any, 0, len(args)-2)
	if missionID != "" {
		countArgs = append(countArgs, missionID)
		countWhere += fmt.Sprintf(" AND mission_id=$%d", len(countArgs))
	}
	if status != "" {
		countArgs = append(countArgs, status)
		countWhere += fmt.Sprintf(" AND status=$%d", len(countArgs))
	}
	countQuery := fmt.Sprintf("SELECT count(*) FROM telemetry_jobs %s", countWhere)
	if err := q.QueryRow(ctx, countQuery, countArgs...).Scan(&page.Total); err != nil {
		return Page{}, fmt.Errorf("count telemetry_jobs: %w", err)
	}
	return page, nil
}

func dueTelemetryAlerts(ctx context.Context, q sqler, before time.Time, limit int) ([]TelemetryAlertInput, error) {
	rows, err := q.Query(ctx, `SELECT telemetry_job_id,kind,reason,due_at FROM telemetry_alerts WHERE status IN ('open','in_progress') AND due_at <= $1 ORDER BY due_at LIMIT $2`, before, limit)
	if err != nil {
		return nil, fmt.Errorf("due telemetry_alerts: %w", err)
	}
	defer rows.Close()
	out := make([]TelemetryAlertInput, 0)
	for rows.Next() {
		var item TelemetryAlertInput
		if err := rows.Scan(&item.TelemetryJobID, &item.Kind, &item.Reason, &item.DueAt); err != nil {
			return nil, fmt.Errorf("scan safety_alert: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func writeAudit(ctx context.Context, q sqler, in AuditInput) error {
	detail := in.Detail
	if len(detail) == 0 {
		detail = []byte(`{}`)
	}
	if !json.Valid(detail) {
		return fmt.Errorf("invalid audit detail: %w", domain.ErrConflict)
	}
	_, err := q.Exec(ctx, `INSERT INTO audit_events(id,request_id,ground_station_operator_id,object_type,object_id,action,outcome,detail) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, uuid.NewString(), in.RequestID, in.GroundStationOperatorID, in.ObjectType, in.ObjectID, in.Action, in.Outcome, detail)
	return wrapWrite(err)
}

func wrapWrite(err error) error {
	if err == nil {
		return nil
	}
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "22003", "22P02", "23502", "23503", "23505", "23514":
			return fmt.Errorf("repository write: %w: %w", err, domain.ErrConflict)
		}
	}
	return fmt.Errorf("repository write: %w", err)
}
func wrapID(err error, id string) (string, error) {
	if err != nil {
		return "", wrapWrite(err)
	}
	return id, nil
}
func wrapTelemetryJob(err error, s domain.TelemetryJob) (domain.TelemetryJob, error) {
	if err != nil {
		return domain.TelemetryJob{}, wrapWrite(err)
	}
	return s, nil
}
