package legacy

import (
	"time"

	"github.com/opennox/libs/env"
	"github.com/opennox/libs/platform"

	"github.com/opennox/opennox/v1/server"
)

func systemLocalTime() server.SystemTime {
	tm := time.Now()
	if env.IsE2EVirtualTime() {
		tm = time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC).Add(platform.Ticks())
	}
	return server.SystemTime{
		Year:         uint16(tm.Year()),
		Month:        uint16(tm.Month()),
		DayOfWeek:    uint16(tm.Weekday()),
		Day:          uint16(tm.Day()),
		Hour:         uint16(tm.Hour()),
		Minute:       uint16(tm.Minute()),
		Second:       uint16(tm.Second()),
		Milliseconds: uint16(tm.Nanosecond() / 1e6),
	}
}
