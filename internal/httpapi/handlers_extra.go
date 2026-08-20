package httpapi

import (
	"net/http"
	"strconv"

	"satlink-command-center/internal/domain"
)

type ground_station_operatorRequest struct {
	Name string                           `json:"name"`
	Role domain.GroundStationOperatorRole `json:"role"`
}

func (a *API) createGroundStationOperator(w http.ResponseWriter, r *http.Request) {
	var in ground_station_operatorRequest
	if !decode(w, r, &in) {
		return
	}
	ground_station_operator, err := a.service.RegisterGroundStationOperator(r.Context(), meta(r), in.Name, in.Role)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, ground_station_operator)
}

func (a *API) missionProgress(w http.ResponseWriter, r *http.Request) {
	progress, err := a.service.MissionProgress(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, progress)
}

func (a *API) command_windowVersion(w http.ResponseWriter, r *http.Request) (int64, bool) {
	version, err := strconv.ParseInt(r.URL.Query().Get("version"), 10, 64)
	if err != nil || version < 1 {
		writeError(w, domain.ErrConflict)
		return 0, false
	}
	return version, true
}

func (a *API) startCommandWindow(w http.ResponseWriter, r *http.Request) {
	a.changeCommandWindow(w, r, "start")
}
func (a *API) completeCommandWindow(w http.ResponseWriter, r *http.Request) {
	a.changeCommandWindow(w, r, "complete")
}
func (a *API) cancelCommandWindow(w http.ResponseWriter, r *http.Request) {
	a.changeCommandWindow(w, r, "cancel")
}

func (a *API) changeCommandWindow(w http.ResponseWriter, r *http.Request, action string) {
	version, ok := a.command_windowVersion(w, r)
	if !ok {
		return
	}
	var err error
	switch action {
	case "start":
		err = a.service.StartCommandWindow(r.Context(), meta(r), r.PathValue("id"), version)
	case "complete":
		err = a.service.CompleteCommandWindow(r.Context(), meta(r), r.PathValue("id"), version)
	case "cancel":
		err = a.service.CancelCommandWindow(r.Context(), meta(r), r.PathValue("id"), version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": action})
}
