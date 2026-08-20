package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"satlink-command-center/internal/domain"
	"satlink-command-center/internal/repository"
)

type Clock func() time.Time

type Service struct {
	repo repository.Repository
	now  Clock
}

func New(repo repository.Repository) *Service {
	return &Service{repo: repo, now: func() time.Time { return time.Now().UTC() }}
}

func (s *Service) WithClock(clock Clock) *Service {
	if clock != nil {
		s.now = clock
	}
	return s
}

type RequestMeta struct {
	RequestID               string
	GroundStationOperatorID *string
}

type CreateMissionRequest struct {
	Code       string
	Name       string
	Timezone   string
	StartsAt   time.Time
	EndsAt     time.Time
	CreatedBy  string
	Satellites []repository.SatelliteInput
}

type CreateMissionResponse struct {
	Mission      domain.Mission `json:"mission"`
	SatelliteIDs []string       `json:"satellite_ids"`
}

func (s *Service) CreateMission(ctx context.Context, meta RequestMeta, in CreateMissionRequest) (CreateMissionResponse, error) {
	if in.Code == "" || in.Name == "" || in.CreatedBy == "" || len(in.Satellites) == 0 {
		return CreateMissionResponse{}, fmt.Errorf("code, name, creator and satellites are required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateBusinessCode(in.Code); err != nil {
		return CreateMissionResponse{}, err
	}
	if err := validateCode(in.Name, "mission name"); err != nil {
		return CreateMissionResponse{}, err
	}
	if _, err := time.LoadLocation(in.Timezone); err != nil {
		return CreateMissionResponse{}, fmt.Errorf("invalid mission timezone: %w", domain.ErrConflict)
	}
	seenSatellites := make(map[string]struct{}, len(in.Satellites))
	for _, satellite := range in.Satellites {
		if err := (domain.Satellite{Code: satellite.Code, GroundStationSlot: satellite.GroundStationSlot, RequiredPasses: satellite.RequiredPasses}).Validate(); err != nil {
			return CreateMissionResponse{}, err
		}
		if err := domain.ValidateBusinessCode(satellite.Code); err != nil {
			return CreateMissionResponse{}, err
		}
		if _, exists := seenSatellites[satellite.Code]; exists {
			return CreateMissionResponse{}, fmt.Errorf("duplicate satellite code %s: %w", satellite.Code, domain.ErrConflict)
		}
		seenSatellites[satellite.Code] = struct{}{}
	}
	mission := domain.Mission{ID: uuid.NewString(), Code: in.Code, Name: in.Name, Status: domain.MissionDraft, Timezone: in.Timezone, StartsAt: in.StartsAt, EndsAt: in.EndsAt, Version: 1, CreatedBy: in.CreatedBy}
	if err := mission.ValidateWindow(s.now()); err != nil {
		return CreateMissionResponse{}, err
	}
	response := CreateMissionResponse{Mission: mission, SatelliteIDs: make([]string, 0, len(in.Satellites))}
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.CreateMission(ctx, &mission); err != nil {
			return err
		}
		for _, satellite := range in.Satellites {
			satellite.MissionID = mission.ID
			id, err := tx.CreateSatellite(ctx, satellite)
			if err != nil {
				return err
			}
			response.SatelliteIDs = append(response.SatelliteIDs, id)
		}
		return tx.WriteAudit(ctx, audit(meta, "satellite_mission", mission.ID, "create", "success", nil))
	})
	if err != nil {
		return CreateMissionResponse{}, err
	}
	return response, nil
}

func (s *Service) ScheduleMission(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advanceMission(ctx, meta, id, domain.MissionScheduled, version, "schedule")
}

func (s *Service) ActivateMission(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advanceMission(ctx, meta, id, domain.MissionActive, version, "activate")
}

func (s *Service) CloseMission(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.advanceMission(ctx, meta, id, domain.MissionClosed, version, "close")
}

func (s *Service) advanceMission(ctx context.Context, meta RequestMeta, id string, next domain.MissionStatus, version int64, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		mission, err := tx.GetMission(ctx, id)
		if err != nil {
			return err
		}
		if !mission.Status.CanMoveTo(next) {
			return fmt.Errorf("mission %s: %w", id, domain.ErrInvalidTransition)
		}
		if err := tx.AdvanceMission(ctx, id, next, version); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "satellite_mission", id, action, "success", nil))
	})
}

