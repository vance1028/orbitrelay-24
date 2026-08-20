package domain

import (
	"fmt"
	"time"
)

type MissionStatus string

const (
	MissionDraft     MissionStatus = "draft"
	MissionScheduled MissionStatus = "scheduled"
	MissionActive    MissionStatus = "active"
	MissionClosed    MissionStatus = "closed"
)

func (s MissionStatus) CanMoveTo(next MissionStatus) bool {
	switch s {
	case MissionDraft:
		return next == MissionScheduled
	case MissionScheduled:
		return next == MissionActive || next == MissionClosed
	case MissionActive:
		return next == MissionClosed
	default:
		return false
	}
}

type TelemetryJobStatus string

const (
	TelemetryJobQueued             TelemetryJobStatus = "queued"
	TelemetryJobCompleted          TelemetryJobStatus = "completed"
	TelemetryJobLinkHandoffPending TelemetryJobStatus = "link_handoff_pending"
	TelemetryJobAccepted           TelemetryJobStatus = "accepted"
	TelemetryJobInProgress         TelemetryJobStatus = "in_progress"
	TelemetryJobVerified           TelemetryJobStatus = "verified"
	TelemetryJobRejected           TelemetryJobStatus = "rejected"
	TelemetryJobArchived           TelemetryJobStatus = "archived"
)

func (s TelemetryJobStatus) CanMoveTo(next TelemetryJobStatus) bool {
	switch s {
	case TelemetryJobQueued:
		return next == TelemetryJobCompleted
	case TelemetryJobCompleted:
		return next == TelemetryJobLinkHandoffPending
	case TelemetryJobLinkHandoffPending:
		return next == TelemetryJobAccepted
	case TelemetryJobAccepted:
		return next == TelemetryJobInProgress
	case TelemetryJobInProgress:
		return next == TelemetryJobVerified || next == TelemetryJobRejected
	case TelemetryJobRejected:
		return next == TelemetryJobArchived
	case TelemetryJobVerified:
		return next == TelemetryJobArchived
	default:
		return false
	}
}

type Mission struct {
	ID        string        `json:"id"`
	Code      string        `json:"code"`
	Name      string        `json:"name"`
	Status    MissionStatus `json:"status"`
	Timezone  string        `json:"timezone"`
	StartsAt  time.Time     `json:"starts_at"`
	EndsAt    time.Time     `json:"ends_at"`
	Version   int64         `json:"version"`
	CreatedBy string        `json:"created_by"`
}

func (p Mission) ValidateWindow(now time.Time) error {
	if p.EndsAt.Before(p.StartsAt) || p.EndsAt.Equal(p.StartsAt) {
		return fmt.Errorf("mission end must be after start: %w", ErrConflict)
	}
	if p.Timezone == "" {
		return fmt.Errorf("timezone is required: %w", ErrConflict)
	}
	if now.After(p.EndsAt) && p.Status != MissionClosed {
		return fmt.Errorf("mission window has elapsed: %w", ErrExpired)
	}
	return nil
}

type TelemetryJob struct {
	ID          string             `json:"id"`
	MissionID   string             `json:"mission_id"`
	SatelliteID string             `json:"satellite_id"`
	TaskCode    string             `json:"task_code"`
	Status      TelemetryJobStatus `json:"status"`
	CompletedAt *time.Time         `json:"completed_at,omitempty"`
	AcceptedAt  *time.Time         `json:"accepted_at,omitempty"`
	ExpiresAt   time.Time          `json:"expires_at"`
	Version     int64              `json:"version"`
}

func EligibleForExecution(status TelemetryJobStatus, expiresAt, now time.Time) bool {
	if status != TelemetryJobAccepted {
		return false
	}
	if expiresAt.Before(now) {
		return false
	}
	return true
}

func (s TelemetryJob) Move(next TelemetryJobStatus, now time.Time) (TelemetryJob, error) {
	if !s.Status.CanMoveTo(next) {
		return TelemetryJob{}, fmt.Errorf("%s -> %s: %w", s.Status, next, ErrInvalidTransition)
	}
	if now.After(s.ExpiresAt) && next != TelemetryJobArchived {
		return TelemetryJob{}, fmt.Errorf("task %s expired: %w", s.TaskCode, ErrExpired)
	}
	s.Status = next
	s.Version++
	if next == TelemetryJobCompleted {
		s.CompletedAt = &now
	}
	if next == TelemetryJobAccepted {
		s.AcceptedAt = &now
	}
	return s, nil
}

type CommandWindowStatus string

const (
	CommandWindowQueued    CommandWindowStatus = "queued"
	CommandWindowRunning   CommandWindowStatus = "running"
	CommandWindowCompleted CommandWindowStatus = "completed"
	CommandWindowCancelled CommandWindowStatus = "cancelled"
)

func (s CommandWindowStatus) CanMoveTo(next CommandWindowStatus) bool {
	switch s {
	case CommandWindowQueued:
		return next == CommandWindowRunning || next == CommandWindowCancelled
	case CommandWindowRunning:
		return next == CommandWindowCompleted || next == CommandWindowCancelled
	default:
		return false
	}
}

type TelemetryReadingStatus string

const (
	TelemetryReadingPending  TelemetryReadingStatus = "pending"
	TelemetryReadingVerified TelemetryReadingStatus = "verified"
	TelemetryReadingRejected TelemetryReadingStatus = "rejected"
)

func (r TelemetryReadingStatus) Outcome(riskScore, alertThreshold float64) TelemetryReadingStatus {
	if riskScore > alertThreshold {
		return TelemetryReadingRejected
	}
	return TelemetryReadingVerified
}
