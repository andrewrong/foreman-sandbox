package calc

import (
	"testing"
	"time"
)

// covers: A1
func TestDayLabel(t *testing.T) {
	prev := time.Local
	time.Local = time.FixedZone("UTC+8", 8*3600)
	t.Cleanup(func() { time.Local = prev })

	tests := []struct {
		name string
		unix int64
		want string
	}{
		{"utc 16:00 rolls into next local day", 1767196800, "2026-01-01"},
		{"utc midnight", 1767225600, "2026-01-01"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := DayLabel(tc.unix); got != tc.want {
				t.Fatalf("DayLabel(%d) = %q, want %q", tc.unix, got, tc.want)
			}
		})
	}
}
