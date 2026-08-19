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
	"manuscript-conservation/internal/console"
	"manuscript-conservation/internal/domain"
	"manuscript-conservation/internal/repository"
	"manuscript-conservation/internal/service"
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
	mux.HandleFunc("POST /v1/projects", a.createConservationProject)
	mux.HandleFunc("POST /v1/projects/{id}/schedule", a.scheduleConservationProject)
	mux.HandleFunc("POST /v1/projects/{id}/activate", a.activateConservationProject)
	mux.HandleFunc("POST /v1/projects/{id}/close", a.closeConservationProject)
	mux.HandleFunc("GET /v1/projects/{id}/progress", a.projectProgress)
	mux.HandleFunc("GET /v1/projects", a.listConservationProjects)
	mux.HandleFunc("GET /v1/projects/{id}/manuscripts", a.listConservationProjectManuscripts)
	mux.HandleFunc("GET /v1/projects/{id}/report", a.complianceReport)
	mux.HandleFunc("POST /v1/conservators", a.createConservator)
	mux.HandleFunc("GET /v1/conservators", a.listConservators)
	mux.HandleFunc("POST /v1/conservators/{id}/rename", a.renameConservator)
	mux.HandleFunc("POST /v1/assignments", a.createAssignment)
	mux.HandleFunc("POST /v1/assignments/{id}/advance", a.advanceAssignment)
	mux.HandleFunc("POST /v1/treatment_tasks", a.createTreatmentTask)
	mux.HandleFunc("POST /v1/treatment_tasks/{id}/complete", a.completeTreatmentTask)
	mux.HandleFunc("POST /v1/treatment_tasks/{id}/custody_transfer", a.transferTreatmentTask)
	mux.HandleFunc("POST /v1/treatment_tasks/{id}/accept", a.acceptTreatmentTask)
	mux.HandleFunc("POST /v1/treatment_tasks/{id}/archive", a.archiveTreatmentTask)
	mux.HandleFunc("GET /v1/treatment_tasks", a.listTreatmentTasks)
	mux.HandleFunc("POST /v1/treatment_batches", a.createTreatmentBatch)
	mux.HandleFunc("POST /v1/treatment_batches/{id}/start", a.startTreatmentBatch)
	mux.HandleFunc("POST /v1/treatment_batches/{id}/complete", a.completeTreatmentBatch)
	mux.HandleFunc("POST /v1/treatment_batches/{id}/cancel", a.cancelTreatmentBatch)
	mux.HandleFunc("POST /v1/condition_record", a.submitConditionObservation)
	mux.HandleFunc("POST /v1/condition_record/{id}/review", a.reviewConditionObservation)
	mux.HandleFunc("POST /v1/preservation_alerts", a.openPreservationAlert)
	mux.HandleFunc("POST /v1/preservation_alerts/{id}/start", a.startPreservationAlert)
	mux.HandleFunc("POST /v1/preservation_alerts/{id}/close", a.closePreservationAlert)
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

type projectRequest struct {
	Code        string                       `json:"code"`
	Name        string                       `json:"name"`
	Timezone    string                       `json:"timezone"`
	StartsAt    time.Time                    `json:"starts_at"`
	EndsAt      time.Time                    `json:"ends_at"`
	CreatedBy   string                       `json:"created_by"`
	Manuscripts []repository.ManuscriptInput `json:"manuscripts"`
}

