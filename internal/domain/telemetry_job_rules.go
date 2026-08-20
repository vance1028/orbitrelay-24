package domain

import (
	"fmt"
	"strings"
	"time"
)

type LinkHandoff struct {
	TelemetryJobID string
	From           string
	To             string
	Location       string
	RecordedAt     time.Time
}

func (c LinkHandoff) Validate() error {
	if strings.TrimSpace(c.TelemetryJobID) == "" || strings.TrimSpace(c.To) == "" || strings.TrimSpace(c.Location) == "" {
		return fmt.Errorf("link_handoff task, receiver and location are required: %w", ErrConflict)
	}
	if !c.RecordedAt.IsZero() && c.RecordedAt.After(time.Now().UTC().Add(5*time.Minute)) {
		return fmt.Errorf("link_handoff timestamp is in the future: %w", ErrConflict)
	}
	return nil
}

func (s TelemetryJob) CanBePerformed(now time.Time) error {
	if s.Status != TelemetryJobAccepted {
		return fmt.Errorf("task is not accepted: %w", ErrInvalidTransition)
	}
	if now.After(s.ExpiresAt) {
		return ErrExpired
	}
	return nil
}

func (s TelemetryJob) CanBeArchived() bool {
	return s.Status == TelemetryJobVerified || s.Status == TelemetryJobRejected
}

func TelemetryReadingDecision(riskScore, alertThreshold float64) (TelemetryReadingStatus, error) {
	if alertThreshold < 0 {
		return "", fmt.Errorf("alert threshold cannot be negative: %w", ErrConflict)
	}
	if riskScore > alertThreshold {
		return TelemetryReadingRejected, nil
	}
	return TelemetryReadingVerified, nil
}
