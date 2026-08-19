package httpapi

import (
	"net/http"
	"time"

	"manuscript-conservation/internal/domain"
	"manuscript-conservation/internal/repository"
)

type assignmentRequest struct {
	ProjectID     string    `json:"project_id"`
	ManuscriptID  string    `json:"manuscript_id"`
	ConservatorID string    `json:"conservator_id"`
	StartsAt      time.Time `json:"starts_at"`
	EndsAt        time.Time `json:"ends_at"`
}

func (a *API) createAssignment(w http.ResponseWriter, r *http.Request) {
	var in assignmentRequest
	if !decode(w, r, &in) {
		return
	}
	conservator, err := a.service.LoadConservator(r.Context(), in.ConservatorID)
	if err != nil {
		writeError(w, err)
		return
	}
	assignment := repository.NewAssignment(in.ProjectID, in.ManuscriptID, in.ConservatorID, in.StartsAt, in.EndsAt)
	if err := a.service.AssignManuscript(r.Context(), meta(r), assignment, conservator); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, assignment)
}

type assignmentAdvanceRequest struct {
	Status  string `json:"status"`
	Version int64  `json:"version"`
}

func (a *API) advanceAssignment(w http.ResponseWriter, r *http.Request) {
	var in assignmentAdvanceRequest
	if !decode(w, r, &in) {
		return
	}
	if in.Status != "active" && in.Status != "completed" && in.Status != "cancelled" {
		writeError(w, domain.ErrConflict)
		return
	}
	if err := a.service.AdvanceAssignment(r.Context(), meta(r), r.PathValue("id"), in.Status, in.Version); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": in.Status})
}
