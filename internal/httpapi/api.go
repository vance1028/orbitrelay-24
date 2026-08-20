package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"satlink-command-center/internal/console"
	"satlink-command-center/internal/domain"
	"satlink-command-center/internal/repository"
	"satlink-command-center/internal/service"
)

type API struct {
	service      *service.Service
	ready        func(context.Context) error
	consoleStore *console.Store
}

func New(svc *service.Service, ready func(context.Context) error) *API {
	return &API{service: svc, ready: ready}
}

func (a *API) WithConsole(store *console.Store) *API {
	a.consoleStore = store
	return a
}

func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.health)
	mux.HandleFunc("GET /readyz", a.readyz)
	mux.HandleFunc("POST /v1/cases", a.createMission)
	mux.HandleFunc("POST /v1/cases/{id}/schedule", a.scheduleMission)
	mux.HandleFunc("POST /v1/cases/{id}/activate", a.activateMission)
	mux.HandleFunc("POST /v1/cases/{id}/close", a.closeMission)
	mux.HandleFunc("GET /v1/cases/{id}/progress", a.missionProgress)
	mux.HandleFunc("GET /v1/cases", a.listMissions)
	mux.HandleFunc("GET /v1/cases/{id}/satellites", a.listMissionSatellites)
	mux.HandleFunc("GET /v1/cases/{id}/report", a.complianceReport)
	mux.HandleFunc("POST /v1/ground_station_operators", a.createGroundStationOperator)
	mux.HandleFunc("GET /v1/ground_station_operators", a.listGroundStationOperators)
	mux.HandleFunc("POST /v1/ground_station_operators/{id}/rename", a.renameGroundStationOperator)
	mux.HandleFunc("POST /v1/assignments", a.createAssignment)
	mux.HandleFunc("POST /v1/assignments/{id}/advance", a.advanceAssignment)
	mux.HandleFunc("POST /v1/telemetry_jobs", a.createTelemetryJob)
	mux.HandleFunc("POST /v1/telemetry_jobs/{id}/complete", a.completeTelemetryJob)
	mux.HandleFunc("POST /v1/telemetry_jobs/{id}/link_handoff", a.transferTelemetryJob)
	mux.HandleFunc("POST /v1/telemetry_jobs/{id}/accept", a.acceptTelemetryJob)
	mux.HandleFunc("POST /v1/telemetry_jobs/{id}/archive", a.archiveTelemetryJob)
	mux.HandleFunc("GET /v1/telemetry_jobs", a.listTelemetryJobs)
	mux.HandleFunc("POST /v1/command_windows", a.createCommandWindow)
	mux.HandleFunc("POST /v1/command_windows/{id}/start", a.startCommandWindow)
	mux.HandleFunc("POST /v1/command_windows/{id}/complete", a.completeCommandWindow)
	mux.HandleFunc("POST /v1/command_windows/{id}/cancel", a.cancelCommandWindow)
	mux.HandleFunc("POST /v1/telemetry_reading", a.submitTelemetryReading)
	mux.HandleFunc("POST /v1/telemetry_reading/{id}/review", a.reviewTelemetryReading)
	mux.HandleFunc("POST /v1/telemetry_alerts", a.openTelemetryAlert)
	mux.HandleFunc("POST /v1/telemetry_alerts/{id}/start", a.startTelemetryAlert)
	mux.HandleFunc("POST /v1/telemetry_alerts/{id}/close", a.closeTelemetryAlert)
	mux.HandleFunc("GET /v1/audit", a.queryAudit)
	mux.HandleFunc("GET /v1/audit/{object_type}/{object_id}", a.auditHistory)
	if a.consoleStore != nil {
		a.registerConsoleRoutes(mux)
	}
	return requestMiddleware(mux)
}

func (a *API) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "alive"})
}

