package opennox

import (
	"fmt"
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestSaveListSelectedSlotNative(t *testing.T) {
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	draw := gui.WindowData{Style: gui.StyleScrollListBox | gui.StyleMouseTrack}
	win := gui.NewScrollListBoxRaw(g, nil, gui.StatusEnabled, 0, 0, 200, 300, &draw,
		&gui.ScrollListBoxData{Capacity: maxSaveSlots, LineHeight: 17})
	if win == nil {
		t.Fatal("native save list constructor returned nil")
	}
	d := (*gui.ScrollListBoxData)(win.WidgetData)
	if unsafe.Sizeof(uintptr(0)) == 8 {
		if uintptr(unsafe.Pointer(win)) <= uintptr(^uint32(0)) || uintptr(win.WidgetData) <= uintptr(^uint32(0)) {
			t.Fatal("save list must exercise native pointers above 4 GiB")
		}
		if unsafe.Offsetof(d.ScrollSlider) != 48 {
			t.Fatalf("LP64 slider offset=%d, want the former PE32 selection offset 48", unsafe.Offsetof(d.ScrollSlider))
		}
	}
	for i := range maxSaveSlots {
		win.DispatchWindowMessage(&WindowListAddText{Text: fmt.Sprintf("slot %d", i), ColorIndex: -1})
	}
	if ind, ok := saveListSelectedSlot(win, maxSaveSlots); ind != -1 || ok {
		t.Fatalf("unselected list = (%d, %t), want (-1, false)", ind, ok)
	}
	var slots [maxSaveSlots]server.SaveGameInfo
	for selected := range slots {
		name := fmt.Sprintf("SAVE%04d", selected)
		if selected == 0 {
			name = "AUTOSAVE"
		}
		if got := legacy.CampaignSlotName(selected); got != name {
			t.Fatalf("row %d: slot name %q, want %q", selected, got, name)
		}
		copy(slots[selected].PathBuf[:], "Save\\"+name+"\\Player.plr")
		win.DispatchWindowMessage(gui.AsWindowEvent(0x4013, uintptr(selected), 0))
		before := *d
		if got, ok := confirmedCampaignSave(win, slots[:]); !ok || got != name {
			t.Fatalf("confirmation row %d = (%q, %t), want %q", selected, got, ok, name)
		}
		if ind, ok := saveListSelectedSlot(win, maxSaveSlots); ind != selected || !ok {
			t.Fatalf("native selected slot = (%d, %t), want (%d, true)", ind, ok, selected)
		}
		if *d != before {
			t.Fatal("read-only slot query changed widget data")
		}
	}
	// A real unrelated native Window pointer in the LP64 slider field must
	// never become an array index or replace the list's selected slot.
	slider := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, nil)
	d.ScrollSlider = unsafe.Pointer(slider)
	t.Cleanup(func() { d.ScrollSlider = nil })
	win.DispatchWindowMessage(gui.AsWindowEvent(0x4013, 1, 0))
	if ind, ok := saveListSelectedSlot(win, maxSaveSlots); ind != 1 || !ok {
		t.Fatalf("native slot with slider pointer = (%d, %t), want (1, true)", ind, ok)
	}
	if slider.Size() != image.Pt(10, 10) {
		t.Fatal("query changed the unrelated slider window")
	}
	if ind, ok := saveListSelectedSlot(win, 1); ind != 1 || ok {
		t.Fatalf("slot beyond save array = (%d, %t), want (1, false)", ind, ok)
	}
}

func TestSaveListSelectedSlotBounds(t *testing.T) {
	if ind, ok := saveListSelectedSlot(nil, maxSaveSlots); ind != -1 || ok {
		t.Fatalf("nil list = (%d, %t), want (-1, false)", ind, ok)
	}
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	win := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, nil)
	for _, value := range []int{-2, -1, 0, 1, maxSaveSlots - 1, maxSaveSlots, 1 << 30} {
		calls := 0
		win.SetMessageProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
			calls++
			a, b := ev.EventArgsC()
			if ev.EventCode() != 0x4014 || a != 0 || b != 0 {
				t.Fatal("slot selection used a write or a nonzero query argument")
			}
			return gui.RawEventResp(uintptr(uint32(int32(value))))
		})
		for _, count := range []int{-1, 0, 1, maxSaveSlots} {
			before := calls
			ind, ok := saveListSelectedSlot(win, count)
			want := value >= 0 && value < count
			if ok != want || (count > 0 && ind != value) || (count <= 0 && calls != before) {
				t.Fatalf("value %d count %d returned (%d, %t), want valid=%t", value, count, ind, ok, want)
			}
		}
	}
	win.SetMessageProc(nil)
	if _, ok := saveListSelectedSlot(win, maxSaveSlots); ok {
		t.Fatal("nil native response was treated as autosave slot 0")
	}
	win.Destroy()
	if _, ok := saveListSelectedSlot(win, maxSaveSlots); ok {
		t.Fatal("destroyed list was treated as autosave slot 0")
	}
}
