package domain

import (
	"fmt"
	"strings"
	"time"
)

type Manuscript struct {
	ID            string `json:"id"`
	ProjectID     string `json:"project_id"`
	Code          string `json:"code"`
	RoomLabel     string `json:"room_label"`
	RequiredTasks int    `json:"required_tasks"`
	Completed     int    `json:"completed_tasks"`
}

func (s Manuscript) Validate() error {
	if strings.TrimSpace(s.Code) == "" || strings.TrimSpace(s.RoomLabel) == "" {
		return fmt.Errorf("manuscript code and room_label are required: %w", ErrConflict)
	}
	if s.RequiredTasks < 1 {
		return fmt.Errorf("manuscript requires at least one task: %w", ErrConflict)
	}
	if s.Completed < 0 || s.Completed > s.RequiredTasks {
		return fmt.Errorf("manuscript completed task count is invalid: %w", ErrConflict)
	}
	return nil
}

func ConservationProjectExecutionAllowed(project ConservationProject, now time.Time) bool {
	if project.Status != ConservationProjectActive {
		return false
	}
	if now.Before(project.StartsAt) {
		return false
	}
	return now.Before(project.EndsAt)
}

func (p ConservationProject) CanExecuteAt(now time.Time) bool {
	return p.Status == ConservationProjectActive && !now.Before(p.StartsAt) && now.Before(p.EndsAt)
}

func (p ConservationProject) RemainingWindow(now time.Time) time.Duration {
	if now.After(p.EndsAt) {
		return 0
	}
	return p.EndsAt.Sub(now)
}

func (p ConservationProject) Summary() map[string]any {
	return map[string]any{"id": p.ID, "code": p.Code, "status": p.Status, "timezone": p.Timezone, "starts_at": p.StartsAt, "ends_at": p.EndsAt, "version": p.Version}
}
