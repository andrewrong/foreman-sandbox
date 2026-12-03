package calc

import "testing"

func TestAbsDiffReturnsAbsoluteValueOfDifference(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		a, b int
		want int
	}{
		{"a greater than b", 10, 3, 7},
		{"a less than b", 3, 10, 7},
		{"equal values give zero", 5, 5, 0},
		{"both zero", 0, 0, 0},
		{"both negative a smaller", -8, -2, 6},
		{"both negative a larger", -2, -8, 6},
		{"mixed signs a positive", 4, -6, 10},
		{"mixed signs a negative", -4, 6, 10},
		{"zero and negative", 0, -9, 9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := AbsDiff(tt.a, tt.b); got != tt.want {
				t.Errorf("AbsDiff(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestAbsDiffIsSymmetric(t *testing.T) {
	t.Parallel()
	pairs := [][2]int{{1, 2}, {-3, 7}, {100, -100}, {0, 42}}
	for _, p := range pairs {
		if x, y := AbsDiff(p[0], p[1]), AbsDiff(p[1], p[0]); x != y {
			t.Errorf("AbsDiff(%d, %d) = %d but AbsDiff(%d, %d) = %d", p[0], p[1], x, p[1], p[0], y)
		}
	}
}
