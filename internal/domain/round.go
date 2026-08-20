package domain

import (
	"fmt"
	"strings"
)

type CommandWindow struct {
	ID            string
	Code          string
	Status        CommandWindowStatus
	Method        string
	Capacity      int
	TelemetryJobs []string
	Version       int64
}

func (b CommandWindow) Validate() error {
	if strings.TrimSpace(b.Code) == "" || strings.TrimSpace(b.Method) == "" {
		return fmt.Errorf("satellite round code and method are required: %w", ErrConflict)
	}
	if b.Capacity < 1 {
		return fmt.Errorf("satellite round capacity must be positive: %w", ErrConflict)
	}
	if len(b.TelemetryJobs) > b.Capacity {
		return ErrCapacityExceeded
	}
	return nil
}

func (b CommandWindow) AddTelemetryJobs(ids []string) (CommandWindow, error) {
	seen := make(map[string]struct{}, len(b.TelemetryJobs))
	for _, id := range b.TelemetryJobs {
		seen[id] = struct{}{}
	}
	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			return CommandWindow{}, fmt.Errorf("task id is empty: %w", ErrConflict)
		}
		if _, exists := seen[id]; exists {
			return CommandWindow{}, fmt.Errorf("duplicate task in satellite round: %w", ErrConflict)
		}
		seen[id] = struct{}{}
	}
	if len(b.TelemetryJobs)+len(ids) > b.Capacity {
		return CommandWindow{}, ErrCapacityExceeded
	}
	b.TelemetryJobs = append(append([]string(nil), b.TelemetryJobs...), ids...)
	return b, nil
}
