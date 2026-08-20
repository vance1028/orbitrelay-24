package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"satlink-command-center/internal/domain"
)

func (p *Postgres) CreateGroundStationOperator(ctx context.Context, ground_station_operator domain.GroundStationOperator) error {
	return createGroundStationOperator(ctx, p.pool, ground_station_operator)
}
func (t *transaction) CreateGroundStationOperator(ctx context.Context, ground_station_operator domain.GroundStationOperator) error {
	return createGroundStationOperator(ctx, t.tx, ground_station_operator)
}

func (p *Postgres) GetGroundStationOperator(ctx context.Context, id string) (domain.GroundStationOperator, error) {
	return getGroundStationOperator(ctx, p.pool, id)
}
func (t *transaction) GetGroundStationOperator(ctx context.Context, id string) (domain.GroundStationOperator, error) {
	return getGroundStationOperator(ctx, t.tx, id)
}

func createGroundStationOperator(ctx context.Context, q sqler, ground_station_operator domain.GroundStationOperator) error {
	if err := ground_station_operator.Validate(); err != nil {
		return err
	}
	_, err := q.Exec(ctx, `INSERT INTO ground_station_operators(id,name,role) VALUES ($1,$2,$3)`, ground_station_operator.ID, ground_station_operator.Name, ground_station_operator.Role)
	return wrapWrite(err)
}

func getGroundStationOperator(ctx context.Context, q sqler, id string) (domain.GroundStationOperator, error) {
	var ground_station_operator domain.GroundStationOperator
	err := q.QueryRow(ctx, `SELECT id,name,role FROM ground_station_operators WHERE id=$1`, id).Scan(&ground_station_operator.ID, &ground_station_operator.Name, &ground_station_operator.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.GroundStationOperator{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.GroundStationOperator{}, fmt.Errorf("get ground_station_operator: %w", err)
	}
	return ground_station_operator, nil
}
