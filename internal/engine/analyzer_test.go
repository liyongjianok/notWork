package engine

import (
	"testing"
	"time"

	"gitpulse/internal/config"
)

func TestAnalyzeFatigueGroupsISOWeeksWithReadableKey(t *testing.T) {
	cfg := config.DefaultConfig()
	commits := []CommitRecord{
		{Time: time.Date(2026, 1, 5, 20, 0, 0, 0, time.UTC), IsOvertime: true},
		{Time: time.Date(2026, 1, 6, 20, 0, 0, 0, time.UTC), IsOvertime: true},
	}

	result := AnalyzeFatigue(commits, cfg)
	if result.MaxWeeklyHours != 2 {
		t.Fatalf("expected 2 weekly overtime hours, got %.1f", result.MaxWeeklyHours)
	}
}
