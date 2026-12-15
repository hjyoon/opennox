package server

import (
	"time"
	"unsafe"
)

var _ = [1]struct{}{}[16-unsafe.Sizeof(SystemTime{})]

type SystemTime struct {
	Year         uint16
	Month        uint16
	DayOfWeek    uint16
	Day          uint16
	Hour         uint16
	Minute       uint16
	Second       uint16
	Milliseconds uint16
}

func (ts *SystemTime) Time() time.Time {
	return ts.TimeIn(time.Local)
}

// TimeIn interprets the stored calendar fields in loc.
func (ts *SystemTime) TimeIn(loc *time.Location) time.Time {
	if ts == nil {
		return time.Time{}
	}
	return time.Date(
		int(ts.Year), time.Month(ts.Month), int(ts.Day),
		int(ts.Hour), int(ts.Minute), int(ts.Second),
		int(ts.Milliseconds)*int(time.Millisecond),
		loc,
	)
}
