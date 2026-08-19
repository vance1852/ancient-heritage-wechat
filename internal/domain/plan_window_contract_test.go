package domain

import (
	"testing"
	"time"
)

func TestCollectionRequiresAnOpenConservationProjectWindow(t *testing.T) {
	now := time.Date(2026, 8, 18, 12, 0, 0, 0, time.UTC)
	project := ConservationProject{Status: ConservationProjectActive, StartsAt: now.Add(-2 * time.Hour), EndsAt: now.Add(-time.Hour)}
	if ConservationProjectExecutionAllowed(project, now) {
		t.Fatal("collection allowed after project window ended")
	}
}
