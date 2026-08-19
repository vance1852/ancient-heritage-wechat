package httpapi

import (
	"net/http"

	"manuscript-conservation/internal/domain"
)

func (a *API) listConservators(w http.ResponseWriter, r *http.Request) {
	items, total, err := a.service.ListConservators(r.Context(), domain.ConservatorRole(r.URL.Query().Get("role")), 50, 0)
	if err != nil {
		writeError(w, err)
		return
	}
	writeData(w, http.StatusOK, map[string]any{"items": items, "total": total})
}

type renameConservatorRequest struct {
	Name string `json:"name"`
}

func (a *API) renameConservator(w http.ResponseWriter, r *http.Request) {
	var in renameConservatorRequest
	if !decode(w, r, &in) {
		return
	}
	if err := a.service.RenameConservator(r.Context(), meta(r), r.PathValue("id"), in.Name); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "renamed"})
}
