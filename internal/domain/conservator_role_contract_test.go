package domain

import "testing"

func TestConditionObservationRecordingRequiresConditionRecordOperatorRole(t *testing.T) {
	tests := []struct {
		role    ConservatorRole
		allowed bool
	}{
		{role: RoleManuscriptOperator, allowed: false},
		{role: RoleQualityReviewer, allowed: false},
		{role: RoleConditionRecordOperator, allowed: true},
		{role: RoleSafetySupervisor, allowed: true},
	}
	for _, test := range tests {
		conservator := Conservator{ID: "conservator", Name: "Conservator", Role: test.role}
		if actual := conservator.CanRecordConditionObservation(); actual != test.allowed {
			t.Fatalf("role=%s allowed=%v", test.role, actual)
		}
	}
}
