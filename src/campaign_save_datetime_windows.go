package opennox

import (
	"time"

	"github.com/ebitengine/purego"
	"golang.org/x/sys/windows"

	"github.com/opennox/opennox/v1/server"
)

type campaignSaveNLSFormatter func(locale, flags uint32, timestamp *server.SystemTime, format, text *uint16, capacity int32) int32

var (
	getCampaignSaveDateFormat campaignSaveNLSFormatter
	getCampaignSaveTimeFormat campaignSaveNLSFormatter
)

func init() {
	kernel := windows.NewLazySystemDLL("kernel32.dll")
	purego.RegisterFunc(&getCampaignSaveDateFormat, kernel.NewProc("GetDateFormatW").Addr())
	purego.RegisterFunc(&getCampaignSaveTimeFormat, kernel.NewProc("GetTimeFormatW").Addr())
}

func localizedCampaignSaveTimestamp(timestamp server.SystemTime, _ time.Time) (string, string) {
	const (
		systemDefaultLocale = 0x0800
		shortDate           = 0x0001
		noSeconds           = 0x0002
		noTimeMarker        = 0x0004
		force24Hour         = 0x0008
	)
	var date, clock [256]uint16
	dateSize := getCampaignSaveDateFormat(systemDefaultLocale, shortDate, &timestamp, nil, &date[0], int32(len(date)))
	clockSize := getCampaignSaveTimeFormat(systemDefaultLocale, noSeconds|noTimeMarker|force24Hour, &timestamp, nil, &clock[0], int32(len(clock)))
	if dateSize <= 0 || dateSize > int32(len(date)) || clockSize <= 0 || clockSize > int32(len(clock)) {
		return "", ""
	}
	return windows.UTF16ToString(date[:dateSize]), windows.UTF16ToString(clock[:clockSize])
}
