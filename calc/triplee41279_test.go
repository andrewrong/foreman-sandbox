package calc

import "testing"

func TestTriplee41279(t *testing.T) {
	tests := []struct {
		name string
		in   int
		want int
	}{
		{"zero", 0, 0},
		{"two", 2, 6},
		{"negative", -4, -12},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Triplee41279(tt.in); got != tt.want {
				t.Errorf("Triplee41279(%d) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}
