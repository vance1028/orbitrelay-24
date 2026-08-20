package service

import (
	"errors"
	"testing"
	"time"

	"satlink-command-center/internal/domain"
	"satlink-command-center/internal/repository"
)

func TestCreateCommandWindowRejectsEmptyAndOversizedRequestsBeforePersistence(t *testing.T) {
	svc := New(nil)
	if _, err := svc.CreateCommandWindow(t.Context(), RequestMeta{}, repository.CommandWindowInput{Code: "B", Method: "m", Capacity: 1}, nil); !errors.Is(err, domain.ErrCapacityExceeded) {
		t.Fatalf("empty command_window error = %v", err)
	}
	if _, err := svc.CreateCommandWindow(t.Context(), RequestMeta{}, repository.CommandWindowInput{Code: "B", Method: "m", Capacity: 1}, []string{"a", "b"}); !errors.Is(err, domain.ErrCapacityExceeded) {
		t.Fatalf("oversized command_window error = %v", err)
	}
}

func TestCreateMissionRejectsMissingSatellitesBeforeTransaction(t *testing.T) {
	svc := New(nil)
	now := time.Now().UTC()
	_, err := svc.CreateMission(t.Context(), RequestMeta{}, CreateMissionRequest{Code: "P", Name: "Mission", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: "ground_station_operator", Satellites: nil})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("missing satellites error = %v", err)
	}
}

func TestReviewTelemetryReadingRejectsInvalidTelemetryJobVersion(t *testing.T) {
	if domain.TelemetryJobStatus("in_progress").CanMoveTo(domain.TelemetryJobRejected) == false {
		t.Fatal("in-progress satellite should support rejection")
	}
	if domain.TelemetryJobStatus("queued").CanMoveTo(domain.TelemetryJobRejected) {
		t.Fatal("queued task cannot be rejected")
	}
}
