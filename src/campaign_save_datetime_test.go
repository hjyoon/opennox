package opennox

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/opennox/opennox/v1/server"
)

func TestCampaignSaveTimestampKeepsStoredClock_46D413(t *testing.T) {
	local, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "linux" {
		t.Setenv("LC_ALL", "C")
	}
	oldLocal := time.Local
	t.Cleanup(func() { time.Local = oldLocal })
	time.Local = local

	// This time is skipped by the New York DST transition. A campaign save
	// from another time zone can still have these calendar fields.
	stamp := server.SystemTime{Year: 2026, Month: 3, Day: 8, Hour: 2, Minute: 45, Second: 3, Milliseconds: 19}
	got := formatCampaignSaveTimestamp_46D413(stamp)
	if !strings.Contains(got, ", ") || !strings.HasSuffix(got, " ") {
		t.Errorf("timestamp does not have the original date/time separator and trailing space: %q", got)
	}

	time.Local = time.UTC
	stamp.Second, stamp.Milliseconds = 59, 999
	if want := formatCampaignSaveTimestamp_46D413(stamp); got != want {
		t.Errorf("timestamp depends on the current time zone or displays seconds: %q, %q", got, want)
	}
	if runtime.GOOS == "linux" && got != "03/08/26, 02:45 " {
		t.Errorf("timestamp in the C locale = %q, want C short date and stored clock", got)
	}
}

func TestCampaignSaveTimestampFields_46D413(t *testing.T) {
	seen := make(map[string]bool)
	for _, tm := range [][2]uint16{{0, 0}, {2, 45}, {12, 1}, {23, 59}} {
		stamp := server.SystemTime{Year: 2026, Month: 3, Day: 8, Hour: tm[0], Minute: tm[1], Second: 53, Milliseconds: 729}
		got := formatCampaignSaveTimestamp_46D413(stamp)
		date, clock, ok := strings.Cut(got, ", ")
		if !ok || date == "" || strings.TrimSpace(clock) == "" || !strings.HasSuffix(clock, " ") || seen[clock] {
			t.Errorf("missing or repeated clock for %02d:%02d: %q", tm[0], tm[1], got)
		}
		seen[clock] = true
		stamp.Second, stamp.Milliseconds = 0, 0
		if changed := formatCampaignSaveTimestamp_46D413(stamp); got != changed {
			t.Errorf("seconds changed the displayed time: %q to %q", got, changed)
		}
	}
}
