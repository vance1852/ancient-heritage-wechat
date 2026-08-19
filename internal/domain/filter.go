package domain

import "strings"

type TreatmentTaskFilter struct {
	ProjectID string
	Status    TreatmentTaskStatus
	Search    string
}

func (f TreatmentTaskFilter) Normalize() TreatmentTaskFilter {
	f.ProjectID = strings.TrimSpace(f.ProjectID)
	f.Search = strings.TrimSpace(strings.ToLower(f.Search))
	return f
}

func (f TreatmentTaskFilter) Matches(s TreatmentTask) bool {
	f = f.Normalize()
	if f.ProjectID != "" && s.ProjectID != f.ProjectID {
		return false
	}
	if f.Status != "" && s.Status != f.Status {
		return false
	}
	if f.Search != "" && !strings.Contains(strings.ToLower(s.TaskCode), f.Search) {
		return false
	}
	return true
}
