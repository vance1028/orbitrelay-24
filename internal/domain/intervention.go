package domain

import (
	"fmt"
	"strings"
	"time"
)

type TelemetryAlertStatus string

const (
	TelemetryAlertOpen       TelemetryAlertStatus = "open"
	TelemetryAlertInProgress TelemetryAlertStatus = "in_progress"
	TelemetryAlertClosed     TelemetryAlertStatus = "closed"
)

type TelemetryAlert struct {
	ID             string
	TelemetryJobID string
	Kind           string
	Status         TelemetryAlertStatus
	Reason         string
	DueAt          time.Time
	ClosedAt       *time.Time
}

func (d TelemetryAlert) Validate(now time.Time) error {
	if d.TelemetryJobID == "" || strings.TrimSpace(d.Kind) == "" || strings.TrimSpace(d.Reason) == "" {
		return fmt.Errorf("safety_alert fields are required: %w", ErrConflict)
	}
	switch d.Kind {
	case "reassess", "repeat_satellite", "safety_adjustment", "close_record":
	default:
		return fmt.Errorf("safety_alert kind is invalid: %w", ErrConflict)
	}
	if d.DueAt.Before(now.Add(-24 * time.Hour)) {
		return fmt.Errorf("safety_alert due time is too old: %w", ErrConflict)
	}
	if d.Status == TelemetryAlertClosed && d.ClosedAt == nil {
		return fmt.Errorf("closed safety_alert needs closed_at: %w", ErrConflict)
	}
	return nil
}

func (d TelemetryAlert) IsDue(now time.Time) bool {
	return d.Status != TelemetryAlertClosed && !d.DueAt.After(now)
}
