package opennox

import (
	"slices"
	"testing"
	"time"

	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/server"
)

func TestCharacterSaveTimestampOrder4A4CB0(t *testing.T) {
	// Compare the same records as the original qsort, including ties, the
	// ignored weekday word, a month of 13, and a skipped local hour.
	stamps := [...][8]uint16{
		{2026, 3, 3, 8, 1, 55, 10, 1},
		{2026, 3, 5, 8, 2, 45, 10, 1},
		{2026, 3, 0, 8, 2, 45, 10, 1},
		{2025, 13, 1, 20, 1, 55, 10, 1},
		{2026, 1, 1, 1, 1, 55, 10, 1},
		{2026, 3, 3, 8, 2, 45, 10, 950},
		{2026, 3, 2, 8, 1, 55, 10, 1},
		{2026, 3, 4, 8, 1, 55, 10, 1},
		{2026, 3, 3, 8, 2, 45, 10, 1},
	}
	var records [len(stamps)]server.SaveGameInfo
	for i, fields := range stamps {
		records[i].FileNameBuf[0] = byte(i)
		records[i].Timestamp = server.SystemTime{
			Year: fields[0], Month: fields[1], DayOfWeek: fields[2], Day: fields[3],
			Hour: fields[4], Minute: fields[5], Second: fields[6], Milliseconds: fields[7],
		}
	}
	for _, want := range [][]byte{
		{1, 2, 0},
		{5, 2, 8, 1, 0, 6, 7, 4, 3},
	} {
		saves := slices.Clone(records[:len(want)])
		legacycrt.Sort_56624F(saves, compareCharacterSaveTimestamp_4A4CB0)
		got := make([]byte, len(saves))
		for i, save := range saves {
			got[i] = save.FileNameBuf[0]
		}
		if !slices.Equal(got, want) {
			t.Errorf("order of %d records = %v, want PE32 order %v", len(got), got, want)
		}
	}
}

func TestNewestCampaignSlotUsesFileTimeOrdering46CDC0(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	previous := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = previous })

	var saves [maxSaveSlots]server.SaveGameInfo
	if got := newestCampaignSaveSlot_46CDC0(saves[:]); got != -1 {
		t.Errorf("empty campaign slot = %d, want -1", got)
	}
	for _, i := range []int{0, 1, 2, 5, 8} {
		saves[i].PathBuf[0] = 'x'
		saves[i].Timestamp = server.SystemTime{Year: 2026, Month: 3, Day: 8, Hour: 2, Minute: 45, Second: 10, Milliseconds: 1}
	}
	saves[0].Timestamp.Hour, saves[0].Timestamp.Minute = 1, 55
	saves[5].Timestamp.Milliseconds = 950
	saves[13].Timestamp = server.SystemTime{Year: 2027, Month: 1, Day: 1}
	if got := newestCampaignSaveSlot_46CDC0(saves[:]); got != 5 {
		t.Errorf("newest campaign slot = %d, want 5", got)
	}
	saves[5].PathBuf[0] = 0
	if got := newestCampaignSaveSlot_46CDC0(saves[:]); got != 1 {
		t.Errorf("first campaign slot among equal dates = %d, want 1", got)
	}
}
