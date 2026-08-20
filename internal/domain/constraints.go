package domain

import (
	"fmt"
	"time"
)

type ConstraintSet struct {
	MaxTelemetryJobsPerCommandWindow int
	MinimumRemainingTTL              time.Duration
	RequireLinkHandoffChain          bool
}

func (c ConstraintSet) Validate() error {
	if c.MaxTelemetryJobsPerCommandWindow < 1 {
		return fmt.Errorf("max telemetry_jobs per command_window must be positive: %w", ErrConflict)
	}
	if c.MinimumRemainingTTL < 0 {
		return fmt.Errorf("minimum ttl cannot be negative: %w", ErrConflict)
	}
	return nil
}

func (c ConstraintSet) AllowsTelemetryJob(task TelemetryJob, now time.Time) bool {
	if task.Status != TelemetryJobAccepted {
		return false
	}
	return task.ExpiresAt.Sub(now) >= c.MinimumRemainingTTL
}

func SameMission(telemetry_jobs []TelemetryJob) bool {
	if len(telemetry_jobs) < 2 {
		return true
	}
	mission := telemetry_jobs[0].MissionID
	for _, task := range telemetry_jobs[1:] {
		if task.MissionID != mission {
			return false
		}
	}
	return true
}
