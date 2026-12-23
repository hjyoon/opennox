//go:build cgo

package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestGame3ListBoxAppendOriginalEmptyText4A3AC0(t *testing.T) {
	// Reflow skips row measurement when the direct append brings the signed
	// count to 0x8000. The preceding word change then survives the append.
	const capacity = 1 << 15
	const cursor = capacity - 1
	items, freeItems := alloc.MakeHigh([]gui.ScrollListBoxItem{}, capacity)
	t.Cleanup(freeItems)
	item := &items[cursor]
	item.ContentBottom = 0x000a1234
	item.LineHeight = 0xfabcde95
	for i := range item.Text {
		item.Text[i] = 0xcafe
	}
	list, freeList := alloc.NewHigh(gui.ScrollListBoxData{})
	t.Cleanup(freeList)
	*list = gui.ScrollListBoxData{
		Items: &items[0], Capacity: capacity, ItemCount: cursor, InsertIndex: cursor, ViewportHeight: 19,
	}

	oldClient := GetClient
	t.Cleanup(func() { GetClient = oldClient })
	GetClient = func() Client {
		return clientMeterWindowTestClient{render: rosterWindowTestRender{height: 11}}
	}
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	win := g.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusOneLine, 0, 0, 100, 100, nil)
	win.WidgetData = list.CWidgetData()
	win.DrawData().TextColorVal = 0x13571357

	var source wchar2_t
	if got := nox_xxx_wndListBoxAddLine_4A3AC0(&source, -1, (*nox_window)(win.C())); got != 0 {
		t.Errorf("append returned %d, want 0 for a list without a scrollbar", got)
	}
	if item.ContentBottom != 0x1234 || item.Text != [256]uint16{} {
		t.Errorf("empty row has bottom %#08x and prefix %x, want %#08x and a fully cleared buffer",
			item.ContentBottom, item.Text[:4], uint32(0x1234))
	}
	if list.ItemCount != capacity || list.InsertIndex != capacity || list.ContentHeight != 0 {
		t.Errorf("count %d cursor %d content %d, want %d %d 0",
			list.ItemCount, list.InsertIndex, list.ContentHeight, capacity, capacity)
	}
	if item.LineHeight != 0xfabcde0b || item.TextColor != 0x13571357 {
		t.Errorf("height word %#08x color %#08x, want %#08x %#08x",
			item.LineHeight, item.TextColor, uint32(0xfabcde0b), uint32(0x13571357))
	}
}
