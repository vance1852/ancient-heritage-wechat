package domain

import (
	"errors"
	"testing"
	"time"
)

func TestConservatorRolesAndPermissions(t *testing.T) {
	cases := []struct {
		role       ConservatorRole
		permission Permission
		want       bool
	}{
		{RoleManuscriptOperator, PermissionTreatmentTaskComplete, true},
		{RoleManuscriptOperator, PermissionConditionObservationReview, false},
		{RoleConditionRecordOperator, PermissionConditionObservationRecord, true},
		{RoleQualityReviewer, PermissionConditionObservationReview, true},
		{RoleSafetySupervisor, PermissionPreservationAlertClose, true},
	}
	for _, tc := range cases {
		conservator := Conservator{ID: "op", Name: "Conservator", Role: tc.role}
		if got := conservator.Has(tc.permission); got != tc.want {
			t.Errorf("role=%s permission=%s got=%v want=%v", tc.role, tc.permission, got, tc.want)
		}
	}
}

func TestConservatorValidationRejectsUnknownRole(t *testing.T) {
	if err := (Conservator{ID: "op", Name: "Conservator", Role: "unknown"}).Validate(); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestAssignmentLifecycle(t *testing.T) {
	start := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	a := Assignment{ID: "a", ProjectID: "p", ManuscriptID: "s", ConservatorID: "o", StartsAt: start, EndsAt: start.Add(time.Hour), Status: "queued"}
	if err := a.Validate(); err != nil {
		t.Fatal(err)
	}
	if !a.CanMoveTo("active") || a.CanMoveTo("completed") {
		t.Fatal("assignment transition graph is wrong")
	}
	if a.ActiveAt(start) {
		t.Fatal("queued assignment is not active")
	}
	a.Status = "active"
	if !a.ActiveAt(start.Add(time.Minute)) {
		t.Fatal("active assignment not active in window")
	}
	if a.ActiveAt(start.Add(time.Hour)) {
		t.Fatal("end boundary should be inactive")
	}
}

func TestTreatmentTaskFilterAndSearch(t *testing.T) {
	treatment_tasks := []TreatmentTask{
		{ID: "2", ProjectID: "p", TaskCode: "S-002", Status: TreatmentTaskAccepted, ExpiresAt: time.Date(2026, 8, 20, 0, 0, 0, 0, time.UTC)},
		{ID: "1", ProjectID: "p", TaskCode: "S-001", Status: TreatmentTaskCompleted, ExpiresAt: time.Date(2026, 8, 19, 0, 0, 0, 0, time.UTC)},
		{ID: "3", ProjectID: "q", TaskCode: "S-003", Status: TreatmentTaskAccepted, ExpiresAt: time.Date(2026, 8, 18, 0, 0, 0, 0, time.UTC)},
	}
	request := SearchRequest{Filter: TreatmentTaskFilter{ProjectID: " p ", Search: "002"}, Sort: SortExpiry, Limit: 10}
	items := SearchTreatmentTasks(treatment_tasks, request)
	if len(items) != 1 || items[0].ID != "2" {
		t.Fatalf("search result = %+v", items)
	}
	if !(TreatmentTaskFilter{Status: TreatmentTaskAccepted}).Matches(treatment_tasks[0]) {
		t.Fatal("status filter did not match")
	}
}

func TestBulkValidationDetectsDuplicateAndExpiredInput(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	valid := []TreatmentTaskRequest{{ProjectID: "p", ManuscriptID: "s", TaskCode: "S-1", ExpiresAt: now.Add(time.Hour)}}
	if err := ValidateBulkRequests(valid, now); err != nil {
		t.Fatal(err)
	}
	duplicate := append(valid, valid[0])
	if err := ValidateBulkRequests(duplicate, now); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate error = %v", err)
	}
	expired := []TreatmentTaskRequest{{ProjectID: "p", ManuscriptID: "s", TaskCode: "S-2", ExpiresAt: now.Add(-time.Second)}}
	if err := ValidateBulkRequests(expired, now); !errors.Is(err, ErrExpired) {
		t.Fatalf("expired error = %v", err)
	}
}

func TestStateMachinesReachExpectedStates(t *testing.T) {
	projectStates := DefaultConservationProjectMachine().Reachable("draft")
	if len(projectStates) != 4 {
		t.Fatalf("project states = %v", projectStates)
	}
	if err := DefaultTreatmentTaskMachine().ValidatePath([]string{"queued", "completed", "custody_transfer_pending", "accepted", "in_progress", "rejected", "archived"}); err != nil {
		t.Fatal(err)
	}
	if err := DefaultTreatmentBatchMachine().ValidatePath([]string{"queued", "completed"}); err == nil {
		t.Fatal("invalid projectBatch path accepted")
	}
}

func TestConstraintSetAndRedaction(t *testing.T) {
	if err := (ConstraintSet{MaxTreatmentTasksPerTreatmentBatch: 2, MinimumRemainingTTL: time.Hour}).Validate(); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	task := TreatmentTask{Status: TreatmentTaskAccepted, ExpiresAt: now.Add(2 * time.Hour)}
	if !(ConstraintSet{MaxTreatmentTasksPerTreatmentBatch: 2, MinimumRemainingTTL: time.Hour}).AllowsTreatmentTask(task, now) {
		t.Fatal("valid task rejected")
	}
	if RedactTaskCode("S-1234") != "S-**34" {
		t.Fatalf("redaction mismatch")
	}
	if RedactRoomLabel("North Gate") != "N***e" {
		t.Fatalf("room_label redaction mismatch")
	}
}

func TestValidationHelpers(t *testing.T) {
	if err := ValidateBusinessCode("PLAN-001"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateBusinessCode("bad code"); !errors.Is(err, ErrConflict) {
		t.Fatalf("code error = %v", err)
	}
	start := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	if err := ValidateUTCWindow(start, start.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := ValidatePositiveVersion(0); !errors.Is(err, ErrConflict) {
		t.Fatalf("version error = %v", err)
	}
	if err := ValidatePage(0, 101); !errors.Is(err, ErrConflict) {
		t.Fatalf("page error = %v", err)
	}
	if err := ValidateConditionObservation(1, 2, "mg/L"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateReason("ok"); !errors.Is(err, ErrConflict) {
		t.Fatalf("reason error = %v", err)
	}
}
