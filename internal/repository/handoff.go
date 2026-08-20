package repository

import (
	"context"
	"fmt"
	"time"

	"satlink-command-center/internal/domain"
)

type LinkHandoffRecord struct {
	ID             string
	TelemetryJobID string
	From           *string
	To             string
	Location       string
	RecordedAt     time.Time
	Note           string
}

func (p *Postgres) ListLinkHandoff(ctx context.Context, taskID string) ([]LinkHandoffRecord, error) {
	rows, err := p.pool.Query(ctx, `SELECT id,telemetry_job_id,from_operator,to_operator,location,recorded_at,note FROM link_handoff_events WHERE telemetry_job_id=$1 ORDER BY recorded_at,id`, taskID)
	if err != nil {
		return nil, fmt.Errorf("list link_handoff: %w", err)
	}
	defer rows.Close()
	items := make([]LinkHandoffRecord, 0)
	for rows.Next() {
		var item LinkHandoffRecord
		if err := rows.Scan(&item.ID, &item.TelemetryJobID, &item.From, &item.To, &item.Location, &item.RecordedAt, &item.Note); err != nil {
			return nil, fmt.Errorf("scan link_handoff: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func ValidateLinkHandoffSequence(items []LinkHandoffRecord) error {
	for i := 1; i < len(items); i++ {
		if items[i].RecordedAt.Before(items[i-1].RecordedAt) {
			return fmt.Errorf("link_handoff sequence is not chronological: %w", domain.ErrConflict)
		}
		if items[i].From == nil || *items[i].From != items[i-1].To {
			return fmt.Errorf("link_handoff chain has a broken link_handoff: %w", domain.ErrConflict)
		}
	}
	return nil
}
