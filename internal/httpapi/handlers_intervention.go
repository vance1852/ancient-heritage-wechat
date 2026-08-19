package httpapi

import (
	"net/http"

	"manuscript-conservation/internal/repository"
)

func (a *API) openPreservationAlert(w http.ResponseWriter, r *http.Request) {
	var in repository.PreservationAlertInput
	if !decode(w, r, &in) {
		return
	}
	id, err := a.service.OpenPreservationAlert(r.Context(), meta(r), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (a *API) closePreservationAlert(w http.ResponseWriter, r *http.Request) {
	if err := a.service.ClosePreservationAlert(r.Context(), meta(r), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "closed"})
}

func (a *API) startPreservationAlert(w http.ResponseWriter, r *http.Request) {
	if err := a.service.MarkPreservationAlertInProgress(r.Context(), meta(r), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "in_progress"})
}
