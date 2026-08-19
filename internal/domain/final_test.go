package domain

import (
	"errors"
	"testing"
	"time"
)

func TestSearchDescendingSortAndPagination(t *testing.T) {
	items := []TreatmentTask{{ID: "a", TaskCode: "A", Status: TreatmentTaskAccepted}, {ID: "c", TaskCode: "C", Status: TreatmentTaskAccepted}, {ID: "b", TaskCode: "B", Status: TreatmentTaskAccepted}}
	got := SearchTreatmentTasks(items, SearchRequest{Sort: SortCode, Desc: true, Limit: 2})
	if len(got) != 2 || got[0].ID != "c" || got[1].ID != "b" {
		t.Fatalf("got=%+v", got)
	}
}

func TestSameConservationProjectRequiresAllTreatmentTasksToMatch(t *testing.T) {
	if !SameConservationProject([]TreatmentTask{{ProjectID: "p"}, {ProjectID: "p"}}) {
		t.Fatal("same projects rejected")
	}
	if SameConservationProject([]TreatmentTask{{ProjectID: "p"}, {ProjectID: "q"}}) {
		t.Fatal("different projects accepted")
	}
}

func TestPreservationAlertRejectsTooOldDueDate(t *testing.T) {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	d := PreservationAlert{TreatmentTaskID: "s", Kind: "reassess", Status: PreservationAlertOpen, Reason: "bad", DueAt: now.Add(-25 * time.Hour)}
	if err := d.Validate(now); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestTreatmentBatchRejectsBlankTreatmentTaskID(t *testing.T) {
	b := TreatmentBatch{Code: "B", Method: "m", Capacity: 2}
	if _, err := b.AddTreatmentTasks([]string{""}); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestUTCWindowRejectsLocalTime(t *testing.T) {
	start := time.Date(2026, 8, 18, 9, 0, 0, 0, time.Local)
	end := start.Add(time.Hour)
	if err := ValidateUTCWindow(start, end); !errors.Is(err, ErrConflict) {
		t.Fatalf("error=%v", err)
	}
}

func TestConservationProjectSummaryContainsStableFields(t *testing.T) {
	p := ConservationProject{ID: "p", Code: "P-1", Status: ConservationProjectDraft, Version: 3}
	summary := p.Summary()
	if summary["id"] != "p" || summary["version"] != int64(3) {
		t.Fatalf("summary=%+v", summary)
	}
}
