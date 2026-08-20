package httpapi

import (
	"net/http"

	"satlink-command-center/internal/repository"
)

func (a *API) openTelemetryAlert(w http.ResponseWriter, r *http.Request) {
	var in repository.TelemetryAlertInput
	if !decode(w, r, &in) {
		return
	}
	id, err := a.service.OpenTelemetryAlert(r.Context(), meta(r), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (a *API) closeTelemetryAlert(w http.ResponseWriter, r *http.Request) {
	if err := a.service.CloseTelemetryAlert(r.Context(), meta(r), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "closed"})
}

func (a *API) startTelemetryAlert(w http.ResponseWriter, r *http.Request) {
	if err := a.service.MarkTelemetryAlertInProgress(r.Context(), meta(r), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "in_progress"})
}
