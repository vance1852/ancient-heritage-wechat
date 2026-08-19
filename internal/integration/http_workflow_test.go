package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"manuscript-conservation/internal/domain"
	"manuscript-conservation/internal/httpapi"
	"manuscript-conservation/internal/repository"
	"manuscript-conservation/internal/service"
)

func apiRequest(t *testing.T, handler http.Handler, method, path string, body any, conservatorID string, wantStatus int, target any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", "http-contract")
	if conservatorID != "" {
		req.Header.Set("X-Conservator-ID", conservatorID)
	}
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != wantStatus {
		t.Fatalf("%s %s status=%d want=%d body=%s", method, path, res.Code, wantStatus, res.Body.String())
	}
	if res.Header().Get("X-Request-ID") != "http-contract" {
		t.Fatalf("%s %s request id=%q", method, path, res.Header().Get("X-Request-ID"))
	}
	if target != nil {
		if err := json.Unmarshal(res.Body.Bytes(), target); err != nil {
			t.Fatalf("%s %s decode response: %v body=%s", method, path, err, res.Body.String())
		}
	}
}

func createConservatorHTTP(t *testing.T, handler http.Handler, name string, role domain.ConservatorRole) domain.Conservator {
	t.Helper()
	var conservator domain.Conservator
	apiRequest(t, handler, http.MethodPost, "/v1/conservators", map[string]any{"name": name, "role": role}, "", http.StatusCreated, &conservator)
	if conservator.ID == "" || conservator.Role != role {
		t.Fatalf("conservator=%+v", conservator)
	}
	return conservator
}

