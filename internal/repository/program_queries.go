package repository

import (
	"context"
	"fmt"

	"satlink-command-center/internal/domain"
)

type MissionFilter struct {
	Status domain.MissionStatus
	Search string
	Limit  int
	Offset int
}

func (p *Postgres) ListMissions(ctx context.Context, filter MissionFilter) ([]domain.Mission, int, error) {
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 50
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	where := "WHERE TRUE"
	args := []any{filter.Limit, filter.Offset}
	if filter.Status != "" {
		args = append(args, filter.Status)
		where += fmt.Sprintf(" AND status=$%d", len(args))
	}
	if filter.Search != "" {
		args = append(args, "%"+filter.Search+"%")
		where += fmt.Sprintf(" AND (code ILIKE $%d OR name ILIKE $%d)", len(args), len(args))
	}
	rows, err := p.pool.Query(ctx, fmt.Sprintf(`SELECT id,code,name,status,timezone,starts_at,ends_at,version,created_by FROM missions %s ORDER BY starts_at DESC LIMIT $1 OFFSET $2`, where), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list cases: %w", err)
	}
	defer rows.Close()
	items := make([]domain.Mission, 0)
	for rows.Next() {
		var item domain.Mission
		if err := rows.Scan(&item.ID, &item.Code, &item.Name, &item.Status, &item.Timezone, &item.StartsAt, &item.EndsAt, &item.Version, &item.CreatedBy); err != nil {
			return nil, 0, fmt.Errorf("scan mission: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	countArgs := args[2:]
	countWhere := "WHERE TRUE"
	if filter.Status != "" {
		countWhere += " AND status=$1"
	}
	if filter.Search != "" {
		index := 1
		if filter.Status != "" {
			index = 2
		}
		countWhere += fmt.Sprintf(" AND (code ILIKE $%d OR name ILIKE $%d)", index, index)
	}
	var total int
	if err := p.pool.QueryRow(ctx, "SELECT count(*) FROM missions "+countWhere, countArgs...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count cases: %w", err)
	}
	return items, total, nil
}

func (p *Postgres) ListMissionSatellites(ctx context.Context, missionID string) ([]domain.Satellite, error) {
	rows, err := p.pool.Query(ctx, `SELECT id,mission_id,code,ground_station_slot,required_passes,completed_passes FROM satellites WHERE mission_id=$1 ORDER BY code`, missionID)
	if err != nil {
		return nil, fmt.Errorf("list mission satellites: %w", err)
	}
	defer rows.Close()
	items := make([]domain.Satellite, 0)
	for rows.Next() {
		var item domain.Satellite
		if err := rows.Scan(&item.ID, &item.MissionID, &item.Code, &item.GroundStationSlot, &item.RequiredPasses, &item.Completed); err != nil {
			return nil, fmt.Errorf("scan satellite: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
