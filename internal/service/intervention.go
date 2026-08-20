package service

import (
	"context"
	"fmt"
	"time"

	"satlink-command-center/internal/domain"
	"satlink-command-center/internal/repository"
)

func (s *Service) OpenTelemetryAlert(ctx context.Context, meta RequestMeta, in repository.TelemetryAlertInput) (string, error) {
	if in.DueAt.IsZero() {
		in.DueAt = s.now().Add(72 * time.Hour)
	}
	safety_alert := domain.TelemetryAlert{TelemetryJobID: in.TelemetryJobID, Kind: in.Kind, Status: domain.TelemetryAlertOpen, Reason: in.Reason, DueAt: in.DueAt}
	if err := safety_alert.Validate(s.now()); err != nil {
		return "", err
	}
	var id string
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		var err error
		id, err = tx.CreateTelemetryAlert(ctx, in)
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "safety_alert", id, "open", "success", nil))
	})
	return id, err
}

func (s *Service) CloseTelemetryAlert(ctx context.Context, meta RequestMeta, id string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			CloseTelemetryAlert(context.Context, string, time.Time) error
		})
		if !ok {
			return fmt.Errorf("safety_alert repository unavailable")
		}
		if err := repo.CloseTelemetryAlert(ctx, id, s.now()); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "safety_alert", id, "close", "success", nil))
	})
}

func (s *Service) MarkTelemetryAlertInProgress(ctx context.Context, meta RequestMeta, id string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			MarkTelemetryAlertInProgress(context.Context, string) error
		})
		if !ok {
			return fmt.Errorf("safety_alert repository unavailable")
		}
		if err := repo.MarkTelemetryAlertInProgress(ctx, id); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "safety_alert", id, "start", "success", nil))
	})
}
