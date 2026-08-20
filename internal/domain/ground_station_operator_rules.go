package domain

import "fmt"

func CanAssign(ground_station_operator GroundStationOperator, assignment Assignment) error {
	if err := ground_station_operator.Validate(); err != nil {
		return err
	}
	if assignment.GroundStationOperatorID != ground_station_operator.ID {
		return fmt.Errorf("assignment ground_station_operator mismatch: %w", ErrConflict)
	}
	if ground_station_operator.Role != RoleSatelliteOperator && ground_station_operator.Role != RoleSafetySupervisor {
		return fmt.Errorf("ground_station_operator cannot receive a satellite satellite assignment: %w", ErrConflict)
	}
	return assignment.Validate()
}

func CanReview(ground_station_operator GroundStationOperator, telemetry_reading TelemetryReadingStatus) error {
	if !ground_station_operator.Has(PermissionTelemetryReadingReview) {
		return fmt.Errorf("ground_station_operator cannot review telemetry_readings: %w", ErrConflict)
	}
	if telemetry_reading != TelemetryReadingPending {
		return fmt.Errorf("telemetry_reading is already reviewed: %w", ErrConflict)
	}
	return nil
}
