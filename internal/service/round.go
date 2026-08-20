package service

import (
	"context"
	"fmt"

	"satlink-command-center/internal/domain"
	"satlink-command-center/internal/repository"
)

func (s *Service) StartCommandWindow(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeCommandWindow(ctx, meta, id, version, domain.CommandWindowRunning, "start")
}

func (s *Service) CompleteCommandWindow(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeCommandWindow(ctx, meta, id, version, domain.CommandWindowCompleted, "complete")
}

func (s *Service) CancelCommandWindow(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.changeCommandWindow(ctx, meta, id, version, domain.CommandWindowCancelled, "cancel")
}

func (s *Service) changeCommandWindow(ctx context.Context, meta RequestMeta, id string, version int64, next domain.CommandWindowStatus, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		repo, ok := tx.(interface {
			StartCommandWindow(context.Context, string, int64) error
			CompleteCommandWindow(context.Context, string, int64) error
			CancelCommandWindow(context.Context, string, int64) error
		})
		if !ok {
			return fmt.Errorf("command_window repository unavailable")
		}
		var err error
		switch next {
		case domain.CommandWindowRunning:
			err = repo.StartCommandWindow(ctx, id, version)
		case domain.CommandWindowCompleted:
			err = repo.CompleteCommandWindow(ctx, id, version)
		case domain.CommandWindowCancelled:
			err = repo.CancelCommandWindow(ctx, id, version)
		}
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "command_window", id, action, "success", nil))
	})
}
