package opennox

import (
	"time"

	"github.com/opennox/opennox/v1/server"
)

// formatCampaignSaveTimestamp_46D413 displays the stored calendar fields
// using a localized short date and 24-hour time, as at 0046D430–0046D469.
func formatCampaignSaveTimestamp_46D413(timestamp server.SystemTime) string {
	// A save stores wall-clock fields without a location. Using UTC for the
	// formatter keeps them intact even across a local DST gap.
	civil := timestamp.TimeIn(time.UTC)
	date, clock := localizedCampaignSaveTimestamp(timestamp, civil)
	if date == "" || clock == "" {
		return civil.Format("06-01-02, 15:04 ")
	}
	return date + ", " + clock + " "
}
