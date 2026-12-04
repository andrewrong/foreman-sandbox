package calc

import "time"

// WeekdayLabel returns the weekday name of a unix timestamp in the local time zone.
func WeekdayLabel(unix int64) string {
	return time.Unix(unix, 0).In(time.Local).Weekday().String()
}
