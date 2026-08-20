package httpapi

import (
	"encoding/json"
	"testing"
	"time"

	"satlink-command-center/internal/repository"
)

func TestRepositoryInputsDecodePublicJSONFields(t *testing.T) {
	observedAt := "2026-08-18T09:00:00Z"

	var task repository.TelemetryJobInput
	decodeContractJSON(t, `{"mission_id":"mission-1","satellite_id":"satellite-1","task_code":"S-1","expires_at":"2026-08-18T10:00:00Z"}`, &task)
	if task.MissionID != "mission-1" || task.SatelliteID != "satellite-1" || task.TaskCode != "S-1" || task.ExpiresAt.IsZero() {
		t.Fatalf("task input = %+v", task)
	}

	var command_window command_windowRequest
	decodeContractJSON(t, `{"code":"ROUND-1","method":"evening-satellite","capacity":2,"telemetry_job_ids":["task-1"]}`, &command_window)
	if command_window.Code != "ROUND-1" || command_window.Method != "evening-satellite" || command_window.Capacity != 2 || len(command_window.TelemetryJobIDs) != 1 {
		t.Fatalf("command_window input = %+v", command_window)
	}

	var telemetry_reading repository.TelemetryReadingInput
	decodeContractJSON(t, `{"telemetry_job_id":"task-1","command_window_id":"round-1","recorded_by":"telemetryOperator-1","risk_score":2.5,"scale":"satellite-risk","alert_threshold":5,"observed_at":"`+observedAt+`"}`, &telemetry_reading)
	if telemetry_reading.TelemetryJobID != "task-1" || telemetry_reading.CommandWindowID != "round-1" || telemetry_reading.RecorderID != "telemetryOperator-1" || telemetry_reading.ObservedAt.IsZero() {
		t.Fatalf("telemetry_reading input = %+v", telemetry_reading)
	}

	var safety_alert repository.TelemetryAlertInput
	decodeContractJSON(t, `{"telemetry_job_id":"task-1","kind":"repeat_satellite","reason":"verification","due_at":"2026-08-18T11:00:00Z"}`, &safety_alert)
	if safety_alert.TelemetryJobID != "task-1" || safety_alert.Kind != "repeat_satellite" || safety_alert.DueAt.IsZero() {
		t.Fatalf("safety_alert input = %+v", safety_alert)
	}

	if telemetry_reading.ObservedAt.Format(time.RFC3339) != observedAt {
		t.Fatalf("observed_at = %s", telemetry_reading.ObservedAt.Format(time.RFC3339))
	}
}

func decodeContractJSON(t *testing.T, value string, destination any) {
	t.Helper()
	if err := json.Unmarshal([]byte(value), destination); err != nil {
		t.Fatal(err)
	}
}
