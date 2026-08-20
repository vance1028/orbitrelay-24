package httpapi

import (
	"net/http"

	"satlink-command-center/internal/domain"
)

func (a *API) listGroundStationOperators(w http.ResponseWriter, r *http.Request) {
	items, total, err := a.service.ListGroundStationOperators(r.Context(), domain.GroundStationOperatorRole(r.URL.Query().Get("role")), 50, 0)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"items": items, "total": total})
}

type renameGroundStationOperatorRequest struct {
	Name string `json:"name"`
}

func (a *API) renameGroundStationOperator(w http.ResponseWriter, r *http.Request) {
	var in renameGroundStationOperatorRequest
	if !decode(w, r, &in) {
		return
	}
	if err := a.service.RenameGroundStationOperator(r.Context(), meta(r), r.PathValue("id"), in.Name); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "renamed"})
}
