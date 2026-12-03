package calc

import "testing"

func TestClampReturnsLoWhenBelowRangeHiWhenAboveAndVOtherwise(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		v, lo, hi int
		want      int
	}{
		{"below lo returns lo", -5, 0, 10, 0},
		{"just below lo returns lo", 2, 3, 7, 3},
		{"above hi returns hi", 15, 0, 10, 10},
		{"just above hi returns hi", 8, 3, 7, 7},
		{"inside range returns v", 5, 0, 10, 5},
		{"equal to lo returns v", 0, 0, 10, 0},
		{"equal to hi returns v", 10, 0, 10, 10},
		{"negative range inside returns v", -7, -10, -5, -7},
		{"degenerate range returns the single value", 4, 4, 4, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := Clamp(tt.v, tt.lo, tt.hi); got != tt.want {
				t.Errorf("Clamp(%d, %d, %d) = %d, want %d", tt.v, tt.lo, tt.hi, got, tt.want)
			}
		})
	}
}
