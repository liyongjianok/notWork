package main

import (
	"testing"
	"time"

	"gitpulse/internal/collector"
	"gitpulse/internal/engine"
	"gitpulse/types"
)

func TestParseHoursRangeNormalizesInputs(t *testing.T) {
	start, end, err := parseHoursRange("9.5-18")
	if err != nil {
		t.Fatalf("parseHoursRange returned error: %v", err)
	}

	if start != "09:30" || end != "18:00" {
		t.Fatalf("unexpected range: %s-%s", start, end)
	}
}

func TestApplyTimezoneConvertsCommitTime(t *testing.T) {
	commits := []collector.CommitRecord{
		{Time: time.Date(2026, 1, 2, 1, 30, 0, 0, time.FixedZone("+0000", 0))},
	}

	if err := applyTimezone(commits, "+0800"); err != nil {
		t.Fatalf("applyTimezone returned error: %v", err)
	}

	if commits[0].Time.Hour() != 9 || commits[0].Timezone != "+0800" {
		t.Fatalf("timezone was not applied: %v %s", commits[0].Time, commits[0].Timezone)
	}
}

func TestCommitDateRangeSortsGitLogOrder(t *testing.T) {
	records := []engine.CommitRecord{
		{Time: time.Date(2026, 5, 3, 12, 0, 0, 0, time.UTC)},
		{Time: time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)},
	}

	since, until := commitDateRange(records)
	if since != "2026-05-01" || until != "2026-05-03" {
		t.Fatalf("unexpected range: %s - %s", since, until)
	}
}

func TestAnalyzeLateNightCountsDatesNotMinutes(t *testing.T) {
	records := []engine.CommitRecord{
		{Time: time.Date(2026, 5, 1, 23, 30, 0, 0, time.UTC)},
		{Time: time.Date(2026, 5, 2, 23, 30, 0, 0, time.UTC)},
	}

	result := analyzeLateNight(records, types.WorkTimeDetectionResult{EndHour: 18.5})
	if result.MidnightDays != 2 {
		t.Fatalf("expected 2 midnight days, got %d", result.MidnightDays)
	}
}

func TestParseTimeRangeFillsDefaultUntil(t *testing.T) {
	since, until := parseTimeRange("", "", "", false)
	if since.IsZero() || until.IsZero() {
		t.Fatalf("expected default range to fill both ends: %v - %v", since, until)
	}
	if since.After(until) {
		t.Fatalf("expected since before until: %v - %v", since, until)
	}
}

func TestParseTimeRangeSwapsReversedYearRange(t *testing.T) {
	since, until := parseTimeRange("2026-2025", "", "", false)
	if since.Format("2006-01-02") != "2025-01-01" || until.Format("2006-01-02") != "2026-12-31" {
		t.Fatalf("unexpected swapped year range: %s - %s", since.Format("2006-01-02"), until.Format("2006-01-02"))
	}
}