func TestHTTPWorkflowCoversPublicBackendRoutes(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	now := time.Now().UTC().Truncate(time.Second)
	svc := service.New(repository.NewPostgres(pool)).WithClock(func() time.Time { return now })
	handler := httpapi.New(svc, pool.Ping).Handler()

	apiRequest(t, handler, http.MethodGet, "/healthz", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/readyz", nil, "", http.StatusOK, nil)

	field := createConservatorHTTP(t, handler, "ManuscriptOperator Lin", domain.RoleManuscriptOperator)
	condition_recordOperator := createConservatorHTTP(t, handler, "ConditionRecordOperator Zhao", domain.RoleConditionRecordOperator)
	reviewer := createConservatorHTTP(t, handler, "Safety Reviewer Chen", domain.RoleQualityReviewer)
	apiRequest(t, handler, http.MethodPost, "/v1/conservators/"+field.ID+"/rename", map[string]any{"name": "Senior ManuscriptOperator Lin"}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/v1/conservators?role=manuscript_conservator", nil, "", http.StatusOK, nil)

	request := map[string]any{
		"code": "HTTP-PLAN", "name": "HTTP workflow", "timezone": "UTC",
		"starts_at": now.Add(-time.Minute), "ends_at": now.Add(24 * time.Hour), "created_by": field.ID,
		"manuscripts": []map[string]any{{"code": "MANUSCRIPT-01", "room_label": "A-101", "required_tasks": 2}},
	}
	var project service.CreateConservationProjectResponse
	apiRequest(t, handler, http.MethodPost, "/v1/projects", request, field.ID, http.StatusCreated, &project)
	if project.ConservationProject.ID == "" || len(project.ManuscriptIDs) != 1 {
		t.Fatalf("project=%+v", project)
	}
	projectID, manuscriptID := project.ConservationProject.ID, project.ManuscriptIDs[0]
	apiRequest(t, handler, http.MethodGet, "/v1/projects?search=HTTP", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/v1/projects/"+projectID+"/manuscripts", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/projects/"+projectID+"/schedule", map[string]any{"version": 1}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/projects/"+projectID+"/activate", map[string]any{"version": 2}, field.ID, http.StatusOK, nil)

	var assignment domain.Assignment
	apiRequest(t, handler, http.MethodPost, "/v1/assignments", map[string]any{
		"project_id": projectID, "manuscript_id": manuscriptID, "conservator_id": field.ID,
		"starts_at": now.Add(-time.Minute), "ends_at": now.Add(time.Hour),
	}, field.ID, http.StatusCreated, &assignment)
	apiRequest(t, handler, http.MethodPost, "/v1/assignments/"+assignment.ID+"/advance", map[string]any{"status": "active", "version": 1}, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/assignments/"+assignment.ID+"/advance", map[string]any{"status": "completed", "version": 2}, field.ID, http.StatusOK, nil)

	createTreatmentTask := func(code string) domain.TreatmentTask {
		var task domain.TreatmentTask
		apiRequest(t, handler, http.MethodPost, "/v1/treatment_tasks", map[string]any{
			"project_id": projectID, "manuscript_id": manuscriptID, "task_code": code, "expires_at": now.Add(12 * time.Hour),
		}, field.ID, http.StatusCreated, &task)
		apiRequest(t, handler, http.MethodPost, "/v1/treatment_tasks/"+task.ID+"/complete", map[string]any{"version": 1}, field.ID, http.StatusOK, nil)
		apiRequest(t, handler, http.MethodPost, "/v1/treatment_tasks/"+task.ID+"/custody_transfer", map[string]any{
			"to_conservator": field.ID, "location": "A-101", "recorded_at": now, "version": 2,
		}, field.ID, http.StatusOK, nil)
		apiRequest(t, handler, http.MethodPost, "/v1/treatment_tasks/"+task.ID+"/accept", map[string]any{
			"from_conservator": field.ID, "to_conservator": condition_recordOperator.ID, "location": "East manuscript station", "recorded_at": now.Add(time.Minute), "version": 3,
		}, condition_recordOperator.ID, http.StatusOK, nil)
		return task
	}

	first := createTreatmentTask("HTTP-TASK-01")
	apiRequest(t, handler, http.MethodGet, "/v1/treatment_tasks?project_id="+projectID+"&status=accepted", nil, "", http.StatusOK, nil)
	var projectBatch map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/treatment_batches", map[string]any{
		"code": "HTTP-ROUND-01", "method": "evening-manuscript", "capacity": 1, "treatment_task_ids": []string{first.ID},
	}, condition_recordOperator.ID, http.StatusCreated, &projectBatch)
	projectBatchID := projectBatch["id"]
	apiRequest(t, handler, http.MethodPost, "/v1/treatment_batches/"+projectBatchID+"/start?version=1", nil, condition_recordOperator.ID, http.StatusOK, nil)
	var condition_record map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/condition_record", map[string]any{
		"treatment_task_id": first.ID, "treatment_batch_id": projectBatchID, "recorded_by": condition_recordOperator.ID,
		"risk_score": 3.5, "scale": "manuscript-risk", "alert_threshold": 5.0, "observed_at": now,
	}, condition_recordOperator.ID, http.StatusCreated, &condition_record)
	apiRequest(t, handler, http.MethodPost, "/v1/condition_record/"+condition_record["id"]+"/review", map[string]any{
		"treatment_task_id": first.ID, "accepted": true, "condition_record_version": 1, "task_version": 5,
	}, reviewer.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/treatment_batches/"+projectBatchID+"/complete?version=2", nil, condition_recordOperator.ID, http.StatusOK, nil)

	var safety_alert map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/preservation_alerts", map[string]any{
		"treatment_task_id": first.ID, "kind": "close_record", "reason": "scheduled record closure", "due_at": now.Add(time.Hour),
	}, field.ID, http.StatusCreated, &safety_alert)
	apiRequest(t, handler, http.MethodPost, "/v1/preservation_alerts/"+safety_alert["id"]+"/start", nil, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/preservation_alerts/"+safety_alert["id"]+"/close", nil, field.ID, http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/treatment_tasks/"+first.ID+"/archive", map[string]any{"version": 6}, field.ID, http.StatusOK, nil)

	second := createTreatmentTask("HTTP-TASK-02")
	var cancelTreatmentBatch map[string]string
	apiRequest(t, handler, http.MethodPost, "/v1/treatment_batches", map[string]any{
		"code": "HTTP-ROUND-02", "method": "evening-manuscript", "capacity": 1, "treatment_task_ids": []string{second.ID},
	}, condition_recordOperator.ID, http.StatusCreated, &cancelTreatmentBatch)
	apiRequest(t, handler, http.MethodPost, "/v1/treatment_batches/"+cancelTreatmentBatch["id"]+"/cancel?version=1", nil, condition_recordOperator.ID, http.StatusOK, nil)
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM treatment_tasks WHERE id=$1`, second.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != string(domain.TreatmentTaskAccepted) {
		t.Fatalf("cancelled projectBatch left task status=%s", status)
	}
	var collected int
	if err := pool.QueryRow(ctx, `SELECT completed_tasks FROM manuscripts WHERE id=$1`, manuscriptID).Scan(&collected); err != nil {
		t.Fatal(err)
	}
	if collected != 2 {
		t.Fatalf("manuscript completed_tasks=%d want=2", collected)
	}

	apiRequest(t, handler, http.MethodGet, "/v1/projects/"+projectID+"/progress", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, "/v1/projects/"+projectID+"/report", nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodGet, fmt.Sprintf("/v1/audit/manuscript_task/%s?limit=20", first.ID), nil, "", http.StatusOK, nil)
	apiRequest(t, handler, http.MethodPost, "/v1/projects/"+projectID+"/close", map[string]any{"version": 3}, field.ID, http.StatusOK, nil)
}
