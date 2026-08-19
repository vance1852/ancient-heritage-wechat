package httpapi

import (
	"net/http"
	"strconv"

	"manuscript-conservation/internal/domain"
)

type conservatorRequest struct {
	Name string                 `json:"name"`
	Role domain.ConservatorRole `json:"role"`
}

func (a *API) createConservator(w http.ResponseWriter, r *http.Request) {
	var in conservatorRequest
	if !decode(w, r, &in) {
		return
	}
	conservator, err := a.service.RegisterConservator(r.Context(), meta(r), in.Name, in.Role)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, conservator)
}

func (a *API) projectProgress(w http.ResponseWriter, r *http.Request) {
	progress, err := a.service.ConservationProjectProgress(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, progress)
}

func (a *API) projectBatchVersion(w http.ResponseWriter, r *http.Request) (int64, bool) {
	version, err := strconv.ParseInt(r.URL.Query().Get("version"), 10, 64)
	if err != nil || version < 1 {
		writeError(w, domain.ErrConflict)
		return 0, false
	}
	return version, true
}

func (a *API) startTreatmentBatch(w http.ResponseWriter, r *http.Request) {
	a.changeTreatmentBatch(w, r, "start")
}
func (a *API) completeTreatmentBatch(w http.ResponseWriter, r *http.Request) {
	a.changeTreatmentBatch(w, r, "complete")
}
func (a *API) cancelTreatmentBatch(w http.ResponseWriter, r *http.Request) {
	a.changeTreatmentBatch(w, r, "cancel")
}

func (a *API) changeTreatmentBatch(w http.ResponseWriter, r *http.Request, action string) {
	version, ok := a.projectBatchVersion(w, r)
	if !ok {
		return
	}
	var err error
	switch action {
	case "start":
		err = a.service.StartTreatmentBatch(r.Context(), meta(r), r.PathValue("id"), version)
	case "complete":
		err = a.service.CompleteTreatmentBatch(r.Context(), meta(r), r.PathValue("id"), version)
	case "cancel":
		err = a.service.CancelTreatmentBatch(r.Context(), meta(r), r.PathValue("id"), version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": action})
}
