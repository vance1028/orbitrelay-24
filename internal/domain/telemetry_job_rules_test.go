package domain

import (
	"errors"
	"testing"
	"time"
)

func TestLinkHandoffValidation(t *testing.T) {
	c := LinkHandoff{TelemetryJobID: "s1", To: "ground_station_operator-2", Location: "lab", RecordedAt: time.Now().UTC()}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (LinkHandoff{TelemetryJobID: "s1"}).Validate(); !errors.Is(err, ErrConflict) {
		t.Fatalf("missing link_handoff fields = %v", err)
	}
}

func TestTelemetryJobInProgressRequiresAcceptedAndUnexpired(t *testing.T) {
	now := time.Now().UTC()
	s := TelemetryJob{Status: TelemetryJobAccepted, ExpiresAt: now.Add(time.Hour)}
	if err := s.CanBePerformed(now); err != nil {
		t.Fatal(err)
	}
	s.Status = TelemetryJobCompleted
	if err := s.CanBePerformed(now); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("status error = %v", err)
	}
	s.Status = TelemetryJobAccepted
	if err := s.CanBePerformed(now.Add(2 * time.Hour)); !errors.Is(err, ErrExpired) {
		t.Fatalf("expiry error = %v", err)
	}
}

func TestTelemetryReadingDecisionRejectsNegativeLimit(t *testing.T) {
	status, err := TelemetryReadingDecision(1, 2)
	if err != nil || status != TelemetryReadingVerified {
		t.Fatalf("decision = %s, %v", status, err)
	}
	if _, err := TelemetryReadingDecision(1, -1); !errors.Is(err, ErrConflict) {
		t.Fatalf("negative limit error = %v", err)
	}
}
