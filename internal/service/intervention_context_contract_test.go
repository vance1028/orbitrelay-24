package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"satlink-command-center/internal/repository"
)

type cancellationRepository struct {
	repository.Repository
}

func (cancellationRepository) DueTelemetryAlerts(ctx context.Context, _ time.Time, _ int) ([]repository.TelemetryAlertInput, error) {
	return nil, ctx.Err()
}

func (cancellationRepository) DueTelemetryAlertsDetached(context.Context, time.Time, int) ([]repository.TelemetryAlertInput, error) {
	return nil, nil
}

func TestDueTelemetryAlertQueryPreservesCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := New(cancellationRepository{}).DueTelemetryAlerts(ctx, time.Now().UTC(), 10)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error=%v", err)
	}
}