func (a *API) createConservationProject(w http.ResponseWriter, r *http.Request) {
	var in projectRequest
	if !decode(w, r, &in) {
		return
	}
	result, err := a.service.CreateConservationProject(r.Context(), meta(r), service.CreateConservationProjectRequest{Code: in.Code, Name: in.Name, Timezone: in.Timezone, StartsAt: in.StartsAt, EndsAt: in.EndsAt, CreatedBy: in.CreatedBy, Manuscripts: in.Manuscripts})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

type versionRequest struct {
	Version int64 `json:"version"`
}

func (a *API) scheduleConservationProject(w http.ResponseWriter, r *http.Request) {
	a.advanceConservationProject(w, r, domain.ConservationProjectScheduled)
}
func (a *API) activateConservationProject(w http.ResponseWriter, r *http.Request) {
	a.advanceConservationProject(w, r, domain.ConservationProjectActive)
}
func (a *API) closeConservationProject(w http.ResponseWriter, r *http.Request) {
	a.advanceConservationProject(w, r, domain.ConservationProjectClosed)
}

func (a *API) advanceConservationProject(w http.ResponseWriter, r *http.Request, next domain.ConservationProjectStatus) {
	var in versionRequest
	if !decode(w, r, &in) {
		return
	}
	var err error
	switch next {
	case domain.ConservationProjectScheduled:
		err = a.service.ScheduleConservationProject(r.Context(), meta(r), r.PathValue("id"), in.Version)
	case domain.ConservationProjectActive:
		err = a.service.ActivateConservationProject(r.Context(), meta(r), r.PathValue("id"), in.Version)
	case domain.ConservationProjectClosed:
		err = a.service.CloseConservationProject(r.Context(), meta(r), r.PathValue("id"), in.Version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(next)})
}

func (a *API) createTreatmentTask(w http.ResponseWriter, r *http.Request) {
	var in repository.TreatmentTaskInput
	if !decode(w, r, &in) {
		return
	}
	result, err := a.service.CreateTreatmentTask(r.Context(), meta(r), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (a *API) completeTreatmentTask(w http.ResponseWriter, r *http.Request) {
	a.moveTreatmentTask(w, r, domain.TreatmentTaskCompleted)
}

func (a *API) archiveTreatmentTask(w http.ResponseWriter, r *http.Request) {
	a.moveTreatmentTask(w, r, domain.TreatmentTaskArchived)
}

func (a *API) moveTreatmentTask(w http.ResponseWriter, r *http.Request, next domain.TreatmentTaskStatus) {
	var in versionRequest
	if !decode(w, r, &in) {
		return
	}
	var err error
	if next == domain.TreatmentTaskCompleted {
		err = a.service.CompleteTreatmentTask(r.Context(), meta(r), r.PathValue("id"), in.Version)
	} else {
		err = a.service.ArchiveTreatmentTask(r.Context(), meta(r), r.PathValue("id"), in.Version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(next)})
}

func (a *API) transferTreatmentTask(w http.ResponseWriter, r *http.Request) {
	a.custody_transfer(w, r, domain.TreatmentTaskCustodyTransferPending)
}

func (a *API) acceptTreatmentTask(w http.ResponseWriter, r *http.Request) {
	a.custody_transfer(w, r, domain.TreatmentTaskAccepted)
}

type custody_transferRequest struct {
	From       *string   `json:"from_conservator"`
	To         string    `json:"to_conservator"`
	Location   string    `json:"location"`
	RecordedAt time.Time `json:"recorded_at"`
	Note       string    `json:"note"`
	Version    int64     `json:"version"`
}

func (a *API) custody_transfer(w http.ResponseWriter, r *http.Request, next domain.TreatmentTaskStatus) {
	var in custody_transferRequest
	if !decode(w, r, &in) {
		return
	}
	if in.RecordedAt.IsZero() {
		in.RecordedAt = time.Now().UTC()
	}
	input := repository.CustodyTransferInput{TreatmentTaskID: r.PathValue("id"), From: in.From, To: in.To, Location: in.Location, RecordedAt: in.RecordedAt, Note: in.Note}
	var err error
	if next == domain.TreatmentTaskCustodyTransferPending {
		err = a.service.CustodyTransferChecked(r.Context(), meta(r), input, in.Version)
	} else {
		err = a.service.AcceptChecked(r.Context(), meta(r), input, in.Version)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": string(next)})
}

func (a *API) listTreatmentTasks(w http.ResponseWriter, r *http.Request) {
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	page, err := a.service.ListTreatmentTasks(r.Context(), offset, limit, r.URL.Query().Get("project_id"), domain.TreatmentTaskStatus(r.URL.Query().Get("status")))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

type projectBatchRequest struct {
	repository.TreatmentBatchInput
	TreatmentTaskIDs []string `json:"treatment_task_ids"`
}

func (a *API) createTreatmentBatch(w http.ResponseWriter, r *http.Request) {
	var in projectBatchRequest
	if !decode(w, r, &in) {
		return
	}
	id, err := a.service.CreateTreatmentBatch(r.Context(), meta(r), in.TreatmentBatchInput, append([]string(nil), in.TreatmentTaskIDs...))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (a *API) submitConditionObservation(w http.ResponseWriter, r *http.Request) {
	var in repository.ConditionObservationInput
	if !decode(w, r, &in) {
		return
	}
	id, err := a.service.SubmitConditionObservation(r.Context(), meta(r), in)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

type reviewRequest struct {
	TreatmentTaskID             string `json:"treatment_task_id"`
	Accepted                    bool   `json:"accepted"`
	ConditionObservationVersion int64  `json:"condition_record_version"`
	TreatmentTaskVersion        int64  `json:"task_version"`
}

func (a *API) reviewConditionObservation(w http.ResponseWriter, r *http.Request) {
	var in reviewRequest
	if !decode(w, r, &in) {
		return
	}
	err := a.service.ReviewConditionObservation(r.Context(), meta(r), r.PathValue("id"), in.TreatmentTaskID, in.Accepted, in.ConditionObservationVersion, in.TreatmentTaskVersion)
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
	conservator := strings.TrimSpace(r.Header.Get("X-Conservator-ID"))
	var conservatorID *string
	if _, err := uuid.Parse(conservator); err == nil {
		conservatorID = &conservator
	}
	return service.RequestMeta{RequestID: requestID(r.Context()), ConservatorID: conservatorID}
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
