package calc

// AbsDiff returns the absolute value of the difference between a and b.
func AbsDiff(a, b int) int {
	if a < b {
		return b - a
	}
	return a - b
}
