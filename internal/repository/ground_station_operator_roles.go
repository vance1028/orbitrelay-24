package repository

import (
	"context"
	"fmt"

	"satlink-command-center/internal/domain"
)

func (p *Postgres) ChangeGroundStationOperatorRole(ctx context.Context, id string, role domain.GroundStationOperatorRole) error {
	if err := (domain.GroundStationOperator{ID: id, Name: "valid", Role: role}).Validate(); err != nil {
		return err
	}
	result, err := p.pool.Exec(ctx, `UPDATE ground_station_operators SET role=$1 WHERE id=$2`, role, id)
	if err != nil {
		return fmt.Errorf("change ground_station_operator role: %w", err)
	}
	if result.RowsAffected() != 1 {
		return domain.ErrNotFound
	}
	return nil
}

func (p *Postgres) GroundStationOperatorsForRole(ctx context.Context, role domain.GroundStationOperatorRole) ([]domain.GroundStationOperator, error) {
	rows, err := p.pool.Query(ctx, `SELECT id,name,role FROM ground_station_operators WHERE role=$1 ORDER BY name`, role)
	if err != nil {
		return nil, fmt.Errorf("ground_station_operators for role: %w", err)
	}
	defer rows.Close()
	items := make([]domain.GroundStationOperator, 0)
	for rows.Next() {
		var item domain.GroundStationOperator
		if err := rows.Scan(&item.ID, &item.Name, &item.Role); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
