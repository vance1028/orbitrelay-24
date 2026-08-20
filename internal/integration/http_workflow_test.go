package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"satlink-command-center/internal/domain"
	"satlink-command-center/internal/httpapi"
	"satlink-command-center/internal/repository"
	"satlink-command-center/internal/service"
)

func apiRequest(t *testing.T, handler http.Handler, method, path string, body any, ground_station_operatorID string, wantStatus int, target any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", "http-contract")
	if ground_station_operatorID != "" {
		req.Header.Set("X-GroundStationOperator-ID", ground_station_operatorID)
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != wantStatus {
		t.Fatalf("%s %s status=%d want=%d body=%s", method, path, res.Code, wantStatus, res.Body.String())
	}
	if res.Header().Get("X-Request-ID") != "http-contract" {
		t.Fatalf("%s %s request id=%q", method, path, res.Header().Get("X-Request-ID"))
	}
	if target != nil {
		if err := json.Unmarshal(res.Body.Bytes(), target); err != nil {
			t.Fatalf("%s %s decode response: %v body=%s", method, path, err, res.Body.String())
		}
	}
}

func createGroundStationOperatorHTTP(t *testing.T, handler http.Handler, name string, role domain.GroundStationOperatorRole) domain.GroundStationOperator {
	t.Helper()
	var ground_station_operator domain.GroundStationOperator
	apiRequest(t, handler, http.MethodPost, "/v1/ground_station_operators", map[string]any{"name": name, "role": role}, "", http.StatusCreated, &ground_station_operator)
	if ground_station_operator.ID == "" || ground_station_operator.Role != role {
		t.Fatalf("ground_station_operator=%+v", ground_station_operator)
	}
	return ground_station_operator
}

func TestHTTPWorkflowCoversPublicBackendRoutes(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	now := time.Now().UTC().Truncate(time.Second)
	svc := service.New(repository.NewPostgres(pool)).WithClock(func() time.Time { return now })
	handler := httpapi.New(svc, pool.Ping).Handler()

	apiRequest(t, handler, http.MethodGet, "/healthz", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/readyz", nil, "", http.StatusOK, nil)

	field := createGroundStationOperatorHTTP(t, handler, "SatelliteOperator Lin", domain.RoleSatelliteOperator)
	telemetryOperator := createGroundStationOperatorHTTP(t, handler, "TelemetryOperator Zhao", domain.RoleTelemetryOperator)
	reviewer := createGroundStationOperatorHTTP(t, handler, "Safety Reviewer Chen", domain.RoleQualityReviewer)
	apiRequest(t, handler, http.MethodPost, "/v1/ground_station_operators/"+field.ID+"/rename", map[string]any{"name": "Senior SatelliteOperator Lin"}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/v1/ground_station_operators?role=satellite_operator", nil, "", http.StatusOK, nil)

	request := map[string]any{
		"code": "HTTP-PLAN", "name": "HTTP workflow", "timezone": "UTC",
		"starts_at": now.Add(-time.Minute), "ends_at": now.Add(24 * time.Hour), "created_by": field.ID,
		"satellites": []map[string]any{{"code": "SATELLITE-01", "ground_station_slot": "A-101", "required_passes": 2}},
	}
	var mission service.CreateMissionResponse
	apiRequest(t, handler, http.MethodPost, "/v1/cases", request, field.ID, http.StatusCreated, &mission)
	if mission.Mission.ID == "" || len(mission.SatelliteIDs) != 1 {
		t.Fatalf("mission=%+v", mission)
	}
	missionID, satelliteID := mission.Mission.ID, mission.SatelliteIDs[0]
	apiRequest(t, handler, http.MethodGet, "/v1/cases?search=HTTP", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/v1/cases/"+missionID+"/satellites", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/cases/"+missionID+"/schedule", map[string]any{"version": 1}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/cases/"+missionID+"/activate", map[string]any{"version": 2}, field.ID, http.StatusOK, nil)

	var assignment domain.Assignment
	apiRequest(t, handler, http.MethodPost, "/v1/assignments", map[string]any{
		"mission_id": missionID, "satellite_id": satelliteID, "ground_station_operator_id": field.ID,
		"starts_at": now.Add(-time.Minute), "ends_at": now.Add(time.Hour),
	}, field.ID, http.StatusCreated, &assignment)
	apiRequest(t, handler, http.MethodPost, "/v1/assignments/"+assignment.ID+"/advance", map[string]any{"status": "active", "version": 1}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/assignments/"+assignment.ID+"/advance", map[string]any{"status": "completed", "version": 2}, field.ID, http.StatusOK, nil)

	createTelemetryJob := func(code string) domain.TelemetryJob {
		var task domain.TelemetryJob
		apiRequest(t, handler, http.MethodPost, "/v1/telemetry_jobs", map[string]any{
			"mission_id": missionID, "satellite_id": satelliteID, "task_code": code, "expires_at": now.Add(12 * time.Hour),
		}, field.ID, http.StatusCreated, &task)
		apiRequest(t, handler, http.MethodPost, "/v1/telemetry_jobs/"+task.ID+"/complete", map[string]any{"version": 1}, field.ID, http.StatusOK, nil)
		apiRequest(t, handler, http.MethodPost, "/v1/telemetry_jobs/"+task.ID+"/link_handoff", map[string]any{
			"to_operator": field.ID, "location": "A-101", "recorded_at": now, "version": 2,
		}, field.ID, http.StatusOK, nil)
		apiRequest(t, handler, http.MethodPost, "/v1/telemetry_jobs/"+task.ID+"/accept", map[string]any{
			"from_operator": field.ID, "to_operator": telemetryOperator.ID, "location": "East satellite station", "recorded_at": now.Add(time.Minute), "version": 3,
		}, telemetryOperator.ID, http.StatusOK, nil)
		return task
	}

	first := createTelemetryJob("HTTP-TASK-01")
	apiRequest(t, handler, http.MethodGet, "/v1/telemetry_jobs?mission_id="+missionID+"&status=accepted", nil, "", http.StatusOK, nil)
	var command_window map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/command_windows", map[string]any{
		"code": "HTTP-ROUND-01", "method": "evening-satellite", "capacity": 1, "telemetry_job_ids": []string{first.ID},
	}, telemetryOperator.ID, http.StatusCreated, &command_window)
	command_windowID := command_window["id"]
	apiRequest(t, handler, http.MethodPost, "/v1/command_windows/"+command_windowID+"/start?version=1", nil, telemetryOperator.ID, http.StatusOK, nil)
	var telemetry_reading map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/telemetry_reading", map[string]any{
		"telemetry_job_id": first.ID, "command_window_id": command_windowID, "recorded_by": telemetryOperator.ID,
		"risk_score": 3.5, "scale": "satellite-risk", "alert_threshold": 5.0, "observed_at": now,
	}, telemetryOperator.ID, http.StatusCreated, &telemetry_reading)
	apiRequest(t, handler, http.MethodPost, "/v1/telemetry_reading/"+telemetry_reading["id"]+"/review", map[string]any{
		"telemetry_job_id": first.ID, "accepted": true, "telemetry_reading_version": 1, "task_version": 5,
	}, reviewer.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/command_windows/"+command_windowID+"/complete?version=2", nil, telemetryOperator.ID, http.StatusOK, nil)

	var safety_alert map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/telemetry_alerts", map[string]any{
		"telemetry_job_id": first.ID, "kind": "close_record", "reason": "scheduled record closure", "due_at": now.Add(time.Hour),
	}, field.ID, http.StatusCreated, &safety_alert)
	apiRequest(t, handler, http.MethodPost, "/v1/telemetry_alerts/"+safety_alert["id"]+"/start", nil, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/telemetry_alerts/"+safety_alert["id"]+"/close", nil, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/telemetry_jobs/"+first.ID+"/archive", map[string]any{"version": 6}, field.ID, http.StatusOK, nil)

	second := createTelemetryJob("HTTP-TASK-02")
	var cancelCommandWindow map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/command_windows", map[string]any{
		"code": "HTTP-ROUND-02", "method": "evening-satellite", "capacity": 1, "telemetry_job_ids": []string{second.ID},
	}, telemetryOperator.ID, http.StatusCreated, &cancelCommandWindow)
	apiRequest(t, handler, http.MethodPost, "/v1/command_windows/"+cancelCommandWindow["id"]+"/cancel?version=1", nil, telemetryOperator.ID, http.StatusOK, nil)
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM telemetry_jobs WHERE id=$1`, second.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.TelemetryJobAccepted) {
		t.Fatalf("cancelled command_window left task status=%s", status)
	}
	var collected int
	if err := pool.QueryRow(ctx, `SELECT completed_passes FROM satellites WHERE id=$1`, satelliteID).Scan(&collected); err != nil {
		t.Fatal(err)
	}
	if collected != 2 {
		t.Fatalf("satellite completed_passes=%d want=2", collected)
	}

	apiRequest(t, handler, http.MethodGet, "/v1/cases/"+missionID+"/progress", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/v1/cases/"+missionID+"/report", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, fmt.Sprintf("/v1/audit/satellite_task/%s?limit=20", first.ID), nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/cases/"+missionID+"/close", map[string]any{"version": 3}, field.ID, http.StatusOK, nil)
}
