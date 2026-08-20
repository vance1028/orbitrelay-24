package service

import (
	"errors"
	"testing"
	"time"

	"satlink-command-center/internal/domain"
	"satlink-command-center/internal/repository"
)

func TestAuthorizeRequiresRepositoryAndPermission(t *testing.T) {
	svc := New(nil)
	if err := svc.Authorize(t.Context(), "ground_station_operator", "complete"); err == nil {
		t.Fatal("authorization succeeded without repository")
	}
}

func TestOpenTelemetryAlertRejectsOldDueTime(t *testing.T) {
	svc := New(nil).WithClock(func() time.Time { return time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC) })
	_, err := svc.OpenTelemetryAlert(t.Context(), RequestMeta{}, repository.TelemetryAlertInput{TelemetryJobID: "s1", Kind: "reassess", Reason: "bad", DueAt: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestValidateBulkForSatelliteRejectsMixedSatellites(t *testing.T) {
	svc := New(nil).WithClock(time.Now)
	requests := []domain.TelemetryJobRequest{{MissionID: "p", SatelliteID: "s1", TaskCode: "S-1", ExpiresAt: time.Now().Add(time.Hour)}, {MissionID: "p", SatelliteID: "s2", TaskCode: "S-2", ExpiresAt: time.Now().Add(time.Hour)}}
	if err := svc.ValidateBulkForSatellite(requests, "s1"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}
