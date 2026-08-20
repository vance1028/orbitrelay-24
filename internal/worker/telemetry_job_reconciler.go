package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"satlink-command-center/internal/domain"
)

type TelemetryJobExpiryRepository interface {
	ExpiringTelemetryJobs(context.Context, time.Time, int) ([]domain.TelemetryJob, error)
}

type TelemetryJobExpiryReconciler struct {
	repo    TelemetryJobExpiryRepository
	log     *slog.Logger
	metrics *Metrics
}

func NewTelemetryJobExpiryReconciler(repo TelemetryJobExpiryRepository, logger *slog.Logger, metrics *Metrics) *TelemetryJobExpiryReconciler {
	if logger == nil {
		logger = slog.Default()
	}
	if metrics == nil {
		metrics = &Metrics{}
	}
	return &TelemetryJobExpiryReconciler{repo: repo, log: logger, metrics: metrics}
}

func (r *TelemetryJobExpiryReconciler) Reconcile(ctx context.Context, now time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if r.repo == nil {
		return fmt.Errorf("task expiry repository is nil")
	}
	r.metrics.RecordRun()
	items, err := r.repo.ExpiringTelemetryJobs(ctx, now, 100)
	if err != nil {
		r.metrics.RecordFailure()
		return err
	}
	r.metrics.RecordDue(len(items))
	for _, item := range items {
		r.log.Warn("task is near expiry", "telemetry_job_id", item.ID, "task_code", item.TaskCode, "expires_at", item.ExpiresAt)
	}
	return nil
}
