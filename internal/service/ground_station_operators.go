package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"satlink-command-center/internal/domain"
	"satlink-command-center/internal/repository"
)

func (s *Service) RegisterGroundStationOperator(ctx context.Context, meta RequestMeta, name string, role domain.GroundStationOperatorRole) (domain.GroundStationOperator, error) {
	ground_station_operator := domain.GroundStationOperator{ID: uuid.NewString(), Name: name, Role: role}
	if err := ground_station_operator.Validate(); err != nil {
		return domain.GroundStationOperator{}, err
	}
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			CreateGroundStationOperator(context.Context, domain.GroundStationOperator) error
		})
		if !ok {
			return fmt.Errorf("ground_station_operator repository unavailable")
		}
		if err := repo.CreateGroundStationOperator(ctx, ground_station_operator); err != nil {
			return fmt.Errorf("register ground_station_operator: %w", err)
		}
		return tx.WriteAudit(ctx, audit(meta, "ground_station_operator", ground_station_operator.ID, "create", "success", nil))
	})
	if err != nil {
		return domain.GroundStationOperator{}, err
	}
	return ground_station_operator, nil
}

func (s *Service) LoadGroundStationOperator(ctx context.Context, id string) (domain.GroundStationOperator, error) {
	if repo, ok := s.repo.(interface {
		GetGroundStationOperator(context.Context, string) (domain.GroundStationOperator, error)
	}); ok {
		return repo.GetGroundStationOperator(ctx, id)
	}
	return domain.GroundStationOperator{}, fmt.Errorf("ground_station_operator repository unavailable")
}

var _ repository.Repository = (*repository.Postgres)(nil)
