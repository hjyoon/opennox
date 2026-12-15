package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
)

func TestLocalizedJournalUpdatesActiveAndSavedScroll(t *testing.T) {
	height := memmap.PtrInt32(0x5D4594, journalContentHeightOffset_6D8524)
	journalPanel := memmap.PtrUint8(0x5D4594, inventoryJournalPanelOffset_6D4AA1)
	oldHeight, oldPanel, oldSlider := *height, *journalPanel, inventoryWindowOwner.slider
	oldActive, oldGrid, oldSaved := legacyWords.inventoryPanelScrollY_6D7C04,
		legacyWords.inventorySavedGridScrollY_6D7C08, legacyWords.inventorySavedJournalScrollY_6D7C0C
	t.Cleanup(func() {
		*height, *journalPanel, inventoryWindowOwner.slider = oldHeight, oldPanel, oldSlider
		legacyWords.inventoryPanelScrollY_6D7C04, legacyWords.inventorySavedGridScrollY_6D7C08,
			legacyWords.inventorySavedJournalScrollY_6D7C0C = oldActive, oldGrid, oldSaved
	})
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	draw := gui.WindowData{Style: gui.StyleVertSlider}
	slider := gui.NewSliderRaw(g, nil, gui.StatusEnabled, 0, 0, 16, 91, &draw, &gui.SliderData{Max: 850})
	if slider == nil {
		t.Fatal("could not create inventory slider")
	}
	inventoryWindowOwner.slider = slider
	values := inventoryPanelSlider(slider)
	legacyWords.inventorySavedGridScrollY_6D7C08 = 100
	for _, tc := range []struct {
		name                          string
		active                        uint8
		height                        int32
		offset, saved, max, wantValue uint32
	}{
		{"grid stays at its own offset", 0, 185, 100, 35, 850, 0},
		{"journal becomes shorter", 1, 150, 0, 0, 0, 0},
		{"journal becomes longer", 1, 434, 60, 50, 284, 224},
	} {
		t.Run(tc.name, func(t *testing.T) {
			*journalPanel, *height = tc.active, tc.height
			legacyWords.inventoryPanelScrollY_6D7C04 = legacyUint32(60)
			if tc.active == 0 {
				legacyWords.inventoryPanelScrollY_6D7C04 = legacyUint32(100)
			}
			legacyWords.inventorySavedJournalScrollY_6D7C0C = legacyUint32(50)
			refreshInventoryJournalScroll()
			if active, saved, grid := uint32(legacyWords.inventoryPanelScrollY_6D7C04),
				uint32(legacyWords.inventorySavedJournalScrollY_6D7C0C), legacyWords.inventorySavedGridScrollY_6D7C08; active != tc.offset || saved != tc.saved || grid != 100 {
				t.Errorf("active, saved journal, saved grid offsets = %d, %d, %d, want %d, %d, 100", active, saved, grid, tc.offset, tc.saved)
			}
			if values.Max != tc.max || values.Value != tc.wantValue {
				t.Errorf("slider max/value = %d/%d, want %d/%d", values.Max, values.Value, tc.max, tc.wantValue)
			}
		})
	}
}
