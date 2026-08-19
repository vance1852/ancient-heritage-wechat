package domain

type Permission string

const (
	PermissionConservationProjectWrite   Permission = "project:write"
	PermissionTreatmentTaskComplete      Permission = "manuscript_task:complete"
	PermissionConditionObservationRecord Permission = "condition_record:record"
	PermissionConditionObservationReview Permission = "condition_record:review"
	PermissionPreservationAlertClose     Permission = "safety_alert:close"
)

func (o Conservator) Permissions() []Permission {
	switch o.Role {
	case RoleManuscriptOperator:
		return []Permission{PermissionTreatmentTaskComplete}
	case RoleConditionRecordOperator:
		return []Permission{PermissionConditionObservationRecord}
	case RoleQualityReviewer:
		return []Permission{PermissionConditionObservationReview}
	case RoleSafetySupervisor:
		return []Permission{PermissionConservationProjectWrite, PermissionTreatmentTaskComplete, PermissionConditionObservationRecord, PermissionConditionObservationReview, PermissionPreservationAlertClose}
	default:
		return nil
	}
}

func (o Conservator) Has(permission Permission) bool {
	for _, item := range o.Permissions() {
		if item == permission {
			return true
		}
	}
	return false
}
