package domain

import "fmt"

func CanAssign(conservator Conservator, assignment Assignment) error {
	if err := conservator.Validate(); err != nil {
		return err
	}
	if assignment.ConservatorID != conservator.ID {
		return fmt.Errorf("assignment conservator mismatch: %w", ErrConflict)
	}
	if conservator.Role != RoleManuscriptOperator && conservator.Role != RoleSafetySupervisor {
		return fmt.Errorf("conservator cannot receive a manuscript manuscript assignment: %w", ErrConflict)
	}
	return assignment.Validate()
}

func CanReview(conservator Conservator, condition_record ConditionObservationStatus) error {
	if !conservator.Has(PermissionConditionObservationReview) {
		return fmt.Errorf("conservator cannot review condition_observations: %w", ErrConflict)
	}
	if condition_record != ConditionObservationPending {
		return fmt.Errorf("condition_record is already reviewed: %w", ErrConflict)
	}
	return nil
}
