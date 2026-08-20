package service

import (
	"context"
	"errors"
	"testing"

	"satlink-command-center/internal/domain"
	"satlink-command-center/internal/repository"
)

type ground_station_operatorTransactionRepository struct {
	repository.Repository
	ground_station_operators map[string]domain.GroundStationOperator
	auditErr                 error
}

func (r *ground_station_operatorTransactionRepository) InTx(ctx context.Context, fn func(repository.Repository) error) error {
	pending := make(map[string]domain.GroundStationOperator, len(r.ground_station_operators))
	for id, ground_station_operator := range r.ground_station_operators {
		pending[id] = ground_station_operator
	}
	tx := &ground_station_operatorTransactionRepository{ground_station_operators: pending, auditErr: r.auditErr}
	if err := fn(tx); err != nil {
		return err
	}
	r.ground_station_operators = pending
	return nil
}

func (r *ground_station_operatorTransactionRepository) CreateGroundStationOperatorOutsideTransaction(_ context.Context, ground_station_operator domain.GroundStationOperator) error {
	r.ground_station_operators[ground_station_operator.ID] = ground_station_operator
	return nil
}

func (r *ground_station_operatorTransactionRepository) CreateGroundStationOperator(_ context.Context, ground_station_operator domain.GroundStationOperator) error {
	r.ground_station_operators[ground_station_operator.ID] = ground_station_operator
	return nil
}

func (r *ground_station_operatorTransactionRepository) WriteAudit(context.Context, repository.AuditInput) error {
	return r.auditErr
}

func TestGroundStationOperatorRegistrationRollsBackWhenAuditFails(t *testing.T) {
	repo := &ground_station_operatorTransactionRepository{ground_station_operators: map[string]domain.GroundStationOperator{}, auditErr: errors.New("audit rejected")}
	_, err := New(repo).RegisterGroundStationOperator(t.Context(), RequestMeta{RequestID: "ground_station_operator-create"}, "Rollback GroundStationOperator", domain.RoleSafetySupervisor)
	if err == nil {
		t.Fatal("ground_station_operator registration succeeded despite audit failure")
	}
	if len(repo.ground_station_operators) != 0 {
		t.Fatalf("persisted ground_station_operators=%d", len(repo.ground_station_operators))
	}
}
