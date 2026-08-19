package httpapi

import (
	"encoding/json"
	"testing"
	"time"

	"manuscript-conservation/internal/repository"
)

func TestRepositoryInputsDecodePublicJSONFields(t *testing.T) {
	observedAt := "2026-08-18T09:00:00Z"

	var task repository.TreatmentTaskInput
	decodeContractJSON(t, `{"project_id":"project-1","manuscript_id":"manuscript-1","task_code":"S-1","expires_at":"2026-08-18T10:00:00Z"}`, &task)
	if task.ProjectID != "project-1" || task.ManuscriptID != "manuscript-1" || task.TaskCode != "S-1" || task.ExpiresAt.IsZero() {
		t.Fatalf("task input = %+v", task)
	}

	var projectBatch projectBatchRequest
	decodeContractJSON(t, `{"code":"ROUND-1","method":"evening-manuscript","capacity":2,"treatment_task_ids":["task-1"]}`, &projectBatch)
	if projectBatch.Code != "ROUND-1" || projectBatch.Method != "evening-manuscript" || projectBatch.Capacity != 2 || len(projectBatch.TreatmentTaskIDs) != 1 {
		t.Fatalf("projectBatch input = %+v", projectBatch)
	}

	var condition_record repository.ConditionObservationInput
	decodeContractJSON(t, `{"treatment_task_id":"task-1","treatment_batch_id":"round-1","recorded_by":"condition_recordOperator-1","risk_score":2.5,"scale":"manuscript-risk","alert_threshold":5,"observed_at":"`+observedAt+`"}`, &condition_record)
	if condition_record.TreatmentTaskID != "task-1" || condition_record.TreatmentBatchID != "round-1" || condition_record.RecorderID != "condition_recordOperator-1" || condition_record.ObservedAt.IsZero() {
		t.Fatalf("condition_record input = %+v", condition_record)
	}

	var safety_alert repository.PreservationAlertInput
	decodeContractJSON(t, `{"treatment_task_id":"task-1","kind":"repeat_manuscript","reason":"verification","due_at":"2026-08-18T11:00:00Z"}`, &safety_alert)
	if safety_alert.TreatmentTaskID != "task-1" || safety_alert.Kind != "repeat_manuscript" || safety_alert.DueAt.IsZero() {
		t.Fatalf("safety_alert input = %+v", safety_alert)
	}

	if condition_record.ObservedAt.Format(time.RFC3339) != observedAt {
		t.Fatalf("observed_at = %s", condition_record.ObservedAt.Format(time.RFC3339))
	}
}

func decodeContractJSON(t *testing.T, value string, destination any) {
	t.Helper()
	if err := json.Unmarshal([]byte(value), destination); err != nil {
		t.Fatal(err)
	}
}
