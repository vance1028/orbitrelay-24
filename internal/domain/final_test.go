package domain

import (
	"errors"
	"testing"
	"time"
)

func TestSearchDescendingSortAndPagination(t *testing.T) {
	items := []TelemetryJob{{ID: "a", TaskCode: "A", Status: TelemetryJobAccepted}, {ID: "c", TaskCode: "C", Status: TelemetryJobAccepted}, {ID: "b", TaskCode: "B", Status: TelemetryJobAccepted}}
	got := SearchTelemetryJobs(items, SearchRequest{Sort: SortCode, Desc: true, Limit: 2})
	if len(got) != 2 || got[0].ID != "c" || got[1].ID != "b" {
		t.Fatalf("got=%+v", got)
	}
}

func TestSameMissionRequiresAllTelemetryJobsToMatch(t *testing.T) {
	if !SameMission([]TelemetryJob{{MissionID: "p"}, {MissionID: "p"}}) {
		t.Fatal("same cases rejected")
	}
	if SameMission([]TelemetryJob{{MissionID: "p"}, {MissionID: "q"}}) {
		t.Fatal("different cases accepted")
	}
}

func TestTelemetryAlertRejectsTooOldDueDate(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	d := TelemetryAlert{TelemetryJobID: "s", Kind: "reassess", Status: TelemetryAlertOpen, Reason: "bad", DueAt: now.Add(-25 * time.Hour)}
	if err := d.Validate(now); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestCommandWindowRejectsBlankTelemetryJobID(t *testing.T) {
	b := CommandWindow{Code: "B", Method: "m", Capacity: 2}
	if _, err := b.AddTelemetryJobs([]string{""}); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestUTCWindowRejectsLocalTime(t *testing.T) {
	start := time.Date(2026, 8, 18, 9, 0, 0, 0, time.Local)
	end := start.Add(time.Hour)
	if err := ValidateUTCWindow(start, end); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestMissionSummaryContainsStableFields(t *testing.T) {
	p := Mission{ID: "p", Code: "P-1", Status: MissionDraft, Version: 3}
	summary := p.Summary()
	if summary["id"] != "p" || summary["version"] != int64(3) {
		t.Fatalf("summary=%+v", summary)
	}
}
