package repository

import (
	"context"
	"time"

	"satlink-command-center/internal/domain"
)

type Page struct {
	Items  []domain.TelemetryJob `json:"items"`
	Total  int                   `json:"total"`
	Offset int                   `json:"offset"`
	Limit  int                   `json:"limit"`
}

type SatelliteInput struct {
	MissionID         string `json:"mission_id"`
	Code              string `json:"code"`
	GroundStationSlot string `json:"ground_station_slot"`
	RequiredPasses    int    `json:"required_passes"`
}

type TelemetryJobInput struct {
	MissionID   string    `json:"mission_id"`
	SatelliteID string    `json:"satellite_id"`
	TaskCode    string    `json:"task_code"`
	ExpiresAt   time.Time `json:"expires_at"`
}

type LinkHandoffInput struct {
	TelemetryJobID string
	From           *string
	To             string
	Location       string
	RecordedAt     time.Time
	Note           string
}

type CommandWindowInput struct {
	Code     string `json:"code"`
	Method   string `json:"method"`
	Capacity int    `json:"capacity"`
}

type TelemetryReadingInput struct {
	TelemetryJobID  string    `json:"telemetry_job_id"`
	CommandWindowID string    `json:"command_window_id"`
	RecorderID      string    `json:"recorded_by"`
	RiskScore       float64   `json:"risk_score"`
	Scale           string    `json:"scale"`
	AlertThreshold  float64   `json:"alert_threshold"`
	ObservedAt      time.Time `json:"observed_at"`
}

type TelemetryAlertInput struct {
	TelemetryJobID string    `json:"telemetry_job_id"`
	Kind           string    `json:"kind"`
	Reason         string    `json:"reason"`
	DueAt          time.Time `json:"due_at"`
}

type AuditInput struct {
	RequestID               string
	GroundStationOperatorID *string
	ObjectType              string
	ObjectID                string
	Action                  string
	Outcome                 string
	Detail                  []byte
}

type Repository interface {
	InTx(context.Context, func(Repository) error) error
	CreateMission(context.Context, *domain.Mission) error
	GetMission(context.Context, string) (domain.Mission, error)
	AdvanceMission(context.Context, string, domain.MissionStatus, int64) error
	CreateSatellite(context.Context, SatelliteInput) (string, error)
	CreateTelemetryJob(context.Context, TelemetryJobInput) (domain.TelemetryJob, error)
	GetTelemetryJob(context.Context, string) (domain.TelemetryJob, error)
	MoveTelemetryJob(context.Context, string, domain.TelemetryJobStatus, int64, time.Time) error
	RecordLinkHandoff(context.Context, LinkHandoffInput) error
	CreateCommandWindow(context.Context, CommandWindowInput) (string, error)
	AttachTelemetryJobs(context.Context, string, []string) error
	CreateTelemetryReading(context.Context, TelemetryReadingInput) (string, error)
	ReviewTelemetryReadingRecord(context.Context, string, bool, int64, time.Time) error
	CreateTelemetryAlert(context.Context, TelemetryAlertInput) (string, error)
	ListTelemetryJobs(context.Context, int, int, string, domain.TelemetryJobStatus) (Page, error)
	DueTelemetryAlerts(context.Context, time.Time, int) ([]TelemetryAlertInput, error)
	WriteAudit(context.Context, AuditInput) error
	Close() error
}
