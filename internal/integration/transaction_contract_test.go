package integration

import (
	"testing"

	"github.com/google/uuid"
	"satlink-command-center/internal/domain"
	"satlink-command-center/internal/repository"
	"satlink-command-center/internal/service"
)

func TestGroundStationOperatorCreationRollsBackWhenAuditWriteFails(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	svc := service.New(repository.NewPostgres(pool))
	missingGroundStationOperator := uuid.NewString()
	_, err := svc.RegisterGroundStationOperator(ctx, service.RequestMeta{RequestID: "rollback", GroundStationOperatorID: &missingGroundStationOperator}, "Rollback GroundStationOperator", domain.RoleSafetySupervisor)
	if err == nil {
		t.Fatal("ground_station_operator creation succeeded despite rejected audit event")
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM ground_station_operators WHERE name='Rollback GroundStationOperator'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("ground_station_operator survived audit rollback: %d", count)
	}
}

func TestCommandWindowTransitionRollsBackWhenAuditWriteFails(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	repo := repository.NewPostgres(pool)
	command_windowID, err := repo.CreateCommandWindow(ctx, repository.CommandWindowInput{Code: "ROLLBACK-ROUND", Method: "daily-satellite", Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	missingGroundStationOperator := uuid.NewString()
	err = service.New(repo).StartCommandWindow(ctx, service.RequestMeta{RequestID: "rollback", GroundStationOperatorID: &missingGroundStationOperator}, command_windowID, 1)
	if err == nil {
		t.Fatal("command_window transition succeeded despite rejected audit event")
	}
	var status string
	var version int64
	if err := pool.QueryRow(ctx, `SELECT status,version FROM command_windows WHERE id=$1`, command_windowID).Scan(&status, &version); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.CommandWindowQueued) || version != 1 {
		t.Fatalf("command_window survived audit rollback: status=%s version=%d", status, version)
	}
}
