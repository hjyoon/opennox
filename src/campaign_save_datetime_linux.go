package opennox

import (
	"os"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/ebitengine/purego"

	"github.com/opennox/opennox/v1/server"
)

// campaignSaveLinuxCalendar follows libc's struct tm on ILP32 and LP64.
type campaignSaveLinuxCalendar struct {
	second, minute, hour, day, month, year int32
	weekday, yearDay, isDST                int32
	gmtOffset                              int
	zone                                   uintptr
}

type campaignSavePOSIXDateFormatter struct {
	newLocale  func(int32, string, uintptr) uintptr
	freeLocale func(uintptr)
	strftime   func(*byte, uintptr, string, *campaignSaveLinuxCalendar, uintptr) uintptr
}

var loadCampaignSavePOSIXDateFormatter = sync.OnceValue(func() *campaignSavePOSIXDateFormatter {
	for _, name := range []string{"libc.so.6", "libc.so"} {
		library, err := purego.Dlopen(name, purego.RTLD_LOCAL|purego.RTLD_LAZY)
		if err != nil {
			continue
		}
		create, createErr := purego.Dlsym(library, "newlocale")
		free, freeErr := purego.Dlsym(library, "freelocale")
		format, formatErr := purego.Dlsym(library, "strftime_l")
		if createErr != nil || freeErr != nil || formatErr != nil {
			_ = purego.Dlclose(library)
			continue
		}
		f := new(campaignSavePOSIXDateFormatter)
		purego.RegisterFunc(&f.newLocale, create)
		purego.RegisterFunc(&f.freeLocale, free)
		purego.RegisterFunc(&f.strftime, format)
		return f
	}
	return nil
})

func localizedCampaignSaveTimestamp(_ server.SystemTime, civil time.Time) (string, string) {
	f := loadCampaignSavePOSIXDateFormatter()
	if f == nil {
		return "", ""
	}
	name := "C"
	for _, key := range [...]string{"LC_ALL", "LC_TIME", "LANG"} {
		if value := os.Getenv(key); value != "" {
			name = value
			break
		}
	}
	const timeLocaleMask = 1 << 2 // LC_TIME_MASK
	locale := f.newLocale(timeLocaleMask, name, 0)
	if locale == 0 {
		return "", ""
	}
	defer f.freeLocale(locale)

	date := campaignSaveLinuxCalendar{
		second: int32(civil.Second()), minute: int32(civil.Minute()), hour: int32(civil.Hour()),
		day: int32(civil.Day()), month: int32(civil.Month() - 1), year: int32(civil.Year() - 1900),
		weekday: int32(civil.Weekday()), yearDay: int32(civil.YearDay() - 1),
	}
	return f.format(locale, &date, "%x"), f.format(locale, &date, "%R")
}

func (f *campaignSavePOSIXDateFormatter) format(locale uintptr, date *campaignSaveLinuxCalendar, pattern string) string {
	var text [256]byte
	n := f.strftime(&text[0], uintptr(len(text)), pattern, date, locale)
	if n >= uintptr(len(text)) || !utf8.Valid(text[:n]) {
		return ""
	}
	return string(text[:n])
}
