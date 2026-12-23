//go:build cgo

package legacy

import (
	"image"
	"slices"
	"testing"

	"golang.org/x/image/font"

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

type listBoxMeasureWidthTestRender struct {
	*roundOverlayTestRender
	widths []int
}

func (r *listBoxMeasureWidthTestRender) GetStringSizeWrapped(face font.Face, text string, width int) image.Point {
	r.widths = append(r.widths, width)
	return r.renderer.GetStringSizeWrapped(face, text, width)
}

func TestGame3ListBoxAppendOriginalMeasurementWidth4A3BB5(t *testing.T) {
	render := &listBoxMeasureWidthTestRender{roundOverlayTestRender: newRoundOverlayTestRender(t)}
	oldClient := GetClient
	t.Cleanup(func() { GetClient = oldClient })
	GetClient = func() Client { return clientMeterWindowTestClient{render: render} }

	items, freeItems := alloc.MakeHigh([]gui.ScrollListBoxItem{}, 2)
	t.Cleanup(freeItems)
	list, freeList := alloc.NewHigh(gui.ScrollListBoxData{})
	t.Cleanup(freeList)
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	text := [...]wchar2_t{'A', 'A', 0}
	for _, tc := range []struct {
		windowWidth   int
		ownsScrollbar uint32
	}{
		{windowWidth: 7},
		{windowWidth: 17, ownsScrollbar: 1},
		{windowWidth: 16, ownsScrollbar: 1},
		{windowWidth: 24, ownsScrollbar: 1},
	} {
		*list = gui.ScrollListBoxData{Items: &items[0], Capacity: 2, OwnsScrollbar: tc.ownsScrollbar, ViewportHeight: 48}
		win := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, tc.windowWidth, 48, nil)
		win.WidgetData = list.CWidgetData()
		nox_xxx_wndListBoxAddLine_4A3AC0(&text[0], -1, (*nox_window)(win.C()))
		if list.ItemCount != 1 {
			t.Fatalf("window width %d appended %d rows, want 1", tc.windowWidth, list.ItemCount)
		}
		win.Destroy()
		g.FreeDestroyed()
	}
	if want := []int{0, 0, -1, 7}; !slices.Equal(render.widths, want) {
		t.Errorf("wrapped widths %v, want %v from GAME.EXE", render.widths, want)
	}
}
