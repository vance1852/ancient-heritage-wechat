package domain

import (
	"fmt"
	"strings"
)

type ConservatorRole string

const (
	RoleManuscriptOperator      ConservatorRole = "manuscript_conservator"
	RoleConditionRecordOperator ConservatorRole = "condition_record_conservator"
	RoleQualityReviewer         ConservatorRole = "quality_reviewer"
	RoleSafetySupervisor        ConservatorRole = "safety_supervisor"
)

type Conservator struct {
	ID   string          `json:"id"`
	Name string          `json:"name"`
	Role ConservatorRole `json:"role"`
}

func (o Conservator) Validate() error {
	if strings.TrimSpace(o.ID) == "" || strings.TrimSpace(o.Name) == "" {
		return fmt.Errorf("conservator identity is required: %w", ErrConflict)
	}
	switch o.Role {
	case RoleManuscriptOperator, RoleConditionRecordOperator, RoleQualityReviewer, RoleSafetySupervisor:
		return nil
	default:
		return fmt.Errorf("unknown conservator role: %w", ErrConflict)
	}
}

func (o Conservator) CanRecordConditionObservation() bool {
	if err := o.Validate(); err != nil {
		return false
	}
	switch o.Role {
	case RoleConditionRecordOperator, RoleSafetySupervisor:
		return true
	default:
		return false
	}
}

func (o Conservator) Can(action string) bool {
	switch action {
	case "complete", "custody_transfer":
		return o.Role == RoleManuscriptOperator || o.Role == RoleSafetySupervisor
	case "record_condition_record":
		return o.Role == RoleConditionRecordOperator || o.Role == RoleSafetySupervisor
	case "review_condition_record":
		return o.Role == RoleQualityReviewer || o.Role == RoleSafetySupervisor
	case "close_project", "archive":
		return o.Role == RoleSafetySupervisor
	default:
		return false
	}
}
