package domain

import (
	"errors"
	"testing"
)

func TestCommandWindowAddsTelemetryJobsWithoutSharingSlice(t *testing.T) {
	b := CommandWindow{Code: "B-1", Method: "water-ph", Capacity: 3, TelemetryJobs: []string{"s1"}}
	updated, err := b.AddTelemetryJobs([]string{"s2"})
	if err != nil {
		t.Fatal(err)
	}
	updated.TelemetryJobs[0] = "changed"
	if b.TelemetryJobs[0] != "s1" {
		t.Fatal("command_window input slice was polluted")
	}
	if len(updated.TelemetryJobs) != 2 {
		t.Fatalf("telemetry_jobs = %v", updated.TelemetryJobs)
	}
}

func TestCommandWindowRejectsDuplicateAndCapacityOverflow(t *testing.T) {
	b := CommandWindow{Code: "B-1", Method: "water-ph", Capacity: 2, TelemetryJobs: []string{"s1"}}
	if _, err := b.AddTelemetryJobs([]string{"s1"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate error = %v", err)
	}
	if _, err := b.AddTelemetryJobs([]string{"s2", "s3"}); !errors.Is(err, ErrCapacityExceeded) {
		t.Fatalf("capacity error = %v", err)
	}
}

func TestCommandWindowValidation(t *testing.T) {
	if err := (CommandWindow{Code: "B", Method: "m", Capacity: 1}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (CommandWindow{Code: "B", Method: "m", Capacity: 0}).Validate(); !errors.Is(err, ErrConflict) {
		t.Fatalf("invalid capacity error = %v", err)
	}
}