func (a *API) readyz(w http.ResponseWriter, r *http.Request) {
	if a.ready != nil {
		if err := a.ready(r.Context()); err != nil {
			writeError(w, err)
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

type missionRequest struct {
	Code       string                      `json:"code"`
	Name       string                      `json:"name"`
	Timezone   string                      `json:"timezone"`
	StartsAt   time.Time                   `json:"starts_at"`
	EndsAt     time.Time                   `json:"ends_at"`
	CreatedBy  string                      `json:"created_by"`
	Satellites []repository.SatelliteInput `json:"satellites"`
}

func (a *API) createMission(w http.ResponseWriter, r *http.Request) {
	var in missionRequest
	if !decode(w, r, &in) {
		return
	}
	result, err := a.service.CreateMission(r.Context(), meta(r), service.CreateMissionRequest{Code: in.Code, Name: in.Name, Timezone: in.Timezone, StartsAt: in.StartsAt, EndsAt: in.EndsAt, CreatedBy: in.CreatedBy, Satellites: in.Satellites})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

type versionRequest struct {
	Version int64 `json:"version"`
}

func (a *API) scheduleMission(w http.ResponseWriter, r *http.Request) {
	a.advanceMission(w, r, domain.MissionScheduled)
}
func (a *API) activateMission(w http.ResponseWriter, r *http.Request) {
	a.advanceMission(w, r, domain.MissionActive)
}
func (a *API) closeMission(w http.ResponseWriter, r *http.Request) {
	a.advanceMission(w, r, domain.MissionClosed)
}

func (a *API) advanceMission(w http.ResponseWriter, r *http.Request, next domain.MissionStatus) {
	var in versionRequest
	if !decode(w, r, &in) {
		return
	}
	var err error
	switch next {
	case domain.MissionScheduled:
		err = a.service.ScheduleMission(r.Context(), meta(r), r.PathValue("id"), in.Version)
	case domain.MissionActive:
		err = a.service.ActivateMission(r.Context(), meta(r), r.PathValue("id"), in.Version)
	case domain.MissionClosed:
		err = a.service.CloseMission(r.Context(), meta(r), r.PathValue("id"), in.Version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(next)})
}

func (a *API) createTelemetryJob(w http.ResponseWriter, r *http.Request) {
	var in repository.TelemetryJobInput
	if !decode(w, r, &in) {
		return
	}
	result, err := a.service.CreateTelemetryJob(r.Context(), meta(r), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (a *API) completeTelemetryJob(w http.ResponseWriter, r *http.Request) {
	a.moveTelemetryJob(w, r, domain.TelemetryJobCompleted)
}

func (a *API) archiveTelemetryJob(w http.ResponseWriter, r *http.Request) {
	a.moveTelemetryJob(w, r, domain.TelemetryJobArchived)
}

func (a *API) moveTelemetryJob(w http.ResponseWriter, r *http.Request, next domain.TelemetryJobStatus) {
	var in versionRequest
	if !decode(w, r, &in) {
		return
	}
	var err error
	if next == domain.TelemetryJobCompleted {
		err = a.service.CompleteTelemetryJob(r.Context(), meta(r), r.PathValue("id"), in.Version)
	} else {
		err = a.service.ArchiveTelemetryJob(r.Context(), meta(r), r.PathValue("id"), in.Version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(next)})
}

func (a *API) transferTelemetryJob(w http.ResponseWriter, r *http.Request) {
	a.link_handoff(w, r, domain.TelemetryJobLinkHandoffPending)
}

func (a *API) acceptTelemetryJob(w http.ResponseWriter, r *http.Request) {
	a.link_handoff(w, r, domain.TelemetryJobAccepted)
}

type link_handoffRequest struct {
	From       *string   `json:"from_operator"`
	To         string    `json:"to_operator"`
	Location   string    `json:"location"`
	RecordedAt time.Time `json:"recorded_at"`
	Note       string    `json:"note"`
	Version    int64     `json:"version"`
}

func (a *API) link_handoff(w http.ResponseWriter, r *http.Request, next domain.TelemetryJobStatus) {
	var in link_handoffRequest
	if !decode(w, r, &in) {
		return
	}
	if in.RecordedAt.IsZero() {
		in.RecordedAt = time.Now().UTC()
	}
	input := repository.LinkHandoffInput{TelemetryJobID: r.PathValue("id"), From: in.From, To: in.To, Location: in.Location, RecordedAt: in.RecordedAt, Note: in.Note}
	var err error
	if next == domain.TelemetryJobLinkHandoffPending {
		err = a.service.LinkHandoffChecked(r.Context(), meta(r), input, in.Version)
	} else {
		err = a.service.AcceptChecked(r.Context(), meta(r), input, in.Version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(next)})
}

func (a *API) listTelemetryJobs(w http.ResponseWriter, r *http.Request) {
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	page, err := a.service.ListTelemetryJobs(r.Context(), offset, limit, r.URL.Query().Get("mission_id"), domain.TelemetryJobStatus(r.URL.Query().Get("status")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

type command_windowRequest struct {
	repository.CommandWindowInput
	TelemetryJobIDs []string `json:"telemetry_job_ids"`
}

func (a *API) createCommandWindow(w http.ResponseWriter, r *http.Request) {
	var in command_windowRequest
	if !decode(w, r, &in) {
		return
	}
	id, err := a.service.CreateCommandWindow(r.Context(), meta(r), in.CommandWindowInput, append([]string(nil), in.TelemetryJobIDs...))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (a *API) submitTelemetryReading(w http.ResponseWriter, r *http.Request) {
	var in repository.TelemetryReadingInput
	if !decode(w, r, &in) {
		return
	}
	id, err := a.service.SubmitTelemetryReading(r.Context(), meta(r), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

type reviewRequest struct {
	TelemetryJobID          string `json:"telemetry_job_id"`
	Accepted                bool   `json:"accepted"`
	TelemetryReadingVersion int64  `json:"telemetry_reading_version"`
	TelemetryJobVersion     int64  `json:"task_version"`
}

func (a *API) reviewTelemetryReading(w http.ResponseWriter, r *http.Request) {
	var in reviewRequest
	if !decode(w, r, &in) {
		return
	}
	err := a.service.ReviewTelemetryReading(r.Context(), meta(r), r.PathValue("id"), in.TelemetryJobID, in.Accepted, in.TelemetryReadingVersion, in.TelemetryJobVersion)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "reviewed"})
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		writeError(w, fmt.Errorf("invalid json: %w", domain.ErrConflict))
		return false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeError(w, fmt.Errorf("request body must contain one json value: %w", domain.ErrConflict))
		return false
	}
	return true
}

func meta(r *http.Request) service.RequestMeta {
	ground_station_operator := strings.TrimSpace(r.Header.Get("X-GroundStationOperator-ID"))
	var ground_station_operatorID *string
	if _, err := uuid.Parse(ground_station_operator); err == nil {
		ground_station_operatorID = &ground_station_operator
	}
	return service.RequestMeta{RequestID: requestID(r.Context()), GroundStationOperatorID: ground_station_operatorID}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := "internal_error"
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status, code = http.StatusNotFound, "not_found"
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrInvalidTransition):
		status, code = http.StatusConflict, "conflict"
	case errors.Is(err, domain.ErrCapacityExceeded):
		status, code = http.StatusUnprocessableEntity, "capacity_exceeded"
	case errors.Is(err, domain.ErrExpired):
		status, code = http.StatusUnprocessableEntity, "expired"
	}
	writeJSON(w, status, map[string]string{"code": code, "message": err.Error(), "request_id": requestIDFromWriter(w)})
}

func requestIDFromWriter(w http.ResponseWriter) string { return w.Header().Get("X-Request-ID") }
