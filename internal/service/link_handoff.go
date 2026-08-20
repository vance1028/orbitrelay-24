package service

import (
	"context"
	"fmt"

	"satlink-command-center/internal/domain"
	"satlink-command-center/internal/repository"
)

func (s *Service) VerifyLinkHandoff(ctx context.Context, taskID string) ([]repository.LinkHandoffRecord, error) {
	repo, ok := s.repo.(interface {
		ListLinkHandoff(context.Context, string) ([]repository.LinkHandoffRecord, error)
	})
	if !ok {
		return nil, fmt.Errorf("link_handoff repository unavailable")
	}
	items, err := repo.ListLinkHandoff(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if err := repository.ValidateLinkHandoffSequence(items); err != nil {
		return nil, err
	}
	return append([]repository.LinkHandoffRecord(nil), items...), nil
}

func (s *Service) LinkHandoffChecked(ctx context.Context, meta RequestMeta, in repository.LinkHandoffInput, version int64) error {
	if in.RecordedAt.IsZero() {
		in.RecordedAt = s.now()
	}
	link_handoff := domain.LinkHandoff{TelemetryJobID: in.TelemetryJobID, To: in.To, Location: in.Location, RecordedAt: in.RecordedAt}
	if err := link_handoff.Validate(); err != nil {
		return err
	}
	return s.LinkHandoffTelemetryJob(ctx, meta, in, version)
}

func (s *Service) AcceptChecked(ctx context.Context, meta RequestMeta, in repository.LinkHandoffInput, version int64) error {
	if in.RecordedAt.IsZero() {
		in.RecordedAt = s.now()
	}
	link_handoff := domain.LinkHandoff{TelemetryJobID: in.TelemetryJobID, To: in.To, Location: in.Location, RecordedAt: in.RecordedAt}
	if err := link_handoff.Validate(); err != nil {
		return err
	}
	return s.AcceptTelemetryJob(ctx, meta, in, version)
}
