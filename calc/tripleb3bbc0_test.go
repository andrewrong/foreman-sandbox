package calc

import "testing"

func TestTripleb3bbc0(t *testing.T) {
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
			if got := Tripleb3bbc0(tt.in); got != tt.want {
				t.Errorf("Tripleb3bbc0(%d) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}
