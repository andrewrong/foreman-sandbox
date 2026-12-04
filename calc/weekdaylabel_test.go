package calc

import "testing"

// covers: A1
func TestWeekdayLabel(t *testing.T) {
	// 1767196800 is 2025-12-31T16:00:00Z, Thursday 2026-01-01 at UTC+8.
	if got := WeekdayLabel(1767196800); got != "Thursday" {
		t.Fatalf("WeekdayLabel(1767196800) = %q, want %q", got, "Thursday")
	}
}
