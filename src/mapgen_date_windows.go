package opennox

import (
	"time"

	"github.com/ebitengine/purego"
	"golang.org/x/sys/windows"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var getGeneratedMapDateFormatA_581198 func(locale, flags uint32, date *windows.Systemtime, layout string, buffer *byte, capacity int32) int32

func init() {
	dateFormat := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetDateFormatA")
	purego.RegisterFunc(&getGeneratedMapDateFormatA_581198, dateFormat.Addr())
}

func formatGeneratedMapDate_4D5EC0(localTime time.Time) string {
	const systemDefaultLocale = 0x0800
	const dateFormatPicture_5B7760 = "dddd',' MMMM d yyyy"
	year, month, day := localTime.Date()
	date := windows.Systemtime{
		Year: uint16(year), Month: uint16(month), Day: uint16(day),
		DayOfWeek: uint16(localTime.Weekday()),
	}
	var formatted [1024]byte
	written := getGeneratedMapDateFormatA_581198(systemDefaultLocale, 0, &date, dateFormatPicture_5B7760, &formatted[0], int32(len(formatted)))
	if written > 0 && written <= int32(len(formatted)) {
		return alloc.GoStringS(formatted[:written])
	}
	return localTime.Format(generatedMapDateLayout)
}
