package integration

import (
	"errors"
	"testing"
	"time"

	"satlink-command-center/internal/domain"
	"satlink-command-center/internal/repository"
	"satlink-command-center/internal/service"
)

func TestMissionProgressCountsEachSatelliteRequirementOnce(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	ground_station_operator := insertGroundStationOperator(t, ctx, pool, "satellite_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	mission, err := svc.CreateMission(ctx, service.RequestMeta{RequestID: "progress"}, service.CreateMissionRequest{
		Code: "PROGRESS", Name: "Progress", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: ground_station_operator,
		Satellites: []repository.SatelliteInput{{Code: "P-1", GroundStationSlot: "A", RequiredPasses: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	repo := repository.NewPostgres(pool)
	for _, code := range []string{"P-S1", "P-S2"} {
		if _, err := repo.CreateTelemetryJob(ctx, repository.TelemetryJobInput{MissionID: mission.Mission.ID, SatelliteID: mission.SatelliteIDs[0], TaskCode: code, ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	progress, err := repo.MissionProgress(ctx, mission.Mission.ID)
	if err != nil {
		t.Fatal(err)
	}
	if progress.Satellites != 1 || progress.Required != 2 {
		t.Fatalf("progress=%+v", progress)
	}
}

func TestComplianceReportContainsOnlyItsMissionTelemetryJobs(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	ground_station_operator := insertGroundStationOperator(t, ctx, pool, "satellite_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	create := func(code string) service.CreateMissionResponse {
		mission, err := svc.CreateMission(ctx, service.RequestMeta{RequestID: code}, service.CreateMissionRequest{
			Code: code, Name: code, Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: ground_station_operator,
			Satellites: []repository.SatelliteInput{{Code: code + "-SATELLITE", GroundStationSlot: "A", RequiredPasses: 1}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return mission
	}
	first, second := create("REPORT-A"), create("REPORT-B")
	repo := repository.NewPostgres(pool)
	for _, item := range []struct{ mission, satellite, code string }{{first.Mission.ID, first.SatelliteIDs[0], "REPORT-S1"}, {second.Mission.ID, second.SatelliteIDs[0], "REPORT-S2"}} {
		if _, err := repo.CreateTelemetryJob(ctx, repository.TelemetryJobInput{MissionID: item.mission, SatelliteID: item.satellite, TaskCode: item.code, ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
	}
	report, err := repo.ComplianceReport(ctx, first.Mission.ID, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Expiring) != 1 || report.Expiring[0].MissionID != first.Mission.ID {
		t.Fatalf("expiring=%+v", report.Expiring)
	}
}

func TestCommandWindowRejectsTelemetryJobsThatAreNotReadyForInProgress(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	ground_station_operator := insertGroundStationOperator(t, ctx, pool, "satellite_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	mission, err := svc.CreateMission(ctx, service.RequestMeta{RequestID: "command_window"}, service.CreateMissionRequest{
		Code: "ROUND-READY", Name: "CommandWindow", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: ground_station_operator,
		Satellites: []repository.SatelliteInput{{Code: "B-1", GroundStationSlot: "A", RequiredPasses: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	task, err := svc.CreateTelemetryJob(ctx, service.RequestMeta{RequestID: "task"}, repository.TelemetryJobInput{MissionID: mission.Mission.ID, SatelliteID: mission.SatelliteIDs[0], TaskCode: "B-S1", ExpiresAt: now.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.CreateCommandWindow(ctx, service.RequestMeta{RequestID: "command_window-create"}, repository.CommandWindowInput{Code: "B-1", Method: "daily-satellite", Capacity: 1}, []string{task.ID})
	if !errors.Is(err, domain.ErrInvalidTransition) {
		t.Fatalf("err=%v", err)
	}
	var command_windows int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM command_windows WHERE code='B-1'`).Scan(&command_windows); err != nil {
		t.Fatal(err)
	}
	if command_windows != 0 {
		t.Fatalf("partial command_window count=%d", command_windows)
	}
}

func TestCommandWindowAndAssignmentRejectSkippedStates(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	repo := repository.NewPostgres(pool)
	command_windowID, err := repo.CreateCommandWindow(ctx, repository.CommandWindowInput{Code: "STATE-B", Method: "daily-satellite", Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.CompleteCommandWindow(ctx, command_windowID, 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("command_window err=%v", err)
	}
	ground_station_operator := insertGroundStationOperator(t, ctx, pool, "satellite_operator")
	svc := service.New(repo)
	now := time.Now().UTC()
	mission, err := svc.CreateMission(ctx, service.RequestMeta{RequestID: "assignment"}, service.CreateMissionRequest{
		Code: "ASSIGN-STATE", Name: "Assignment", Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: ground_station_operator,
		Satellites: []repository.SatelliteInput{{Code: "A-1", GroundStationSlot: "A", RequiredPasses: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	assignment := repository.NewAssignment(mission.Mission.ID, mission.SatelliteIDs[0], ground_station_operator, now, now.Add(time.Hour))
	if err := repo.CreateAssignment(ctx, assignment); err != nil {
		t.Fatal(err)
	}
	if err := repo.AdvanceAssignment(ctx, assignment.ID, "completed", 1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("assignment err=%v", err)
	}
}

func TestTelemetryJobRejectsSatelliteFromAnotherMission(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	ground_station_operator := insertGroundStationOperator(t, ctx, pool, "satellite_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	create := func(code string) service.CreateMissionResponse {
		mission, err := svc.CreateMission(ctx, service.RequestMeta{RequestID: code}, service.CreateMissionRequest{
			Code: code, Name: code, Timezone: "UTC", StartsAt: now, EndsAt: now.Add(time.Hour), CreatedBy: ground_station_operator,
			Satellites: []repository.SatelliteInput{{Code: code + "-SATELLITE", GroundStationSlot: "A", RequiredPasses: 1}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return mission
	}
	first := create("SATELLITE-PLAN-A")
	second := create("SATELLITE-PLAN-B")
	_, err := svc.CreateTelemetryJob(ctx, service.RequestMeta{RequestID: "mismatch"}, repository.TelemetryJobInput{
		MissionID: first.Mission.ID, SatelliteID: second.SatelliteIDs[0], TaskCode: "MISMATCH-01", ExpiresAt: now.Add(time.Hour),
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("error=%v", err)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM telemetry_jobs WHERE task_code='MISMATCH-01'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("mismatched task persisted: %d", count)
	}
}

func TestExpiredTelemetryJobReconciliationWritesAudit(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	ground_station_operator := insertGroundStationOperator(t, ctx, pool, "satellite_operator")
	svc := service.New(repository.NewPostgres(pool))
	now := time.Now().UTC()
	mission, err := svc.CreateMission(ctx, service.RequestMeta{RequestID: "expiry-mission"}, service.CreateMissionRequest{
		Code: "EXPIRY-PLAN", Name: "Expiry", Timezone: "UTC", StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour), CreatedBy: ground_station_operator,
		Satellites: []repository.SatelliteInput{{Code: "EXPIRY-SATELLITE", GroundStationSlot: "A", RequiredPasses: 1}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var taskID string
	if err := pool.QueryRow(ctx, `INSERT INTO telemetry_jobs(id,mission_id,satellite_id,task_code,status,expires_at,version) VALUES (gen_random_uuid(),$1,$2,'EXPIRED-01','queued',$3,1) RETURNING id`, mission.Mission.ID, mission.SatelliteIDs[0], now.Add(-time.Minute)).Scan(&taskID); err != nil {
		t.Fatal(err)
	}
	result, err := svc.MarkExpiredTelemetryJobs(ctx, now, 10)
	if err != nil {
		t.Fatal(err)
	}
	if result.Marked != 1 || result.Failed != 0 {
		t.Fatalf("result=%+v", result)
	}
	var status string
	var audits int
	if err := pool.QueryRow(ctx, `SELECT status FROM telemetry_jobs WHERE id=$1`, taskID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE object_id=$1 AND action='expire'`, taskID).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.TelemetryJobRejected) || audits != 1 {
		t.Fatalf("status=%s audits=%d", status, audits)
	}
}
