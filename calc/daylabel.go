package calc

import "time"

// DayLabel returns the local calendar date of a unix timestamp as YYYY-MM-DD.
func DayLabel(unix int64) string {
	return time.Unix(unix, 0).In(time.Local).Format("2006-01-02")
}
