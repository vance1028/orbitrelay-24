package domain

import "testing"

func TestStatusCountsIncludesOnlyObservedStatuses(t *testing.T) {
	counts := StatusCounts([]TelemetryJob{{Status: TelemetryJobAccepted}, {Status: TelemetryJobAccepted}, {Status: TelemetryJobRejected}})
	if counts[TelemetryJobAccepted] != 2 || counts[TelemetryJobRejected] != 1 || counts[TelemetryJobVerified] != 0 {
		t.Fatalf("counts=%v", counts)
	}
}

func TestMissionProgressCompleteRequiresNoRejectedTelemetryJobs(t *testing.T) {
	progress := MissionProgress{Required: 2, Completed: 2}
	if !progress.Complete() {
		t.Fatal("complete progress rejected")
	}
	progress.Rejected = 1
	if progress.Complete() {
		t.Fatal("rejected progress marked complete")
	}
}

func TestGroundStationOperatorCanAction(t *testing.T) {
	ground_station_operator := GroundStationOperator{ID: "o", Name: "Supervisor", Role: RoleSafetySupervisor}
	if !ground_station_operator.Can("archive") || !ground_station_operator.Can("review_telemetry_reading") {
		t.Fatal("safety_supervisor permissions missing")
	}
	field := GroundStationOperator{ID: "f", Name: "Field", Role: RoleSatelliteOperator}
	if field.Can("archive") {
		t.Fatal("satellite_operator can archive")
	}
}
