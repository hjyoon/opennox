//go:build cgo

package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestGame3ListBoxReflowOriginalSignedCount4A3A70(t *testing.T) {
	// Reproduce the high-bit count case from the GAME.EXE reflow fixture
	// through the CGo entry point, with all 32768 declared rows allocated.
	const count = 1 << 15
	items, freeItems := alloc.MakeHigh([]gui.ScrollListBoxItem{}, count)
	t.Cleanup(freeItems)
	items[0] = gui.ScrollListBoxItem{ContentBottom: 5, LineHeight: 3}
	items[1] = gui.ScrollListBoxItem{ContentBottom: 16, LineHeight: 7}
	list, freeList := alloc.NewHigh(gui.ScrollListBoxData{})
	t.Cleanup(freeList)
	*list = gui.ScrollListBoxData{
		Items: &items[0], Capacity: count, ItemCount: count,
		ContentHeight: 45, ScrollOffset: 17, ViewportHeight: 13,
	}
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	win := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, nil)
	win.WidgetData = list.CWidgetData()

	if got := nox_xxx_wndListBox_4A3A70((*nox_window)(win.C())); got != 0 {
		t.Errorf("reflow returned %d, want 0 for a list without a scrollbar", got)
	}
	if list.ContentHeight != 0 || list.ScrollOffset != 0 || list.ItemCount != count {
		t.Errorf("content %d offset %d count %d, want 0 0 %d", list.ContentHeight, list.ScrollOffset, list.ItemCount, count)
	}
	if items[0].ContentBottom != 5 || items[1].ContentBottom != 16 {
		t.Errorf("row bottoms %d and %d, want 5 and 16", items[0].ContentBottom, items[1].ContentBottom)
	}
}
