package opennox

import (
	"bytes"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"

	"github.com/opennox/opennox/v1/server"
)

const campaignSaveCFUTF8 = 0x08000100 // kCFStringEncodingUTF8

type campaignSaveCFDateFormatter struct {
	copyLocale        func() uintptr
	createFormatter   func(uintptr, uintptr, int, int) uintptr
	createString      func(uintptr, string, uint32) uintptr
	formatForTemplate func(uintptr, uintptr, uintptr, uintptr) uintptr
	createTimeZone    func(uintptr, float64) uintptr
	setFormat         func(uintptr, uintptr)
	setProperty       func(uintptr, uintptr, uintptr)
	formatAbsolute    func(uintptr, uintptr, float64) uintptr
	getString         func(uintptr, *byte, int, uint32) bool
	release           func(uintptr)
	timeZoneKey       uintptr
}

var loadCampaignSaveCFDateFormatter = sync.OnceValue(func() *campaignSaveCFDateFormatter {
	library, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LOCAL|purego.RTLD_LAZY)
	if err != nil {
		return nil
	}
	global, err := purego.Dlsym(library, "kCFDateFormatterTimeZone")
	if err != nil {
		_ = purego.Dlclose(library)
		return nil
	}
	// dlsym returns the address of the exported CFStringRef variable.
	f := &campaignSaveCFDateFormatter{timeZoneKey: *(*uintptr)(unsafe.Pointer(global))}
	purego.RegisterLibFunc(&f.copyLocale, library, "CFLocaleCopyCurrent")
	purego.RegisterLibFunc(&f.createFormatter, library, "CFDateFormatterCreate")
	purego.RegisterLibFunc(&f.createString, library, "CFStringCreateWithCString")
	purego.RegisterLibFunc(&f.formatForTemplate, library, "CFDateFormatterCreateDateFormatFromTemplate")
	purego.RegisterLibFunc(&f.createTimeZone, library, "CFTimeZoneCreateWithTimeIntervalFromGMT")
	purego.RegisterLibFunc(&f.setFormat, library, "CFDateFormatterSetFormat")
	purego.RegisterLibFunc(&f.setProperty, library, "CFDateFormatterSetProperty")
	purego.RegisterLibFunc(&f.formatAbsolute, library, "CFDateFormatterCreateStringWithAbsoluteTime")
	purego.RegisterLibFunc(&f.getString, library, "CFStringGetCString")
	purego.RegisterLibFunc(&f.release, library, "CFRelease")
	return f
})

func localizedCampaignSaveTimestamp(_ server.SystemTime, civil time.Time) (string, string) {
	f := loadCampaignSaveCFDateFormatter()
	if f == nil {
		return "", ""
	}
	locale := f.copyLocale()
	if locale == 0 {
		return "", ""
	}
	defer f.release(locale)
	const noStyle, shortStyle = 0, 1
	formatter := f.createFormatter(0, locale, shortStyle, noStyle)
	if formatter == 0 {
		return "", ""
	}
	defer f.release(formatter)
	timeZone := f.createTimeZone(0, 0)
	if timeZone == 0 {
		return "", ""
	}
	defer f.release(timeZone)
	f.setProperty(formatter, f.timeZoneKey, timeZone)

	const unixToCFAbsoluteTime = 978307200 // 2001-01-01 00:00:00 UTC
	absolute := float64(civil.Unix() - unixToCFAbsoluteTime)
	date := f.format(formatter, absolute)
	template := f.createString(0, "Hm", campaignSaveCFUTF8) // 24-hour clock and minutes.
	if template == 0 {
		return "", ""
	}
	defer f.release(template)
	pattern := f.formatForTemplate(0, template, 0, locale)
	if pattern == 0 {
		return "", ""
	}
	defer f.release(pattern)
	f.setFormat(formatter, pattern)
	return date, f.format(formatter, absolute)
}

func (f *campaignSaveCFDateFormatter) format(formatter uintptr, absolute float64) string {
	value := f.formatAbsolute(0, formatter, absolute)
	if value == 0 {
		return ""
	}
	defer f.release(value)
	var buf [256]byte
	if !f.getString(value, &buf[0], len(buf), campaignSaveCFUTF8) {
		return ""
	}
	text, _, _ := bytes.Cut(buf[:], []byte{0})
	return string(text)
}
