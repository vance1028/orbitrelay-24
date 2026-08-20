package domain

type Permission string

const (
	PermissionMissionWrite           Permission = "mission:write"
	PermissionTelemetryJobComplete   Permission = "satellite_task:complete"
	PermissionTelemetryReadingRecord Permission = "telemetry_reading:record"
	PermissionTelemetryReadingReview Permission = "telemetry_reading:review"
	PermissionTelemetryAlertClose    Permission = "safety_alert:close"
)

func (o GroundStationOperator) Permissions() []Permission {
	switch o.Role {
	case RoleSatelliteOperator:
		return []Permission{PermissionTelemetryJobComplete}
	case RoleTelemetryOperator:
		return []Permission{PermissionTelemetryReadingRecord}
	case RoleQualityReviewer:
		return []Permission{PermissionTelemetryReadingReview}
	case RoleSafetySupervisor:
		return []Permission{PermissionMissionWrite, PermissionTelemetryJobComplete, PermissionTelemetryReadingRecord, PermissionTelemetryReadingReview, PermissionTelemetryAlertClose}
	default:
		return nil
	}
}

func (o GroundStationOperator) Has(permission Permission) bool {
	for _, item := range o.Permissions() {
		if item == permission {
			return true
		}
	}
	return false
}
