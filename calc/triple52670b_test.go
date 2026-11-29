package calc

import "testing"

func TestTriple52670b(t *testing.T) {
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
			if got := Triple52670b(tt.in); got != tt.want {
				t.Errorf("Triple52670b(%d) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}
