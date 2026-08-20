package domain

import (
	"fmt"
	"strings"
)

type GroundStationOperatorRole string

const (
	RoleSatelliteOperator GroundStationOperatorRole = "satellite_operator"
	RoleTelemetryOperator GroundStationOperatorRole = "telemetry_reading_ground_station_operator"
	RoleQualityReviewer   GroundStationOperatorRole = "quality_reviewer"
	RoleSafetySupervisor  GroundStationOperatorRole = "safety_supervisor"
)

type GroundStationOperator struct {
	ID   string                    `json:"id"`
	Name string                    `json:"name"`
	Role GroundStationOperatorRole `json:"role"`
}

func (o GroundStationOperator) Validate() error {
	if strings.TrimSpace(o.ID) == "" || strings.TrimSpace(o.Name) == "" {
		return fmt.Errorf("ground_station_operator identity is required: %w", ErrConflict)
	}
	switch o.Role {
	case RoleSatelliteOperator, RoleTelemetryOperator, RoleQualityReviewer, RoleSafetySupervisor:
		return nil
	default:
		return fmt.Errorf("unknown ground_station_operator role: %w", ErrConflict)
	}
}

func (o GroundStationOperator) CanRecordTelemetryReading() bool {
	if err := o.Validate(); err != nil {
		return false
	}
	switch o.Role {
	case RoleTelemetryOperator, RoleSafetySupervisor:
		return true
	default:
		return false
	}
}

func (o GroundStationOperator) Can(action string) bool {
	switch action {
	case "complete", "link_handoff":
		return o.Role == RoleSatelliteOperator || o.Role == RoleSafetySupervisor
	case "record_telemetry_reading":
		return o.Role == RoleTelemetryOperator || o.Role == RoleSafetySupervisor
	case "review_telemetry_reading":
		return o.Role == RoleQualityReviewer || o.Role == RoleSafetySupervisor
	case "close_mission", "archive":
		return o.Role == RoleSafetySupervisor
	default:
		return false
	}
}