func (s *Service) CreateTelemetryJob(ctx context.Context, meta RequestMeta, in repository.TelemetryJobInput) (domain.TelemetryJob, error) {
	request := domain.TelemetryJobRequest{MissionID: in.MissionID, SatelliteID: in.SatelliteID, TaskCode: in.TaskCode, ExpiresAt: in.ExpiresAt}
	if err := request.Validate(s.now()); err != nil {
		return domain.TelemetryJob{}, err
	}
	if err := domain.ValidateBusinessCode(in.TaskCode); err != nil {
		return domain.TelemetryJob{}, err
	}
	var task domain.TelemetryJob
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		placement, ok := tx.(interface {
			ValidateMissionSatellite(context.Context, string, string) error
		})
		if !ok {
			return fmt.Errorf("task placement repository unavailable")
		}
		if err := placement.ValidateMissionSatellite(ctx, in.MissionID, in.SatelliteID); err != nil {
			return err
		}
		var err error
		task, err = tx.CreateTelemetryJob(ctx, in)
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "satellite_task", task.ID, "create", "success", nil))
	})
	return task, err
}

func (s *Service) CompleteTelemetryJob(ctx context.Context, meta RequestMeta, id string, version int64) error {
	return s.moveTelemetryJob(ctx, meta, id, version, domain.TelemetryJobCompleted, "complete")
}

func (s *Service) LinkHandoffTelemetryJob(ctx context.Context, meta RequestMeta, in repository.LinkHandoffInput, version int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.MoveTelemetryJob(ctx, in.TelemetryJobID, domain.TelemetryJobLinkHandoffPending, version, in.RecordedAt); err != nil {
			return err
		}
		if err := tx.RecordLinkHandoff(ctx, in); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "satellite_task", in.TelemetryJobID, "link_handoff", "success", nil))
	})
}

func (s *Service) AcceptTelemetryJob(ctx context.Context, meta RequestMeta, in repository.LinkHandoffInput, version int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		if err := tx.MoveTelemetryJob(ctx, in.TelemetryJobID, domain.TelemetryJobAccepted, version, in.RecordedAt); err != nil {
			return err
		}
		if err := tx.RecordLinkHandoff(ctx, in); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "satellite_task", in.TelemetryJobID, "accept", "success", nil))
	})
}

func (s *Service) CreateCommandWindow(ctx context.Context, meta RequestMeta, in repository.CommandWindowInput, taskIDs []string) (string, error) {
	if len(taskIDs) == 0 || len(taskIDs) > in.Capacity {
		return "", domain.ErrCapacityExceeded
	}
	if err := (domain.CommandWindow{Code: in.Code, Method: in.Method, Capacity: in.Capacity, TelemetryJobs: taskIDs}).Validate(); err != nil {
		return "", err
	}
	if err := domain.ValidateBusinessCode(in.Code); err != nil {
		return "", err
	}
	if err := validateIDs(taskIDs); err != nil {
		return "", err
	}
	var id string
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		var err error
		id, err = tx.CreateCommandWindow(ctx, in)
		if err != nil {
			return err
		}
		if err := tx.AttachTelemetryJobs(ctx, id, append([]string(nil), taskIDs...)); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "command_window", id, "create", "success", nil))
	})
	return id, err
}

func (s *Service) SubmitTelemetryReading(ctx context.Context, meta RequestMeta, in repository.TelemetryReadingInput) (string, error) {
	if in.TelemetryJobID == "" || in.CommandWindowID == "" || in.RecorderID == "" || in.ObservedAt.IsZero() {
		return "", fmt.Errorf("telemetry_reading identifiers and observed_at are required: %w", domain.ErrConflict)
	}
	if err := domain.ValidateTelemetryReading(in.RiskScore, in.AlertThreshold, in.Scale); err != nil {
		return "", err
	}
	var id string
	err := s.repo.InTx(ctx, func(tx repository.Repository) error {
		target, ok := tx.(interface {
			ValidateTelemetryReadingTarget(context.Context, string, string) error
			GetGroundStationOperator(context.Context, string) (domain.GroundStationOperator, error)
		})
		if !ok {
			return fmt.Errorf("telemetry_reading target repository unavailable")
		}
		if err := target.ValidateTelemetryReadingTarget(ctx, in.TelemetryJobID, in.CommandWindowID); err != nil {
			return err
		}
		recorder, err := target.GetGroundStationOperator(ctx, in.RecorderID)
		if err != nil {
			return err
		}
		if !recorder.CanRecordTelemetryReading() {
			return fmt.Errorf("ground_station_operator role %s cannot record telemetry_readings: %w", recorder.Role, domain.ErrConflict)
		}
		id, err = tx.CreateTelemetryReading(ctx, in)
		if err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "telemetry_reading", id, "record", "success", nil))
	})
	return id, err
}

