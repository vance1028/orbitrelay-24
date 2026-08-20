package service

import (
	"context"
	"fmt"

	"satlink-command-center/internal/domain"
	"satlink-command-center/internal/repository"
)

func (s *Service) ListGroundStationOperators(ctx context.Context, role domain.GroundStationOperatorRole, limit, offset int) ([]domain.GroundStationOperator, int, error) {
	repo, ok := s.repo.(interface {
		ListGroundStationOperators(context.Context, domain.GroundStationOperatorRole, int, int) ([]domain.GroundStationOperator, int, error)
	})
	if !ok {
		return nil, 0, fmt.Errorf("ground_station_operator query repository unavailable")
	}
	items, total, err := repo.ListGroundStationOperators(ctx, role, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	return append([]domain.GroundStationOperator(nil), items...), total, nil
}

func (s *Service) RenameGroundStationOperator(ctx context.Context, meta RequestMeta, id, name string) error {
	if err := validateCode(name, "ground_station_operator name"); err != nil {
		return err
	}
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			RenameGroundStationOperator(context.Context, string, string) error
		})
		if !ok {
			return fmt.Errorf("ground_station_operator mutation repository unavailable")
		}
		if err := repo.RenameGroundStationOperator(ctx, id, name); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "ground_station_operator", id, "rename", "success", nil))
	})
}
