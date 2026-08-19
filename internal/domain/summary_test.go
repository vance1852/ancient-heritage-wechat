package domain

import "testing"

func TestStatusCountsIncludesOnlyObservedStatuses(t *testing.T) {
	counts := StatusCounts([]TreatmentTask{{Status: TreatmentTaskAccepted}, {Status: TreatmentTaskAccepted}, {Status: TreatmentTaskRejected}})
	if counts[TreatmentTaskAccepted] != 2 || counts[TreatmentTaskRejected] != 1 || counts[TreatmentTaskVerified] != 0 {
		t.Fatalf("counts=%v", counts)
	}
}

func TestConservationProjectProgressCompleteRequiresNoRejectedTreatmentTasks(t *testing.T) {
	progress := ConservationProjectProgress{Required: 2, Completed: 2}
	if !progress.Complete() {
		t.Fatal("complete progress rejected")
	}
	progress.Rejected = 1
	if progress.Complete() {
		t.Fatal("rejected progress marked complete")
	}
}

func TestConservatorCanAction(t *testing.T) {
	conservator := Conservator{ID: "o", Name: "Supervisor", Role: RoleSafetySupervisor}
	if !conservator.Can("archive") || !conservator.Can("review_condition_record") {
		t.Fatal("safety_supervisor permissions missing")
	}
	field := Conservator{ID: "f", Name: "Field", Role: RoleManuscriptOperator}
	if field.Can("archive") {
		t.Fatal("manuscript_conservator can archive")
	}
}
