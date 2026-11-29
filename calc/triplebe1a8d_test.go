package calc

import "testing"

func TestTriplebe1a8d(t *testing.T) {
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
			if got := Triplebe1a8d(tt.in); got != tt.want {
				t.Errorf("Triplebe1a8d(%d) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}
