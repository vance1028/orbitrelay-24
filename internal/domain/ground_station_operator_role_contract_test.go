package domain

import "testing"

func TestTelemetryReadingRecordingRequiresTelemetryOperatorRole(t *testing.T) {
	tests := []struct {
		role    GroundStationOperatorRole
		allowed bool
	}{
		{role: RoleSatelliteOperator, allowed: false},
		{role: RoleQualityReviewer, allowed: false},
		{role: RoleTelemetryOperator, allowed: true},
		{role: RoleSafetySupervisor, allowed: true},
	}
	for _, test := range tests {
		ground_station_operator := GroundStationOperator{ID: "ground_station_operator", Name: "GroundStationOperator", Role: test.role}
		if actual := ground_station_operator.CanRecordTelemetryReading(); actual != test.allowed {
			t.Fatalf("role=%s allowed=%v", test.role, actual)
		}
	}
}