func (s *Service) ReviewTelemetryReading(ctx context.Context, meta RequestMeta, telemetry_readingID, taskID string, accepted bool, telemetry_readingVersion, taskVersion int64) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		telemetry_reading, ok := tx.(interface {
			TelemetryReadingTaskID(context.Context, string) (string, error)
		})
		if !ok {
			return fmt.Errorf("telemetry_reading query repository unavailable")
		}
		actualTelemetryJobID, err := telemetry_reading.TelemetryReadingTaskID(ctx, telemetry_readingID)
		if err != nil {
			return err
		}
		if actualTelemetryJobID != taskID {
			return fmt.Errorf("telemetry_reading and task do not match: %w", domain.ErrConflict)
		}
		if err := tx.ReviewTelemetryReadingRecord(ctx, telemetry_readingID, accepted, telemetry_readingVersion, s.now()); err != nil {
			return err
		}
		next := domain.TelemetryJobVerified
		if !accepted {
			next = domain.TelemetryJobRejected
		}
		if err := tx.MoveTelemetryJob(ctx, taskID, next, taskVersion, s.now()); err != nil {
			return err
		}
		if !accepted {
			safety_alertID, err := tx.CreateTelemetryAlert(ctx, repository.TelemetryAlertInput{TelemetryJobID: taskID, Kind: "reassess", Reason: "risk score exceeded the alert threshold", DueAt: s.now().Add(72 * time.Hour)})
			if err != nil {
				return err
			}
			if err := tx.WriteAudit(ctx, audit(meta, "safety_alert", safety_alertID, "open", "success", nil)); err != nil {
				return err
			}
		}
		return tx.WriteAudit(ctx, audit(meta, "telemetry_reading", telemetry_readingID, "review", "success", nil))
	})
}

func (s *Service) ArchiveTelemetryJob(ctx context.Context, meta RequestMeta, taskID string, version int64) error {
	return s.moveTelemetryJob(ctx, meta, taskID, version, domain.TelemetryJobArchived, "archive")
}

func (s *Service) ListTelemetryJobs(ctx context.Context, offset, limit int, missionID string, status domain.TelemetryJobStatus) (repository.Page, error) {
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return s.repo.ListTelemetryJobs(ctx, offset, limit, missionID, status)
}

func (s *Service) DueTelemetryAlerts(ctx context.Context, before time.Time, limit int) ([]repository.TelemetryAlertInput, error) {
	return s.repo.DueTelemetryAlerts(ctx, before, limit)
}

func (s *Service) moveTelemetryJob(ctx context.Context, meta RequestMeta, id string, version int64, next domain.TelemetryJobStatus, action string) error {
	return s.repo.InTx(ctx, func(tx repository.Repository) error {
		task, err := tx.GetTelemetryJob(ctx, id)
		if err != nil {
			return err
		}
		if next == domain.TelemetryJobCompleted {
			mission, err := tx.GetMission(ctx, task.MissionID)
			if err != nil {
				return err
			}
			if !mission.CanExecuteAt(s.now()) {
				return fmt.Errorf("mission is not active for task execution: %w", domain.ErrInvalidTransition)
			}
		}
		updated, err := task.Move(next, s.now())
		if err != nil {
			return err
		}
		if err := tx.MoveTelemetryJob(ctx, id, updated.Status, version, s.now()); err != nil {
			return err
		}
		return tx.WriteAudit(ctx, audit(meta, "satellite_task", id, action, "success", nil))
	})
}

func audit(meta RequestMeta, objectType, objectID, action, outcome string, detail []byte) repository.AuditInput {
	return repository.AuditInput{RequestID: meta.RequestID, GroundStationOperatorID: meta.GroundStationOperatorID, ObjectType: objectType, ObjectID: objectID, Action: action, Outcome: outcome, Detail: detail}
}
