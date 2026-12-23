package gui

import (
	"image"
	"math"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/client/keybind"

	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestScrollListBoxReserveRowsPreservesSelection(t *testing.T) {
	g := New(nil)
	t.Cleanup(g.DestroyAll)
	win := NewScrollListBoxRaw(g, nil, StatusEnabled, 0, 0, 120, 40,
		&WindowData{Style: StyleScrollListBox},
		&ScrollListBoxData{Capacity: 1, LineHeight: 10, MultiSelect: 1})
	AddScrollListBoxLine(win, "first")
	win.DispatchWindowMessage(AsWindowEvent(EventListSetSelection, 0, 0))

	ReserveScrollListBoxRows(win, 2)
	AddScrollListBoxLine(win, "second")
	d := scrollListBoxData(win)
	if d.Capacity != 2 || d.ItemCount != 2 {
		t.Fatalf("capacity and count = %d, %d, want 2, 2", d.Capacity, d.ItemCount)
	}
	if got := d.SelectionSlots(); !slices.Equal(got, []uint32{0, ^uint32(0)}) {
		t.Fatalf("selection = %v, want only the first row", got)
	}
	for i, want := range []string{"first", "second"} {
		if got := alloc.GoString16S(d.AllocatedRows()[i].Text[:]); got != want {
			t.Fatalf("row %d = %q, want %q", i, got, want)
		}
	}
}

func TestScrollListBoxNativeEvents(t *testing.T) {
	g := New(nil)
	defer g.alloc.Free()

	var listInput WindowEvent
	parent := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 300, 200, func(_ *Window, e WindowEvent) WindowEventResp {
		switch e.EventCode() {
		case EventListSelection, EventListSecondaryClick, EventControlHeld:
			listInput = e
		}
		return RawEventResp(1)
	})
	draw := WindowData{Window: parent, Style: StyleScrollListBox | StyleMouseTrack}
	win := NewScrollListBoxRaw(g, parent, StatusEnabled, 10, 20, 120, 60, &draw, &ScrollListBoxData{
		Capacity:   4,
		LineHeight: 10,
	})
	if win == nil {
		t.Fatal("NewScrollListBoxRaw returned nil")
	}
	if !insertScrollListBoxLine_4A34B8(win, "alpha", -1) || !insertScrollListBoxLine_4A34B8(win, "beta", -1) {
		t.Fatal("failed to add native listbox lines")
	}
	d := scrollListBoxData(win)
	if d.ItemCount != 2 || d.ContentHeight != 22 {
		t.Fatalf("listbox counts = (%d, %d), want (2, 22)", d.ItemCount, d.ContentHeight)
	}

	checkMouse := func(state input.MouseStateCode, screenY, code, detail, selected int) {
		t.Helper()
		listInput = nil
		if !EventRespBool(win.DispatchInputEvent(&WindowMouseState{State: state, Pos: image.Pt(15, screenY)})) {
			t.Fatalf("mouse state %d was not handled", state)
		}
		if listInput == nil || listInput.EventCode() != code {
			t.Fatalf("mouse state %d sent %v, want event %#x", state, listInput, code)
		}
		arg1, arg2 := listInput.EventArgsC()
		if windowEventArg1Pointer(listInput, arg1) != win.C() || int(arg2) != detail || ScrollListBoxSelection(win) != selected {
			t.Fatalf("event %#x sent (%#x, %d), selection=%d, want (%p, %d), selection=%d",
				code, arg1, int(arg2), ScrollListBoxSelection(win), win.C(), detail, selected)
		}
	}
	checkMouse(input.NOX_MOUSE_LEFT_UP, 25, EventListSelection, 0, 0)
	checkMouse(input.NOX_MOUSE_RIGHT_DRAG_END, 35, EventListSecondaryClick, 1, 0)
	d.RequireSelection = 1
	checkMouse(input.NOX_MOUSE_LEFT_UP, 80, EventListSelection, 0, 0)
	d.RequireSelection = 0
	checkMouse(input.NOX_MOUSE_LEFT_DRAG_END, 19, EventListSelection, -1, -1)
	checkMouse(input.NOX_MOUSE_LEFT_PRESSED, 25, EventControlHeld, 0, -1)
	win.DispatchWindowMessage(AsWindowEvent(0x4013, 1, 0))
	if got := EventRespInt(win.DispatchWindowMessage(AsWindowEvent(0x4014, 0, 0))); got != 1 {
		t.Fatalf("programmatic selection = %d, want 1", got)
	}
	if got := EventRespPtr(win.DispatchWindowMessage(AsWindowEvent(0x4016, 1, 0))); got == nil {
		t.Fatal("0x4016 returned a nil item string")
	}
	replacement := alloc.InternCString16("gamma")
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(replacement)) <= math.MaxUint32 {
		t.Fatalf("replacement string pointer = %p, want native address above 4 GiB", replacement)
	}
	win.DispatchWindowMessage(AsWindowEvent(0x4017, uintptr(unsafe.Pointer(replacement)), 1))
	if got := alloc.GoString16(&d.AllocatedRows()[1].Text[0]); got != "gamma" {
		t.Fatalf("updated item text = %q, want gamma", got)
	}
	shorter := [...]uint16{'A', 0xd800, 0}
	win.DispatchWindowMessage(AsWindowPointerEvent(EventListSetItemText, unsafe.Pointer(&shorter[0]), 1))
	rowText := &d.AllocatedRows()[1].Text
	if rowText[0] != shorter[0] || rowText[1] != shorter[1] {
		t.Fatalf("row buffer changed the original UTF-16 words: %04x", rowText[:2])
	}
	for _, word := range rowText[2:] {
		if word != 0 {
			t.Fatalf("shorter replacement left a nonzero padding word %04x", word)
		}
	}
	win.DispatchWindowMessage(AsWindowEvent(0x400E, 0, 0))
	if d.ItemCount != 1 {
		t.Fatalf("line count after delete = %d, want 1", d.ItemCount)
	}
	win.DispatchWindowMessage(AsWindowEvent(0x400F, 0, 0))
	if d.ItemCount != 0 || d.ContentHeight != 0 {
		t.Fatalf("listbox was not cleared: count=%d height=%d", d.ItemCount, d.ContentHeight)
	}
	win.Destroy()
	g.FreeDestroyed()
}

func TestScrollListBoxFullSelectionHasTerminator(t *testing.T) {
	g := NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	list := NewScrollListBoxRaw(g, nil, StatusEnabled, 0, 0, 120, 48,
		&WindowData{Style: StyleScrollListBox}, &ScrollListBoxData{Capacity: 2, LineHeight: 10, MultiSelect: 1})
	if list == nil {
		t.Fatal("list box creation failed")
	}
	AddScrollListBoxLine(list, "one")
	AddScrollListBoxLine(list, "two")
	list.DispatchWindowMessage(AsWindowEvent(EventListToggleSelection, 1, 0))
	list.DispatchWindowMessage(AsWindowEvent(EventListToggleSelection, 0, 0))
	response := list.DispatchWindowMessage(AsWindowEvent(EventListGetSelection, 0, 0))
	pointer := EventRespPtr(response)
	if pointer == nil || uintptr(pointer) != response.EventRespC() {
		t.Fatalf("list selection pointer %p changed across the native response", pointer)
	}
	selection := unsafe.Slice((*uint32)(pointer), 3)
	if !slices.Equal(selection, []uint32{1, 0, ^uint32(0)}) {
		t.Fatalf("full selection buffer = %v, want two rows followed by a negative terminator", selection)
	}
	list.DispatchWindowMessage(AsWindowEvent(EventListToggleSelection, 1, 0))
	if got := EventRespPtr(list.DispatchWindowMessage(AsWindowEvent(EventListGetSelection, 0, 0))); got != pointer {
		t.Fatalf("removing a row returned selection pointer %p, want %p", got, pointer)
	}
	if !slices.Equal(selection, []uint32{0, ^uint32(0), ^uint32(0)}) {
		t.Fatalf("selection after removing its first entry = %v, want the surviving row and both terminators", selection)
	}
}

func TestScrollListBoxAddTextKeepsNativeCodeUnits(t *testing.T) {
	g := NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	list := NewScrollListBoxRaw(g, nil, StatusEnabled, 0, 0, 80, 60,
		&WindowData{Style: StyleScrollListBox}, &ScrollListBoxData{Capacity: 2, LineHeight: 10})
	if list == nil {
		t.Fatal("list creation failed")
	}
	units := [...]uint16{0xd801, 'A', 0xdfff, '\n', 0}
	if response := list.DispatchWindowMessage(AsWindowPointerEvent(EventListAddText, unsafe.Pointer(&units[0]), ^uintptr(0))); !EventRespBool(response) {
		t.Fatal("native add message failed")
	}
	items := scrollListBoxData(list).AllocatedRows()
	want := [256]uint16{0xd801, 'A', 0xdfff}
	if got := items[0].Text; got != want {
		t.Fatalf("inserted text starts with %x, want %x", got[:5], want[:5])
	}
	items[1].Text[2] = 0x5e10
	items[1].LineHeight = 0xabcd1200
	if response := list.DispatchWindowMessage(AsWindowPointerEvent(EventListAddText, nil, ^uintptr(0))); !EventRespBool(response) {
		t.Fatal("null-text add message failed")
	}
	if items[1].Text[0] != ' ' || items[1].Text[1] != 0 || items[1].Text[2] != 0x5e10 || items[1].LineHeight != 0xabcd120a {
		t.Fatalf("null-text row starts with %x and height word %#x", items[1].Text[:3], items[1].LineHeight)
	}
}

func TestScrollListBoxFocusForwardsNativeWord(t *testing.T) {
	g := NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	var list *Window
	var seen [3]uintptr
	owner := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 100, 100, func(_ *Window, event WindowEvent) WindowEventResp {
		if event.EventCode() == EventControlFocusChanged {
			focus, id := event.EventArgsC()
			seen = [3]uintptr{focus, id, uintptr(list.DrawData().StateFlags)}
		}
		return RawEventResp(0)
	})
	list = NewScrollListBoxRaw(g, nil, StatusEnabled, 0, 0, 80, 60,
		&WindowData{Style: StyleScrollListBox, Window: owner}, &ScrollListBoxData{Capacity: 1})
	if list == nil {
		t.Fatal("list creation failed")
	}
	list.SetID(0x80000002)
	list.DrawData().StateFlags = 0x10
	if ack := EventRespInt(list.DispatchWindowMessage(&RawEvent{Event: EventWindowFocus, Arg1: 0x10001})); ack != 1 {
		t.Fatalf("focus acknowledgement = %d, want 1", ack)
	}
	if want := [3]uintptr{0x10001, 0x80000002, 0x12}; seen != want {
		t.Fatalf("focus notification = %#x, want %#x", seen, want)
	}
}

func TestScrollListBoxOverwriteTrimsItsOwnRows(t *testing.T) {
	g := NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	owner := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 200, 100, func(_ *Window, e WindowEvent) WindowEventResp {
		if e.EventCode() == EventListTrimFirstRows {
			t.Error("the draw owner received a list trim")
		}
		return RawEventResp(0)
	})
	draw := WindowData{Style: StyleScrollListBox, Window: owner}
	list := NewScrollListBoxRaw(g, owner, StatusEnabled, 0, 0, 120, 48, &draw, &ScrollListBoxData{
		Capacity: 3, LineHeight: 10, OverwriteWhenFull: 1,
	})
	if list == nil {
		t.Fatal("list box creation failed")
	}
	trims := 0
	list.SetMessageProc(func(win *Window, e WindowEvent) WindowEventResp {
		if e.EventCode() == EventListTrimFirstRows {
			trims++
		}
		return handleListBoxWindowMessage_4A30D0(win, e)
	})
	for _, text := range []string{"one", "two", "three"} {
		AddScrollListBoxLine(list, text)
	}
	list.DispatchWindowMessage(AsWindowEvent(EventListSetInsertIndex, 0, 0))
	AddScrollListBoxLine(list, "four")
	if got := EventRespInt(list.DispatchWindowMessage(AsWindowPointerEvent(EventListAddText, nil, ^uintptr(0)))); got != 1 {
		t.Fatalf("add message returned %d, want 1", got)
	}
	data := scrollListBoxData(list)
	items := data.AllocatedRows()
	for row, want := range []string{"three", "four", " "} {
		if got := alloc.GoString16S(items[row].Text[:]); got != want {
			t.Fatalf("row %d = %q, want %q", row, got, want)
		}
	}
	if trims != 2 || data.ItemCount != 3 || data.InsertIndex != 3 || data.ContentHeight != 33 {
		t.Fatalf("trim calls %d, row count %d, insert index %d, content height %d", trims, data.ItemCount, data.InsertIndex, data.ContentHeight)
	}
}

func TestScrollListBoxDeleteKeepsSurvivingSelectionAndAlignedScroll(t *testing.T) {
	g := New(nil)
	t.Cleanup(g.DestroyAll)
	list := NewScrollListBoxRaw(g, nil, StatusEnabled, 0, 0, 100, 12,
		&WindowData{Style: StyleScrollListBox}, &ScrollListBoxData{Capacity: 4, LineHeight: 10, MultiSelect: 1})
	if list == nil {
		t.Fatal("list box creation failed")
	}
	for _, text := range []string{"one", "two", "three", "four"} {
		AddScrollListBoxLine(list, text)
	}
	for _, row := range []uintptr{3, 1, 2} {
		list.DispatchWindowMessage(AsWindowEvent(EventListToggleSelection, row, 0))
	}
	data := scrollListBoxData(list)
	data.ScrollOffset = 34
	list.DispatchWindowMessage(AsWindowEvent(EventListDeleteItem, uintptr(^uint32(0)), 0))
	if data.ItemCount != 4 {
		t.Fatalf("negative row argument removed an item, count = %d", data.ItemCount)
	}
	list.DispatchWindowMessage(AsWindowEvent(EventListDeleteItem, 1, 0))
	selection := unsafe.Slice(data.SelectedIndices, data.Capacity)
	if !slices.Equal(selection, []uint32{2, 1, ^uint32(0), ^uint32(0)}) {
		t.Fatalf("selection after deleting row 1 = %v", selection)
	}
	if data.ItemCount != 3 || data.InsertIndex != 3 || data.ScrollOffset != 23 {
		t.Fatalf("after deletion: count %d, insert index %d, scroll offset %d", data.ItemCount, data.InsertIndex, data.ScrollOffset)
	}
	data.ViewportHeight = 0
	list.DispatchWindowMessage(AsWindowEvent(EventListClear, 1, 0))
	if data.ItemCount != 0 || data.ContentHeight != 0 || data.ScrollOffset != 0 {
		t.Fatalf("after clear: count %d, content height %d, scroll offset %d", data.ItemCount, data.ContentHeight, data.ScrollOffset)
	}
}

func TestScrollListBoxReleasesStorageOnClose(t *testing.T) {
	for _, tc := range []struct {
		name       string
		multi      uint32
		notify     bool
		destroyAll bool
	}{
		{name: "single window"},
		{name: "multiple selection with parent", multi: 1},
		{name: "destroy message before close", multi: 1, notify: true},
		{name: "close GUI", multi: 1, destroyAll: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := NewHigh(nil)
			defer g.alloc.Free()
			owner := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 300, 200, nil)
			draw := WindowData{Window: owner, Style: StyleScrollListBox}
			list := NewScrollListBoxRaw(g, owner, StatusEnabled, 10, 20, 120, 60, &draw, &ScrollListBoxData{
				Capacity: 3, LineHeight: 10, MultiSelect: tc.multi,
			})
			if list == nil {
				t.Fatal("list box creation failed")
			}
			defer delete(scrollListBoxExts, list)
			d := scrollListBoxData(list)
			owned := []unsafe.Pointer{list.WidgetData, unsafe.Pointer(d.Items)}
			if tc.multi != 0 {
				owned = append(owned, unsafe.Pointer(d.SelectedIndices))
			}
			if tc.notify {
				list.DispatchWindowMessage(WindowDestroy{})
			}
			if tc.destroyAll {
				g.DestroyAll()
			} else {
				if tc.multi == 0 {
					list.Destroy()
				}
				owner.Destroy()
				g.FreeDestroyed()
			}
			if _, ok := scrollListBoxExts[list]; ok {
				t.Error("closed list box retained its selection state")
			}
			for _, allocation := range owned {
				if allocation == nil || alloc.TryFreePtr(allocation) {
					t.Errorf("list box did not release an owned allocation at %p", allocation)
				}
			}
		})
	}
}

func TestScrollListBoxKeyboardSelectionAndActivation(t *testing.T) {
	g := New(nil)
	defer g.alloc.Free()
	var changes []int
	owner := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 300, 200, func(_ *Window, e WindowEvent) WindowEventResp {
		if e.EventCode() == EventListSelection {
			_, row := e.EventArgsC()
			changes = append(changes, int(row))
		}
		return RawEventResp(0)
	})
	newList := func(multi uint32) *Window {
		draw := WindowData{Window: owner, Style: StyleScrollListBox}
		list := NewScrollListBoxRaw(g, owner, StatusEnabled, 5, 5, 80, 16, &draw, &ScrollListBoxData{
			Capacity: 3, LineHeight: 10, MultiSelect: multi,
		})
		if list == nil {
			t.Fatal("list box creation failed")
		}
		AddScrollListBoxLine(list, "one")
		AddScrollListBoxLine(list, "two")
		return list
	}
	single, multi := newList(0), newList(1)
	defer func() {
		owner.Destroy()
		g.FreeDestroyed()
	}()
	check := func(list *Window, key keybind.Key, pressed, handled bool, want ...int) {
		t.Helper()
		changes = changes[:0]
		if got := EventRespBool(list.DispatchInputEvent(WindowKeyPress{Key: key, Pressed: pressed})); got != handled {
			t.Fatalf("key %d pressed=%t handled=%t, want %t", key, pressed, got, handled)
		}
		if !slices.Equal(changes, want) {
			t.Fatalf("key %d pressed=%t sent %v, want %v", key, pressed, changes, want)
		}
	}
	check(single, keybind.KeyEnter, true, true)
	check(single, keybind.KeyEnter, false, true, -1)
	scrollListBoxData(single).ScrollOffset = 4
	check(single, keybind.KeyDown, true, true, 0)
	if offset := scrollListBoxData(single).ScrollOffset; offset != 0 {
		t.Fatalf("first selection scroll offset = %d, want aligned offset 0", offset)
	}
	check(single, keybind.KeySpace, true, true)
	check(single, keybind.KeySpace, false, true, 0)
	check(single, keybind.KeyLeft, true, true)
	check(single, keybind.KeyA, false, false)
	check(multi, keybind.KeyTab, true, true)
	check(multi, keybind.KeyDown, true, false)
	check(multi, keybind.KeyEnter, false, false)
}

func TestScrollListBoxSelectionMessagesKeepRowsAligned(t *testing.T) {
	g := New(nil)
	defer g.DestroyAll()
	draw := WindowData{Style: StyleScrollListBox}
	list := NewScrollListBoxRaw(g, nil, StatusEnabled, 0, 0, 80, 12, &draw, &ScrollListBoxData{
		Capacity: 4, LineHeight: 10, MultiSelect: 1,
	})
	if list == nil {
		t.Fatal("list box creation failed")
	}
	for _, line := range []string{"one", "", "three"} {
		AddScrollListBoxLine(list, line)
	}
	data := scrollListBoxData(list)
	selection := unsafe.Slice(data.SelectedIndices, data.Capacity)
	send := func(code int, row uint32) {
		list.DispatchWindowMessage(AsWindowEvent(code, uintptr(row), 0))
	}
	send(EventListToggleSelection, 0)
	send(EventListToggleSelection, 1)
	if selection[0] != 0 || int32(selection[1]) != -1 {
		t.Fatalf("toggle on blank row changed the selection to %v", selection)
	}
	send(EventListSetSelection, 2)
	send(EventListSetSelection, 1)
	if selection[0] != 2 || int32(selection[1]) != -1 || data.ScrollOffset != 0 {
		t.Fatalf("selection or viewport changed after setting a blank row: %v, offset %d", selection, data.ScrollOffset)
	}
	send(EventListScrollToRow, 2)
	if data.ScrollOffset != 12 {
		t.Fatalf("scrolling to the last row gave offset %d, want aligned offset 12", data.ScrollOffset)
	}
	send(EventListToggleSelection, ^uint32(0))
	if int32(selection[0]) != -1 {
		t.Fatalf("negative PE32 argument left a selection: %v", selection)
	}
}

func TestSliderNativeRangeAndThumb(t *testing.T) {
	g := New(nil)
	defer g.alloc.Free()

	draw := WindowData{Style: StyleVertSlider}
	win := NewSliderRaw(g, nil, StatusEnabled, 0, 0, 16, 110, &draw, &SliderData{Min: 0, Max: 100})
	if win == nil || win.LastChild() == nil {
		t.Fatal("native slider or thumb was not created")
	}
	win.DispatchWindowMessage(AsWindowEvent(0x400A, 75, 0))
	if got := sliderData(win).Value; got != 75 {
		t.Fatalf("slider value = %d, want 75", got)
	}
	if got := win.LastChild().Offs().Y; got != 25 {
		t.Fatalf("vertical thumb Y = %d, want 25", got)
	}
	win.DispatchWindowMessage(AsWindowEvent(0x400B, 10, 30))
	if d := sliderData(win); d.Min != 10 || d.Max != 30 || d.Value != 10 {
		t.Fatalf("slider range/current = (%d, %d, %d), want (10, 30, 10)", d.Min, d.Max, d.Value)
	}
	win.DispatchWindowMessage(AsWindowEvent(0x400B, 10, 10))
	if d := sliderData(win); d.Min != 10 || d.Max != 10 || d.Value != 10 {
		t.Fatalf("zero slider range/current = (%d, %d, %d), want (10, 10, 10)", d.Min, d.Max, d.Value)
	}
	if got := win.LastChild().Offs().Y; got != 0 {
		t.Fatalf("zero-range vertical thumb Y = %d, want 0", got)
	}
	win.Destroy()
	g.FreeDestroyed()
}

func TestSliderDragUsesMovedThumbAndActualSize(t *testing.T) {
	g := New(nil)
	defer g.alloc.Free()

	var changed uint32
	parent := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 300, 200, func(_ *Window, e WindowEvent) WindowEventResp {
		if e.EventCode() == 0x4009 {
			_, value := e.EventArgsC()
			changed = uint32(value)
		}
		return RawEventResp(1)
	})
	draw := WindowData{Window: parent, Style: StyleVertSlider | StyleMouseTrack}
	slider := NewSliderRaw(g, parent, StatusEnabled, 20, 10, 16, 110, &draw, &SliderData{Min: 0, Max: 100})
	if slider == nil || slider.LastChild() == nil {
		t.Fatal("native slider or thumb was not created")
	}
	thumb := slider.LastChild()
	thumb.SizeVal = image.Pt(16, 20)
	thumb.SetEnd(thumb.Offs().Add(thumb.Size()))
	slider.DispatchWindowMessage(AsWindowEvent(0x400B, 0, 100))

	if got := sliderTrackLength(slider, true); got != 90 {
		t.Fatalf("track length = %d, want 90", got)
	}
	if got := thumb.Offs().Y; got != 90 {
		t.Fatalf("minimum-value thumb Y = %d, want 90", got)
	}

	slider.DispatchWindowMessage(AsWindowEvent(0x400A, 50, 0))
	if got := thumb.Offs().Y; got != 45 {
		t.Fatalf("midpoint thumb Y = %d, want 45", got)
	}

	// The input loop moves draggable windows before dispatching PRESSED. The
	// slider must read that physical position instead of recentering the thumb
	// around the cursor (which can be anywhere inside the 20-pixel thumb).
	thumb.SetPos(image.Pt(7, 30))
	cursorNearTop := slider.GlobalPos().Add(image.Pt(2, 31))
	thumb.DispatchInputEvent(&WindowMouseState{State: input.NOX_MOUSE_LEFT_PRESSED, Pos: cursorNearTop})
	if got := sliderData(slider).Value; got != 67 {
		t.Fatalf("value after moved-thumb drag = %d, want 67", got)
	}
	if changed != 67 {
		t.Fatalf("notified value after moved-thumb drag = %d, want 67", changed)
	}
	if got := thumb.Offs(); got != image.Pt(0, 30) {
		t.Fatalf("thumb position after drag = %v, want (0,30)", got)
	}

	// A release may be the first event observed at the final mouse position.
	// Synchronize from the already-moved thumb before sending completion.
	thumb.DispatchInputEvent(&WindowMouseState{State: input.NOX_MOUSE_LEFT_DOWN, Pos: cursorNearTop})
	thumb.SetPos(image.Pt(0, sliderTrackLength(slider, true)))
	thumb.DispatchInputEvent(&WindowMouseState{State: input.NOX_MOUSE_LEFT_UP, Pos: cursorNearTop})
	if got := sliderData(slider).Value; got != 0 {
		t.Fatalf("value after release at bottom = %d, want 0", got)
	}

	parent.Destroy()
	g.FreeDestroyed()
}

func TestScrollListBoxSliderDragKeepsThumbAtBottom(t *testing.T) {
	g := New(nil)
	defer g.alloc.Free()

	parent := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 300, 200, nil)
	draw := WindowData{Window: parent, Style: StyleScrollListBox | StyleMouseTrack}
	win := NewScrollListBoxRaw(g, parent, StatusEnabled, 10, 20, 120, 60, &draw, &ScrollListBoxData{
		Capacity:      10,
		LineHeight:    10,
		OwnsScrollbar: 1,
	})
	if win == nil {
		t.Fatal("NewScrollListBoxRaw returned nil")
	}
	for i := 0; i < 10; i++ {
		if !insertScrollListBoxLine_4A34B8(win, "line", -1) {
			t.Fatalf("failed to add line %d", i)
		}
	}

	d := scrollListBoxData(win)
	slider := scrollListBoxWindow(d.ScrollSlider)
	if slider == nil || slider.LastChild() == nil {
		t.Fatal("listbox slider or thumb was not created")
	}
	sd := sliderData(slider)
	if sd.Max != 53 {
		t.Fatalf("slider maximum = %d, want 53", sd.Max)
	}

	// Exercise the same path as holding and dragging the thumb: the input loop
	// first moves the draggable child, then the button forwards PRESSED to the
	// slider. Keep the cursor off-center to catch unwanted drag jumps.
	thumb := slider.LastChild()
	thumb.SetPos(image.Pt(0, sliderTrackLength(slider, true)))
	nearThumbTop := slider.GlobalPos().Add(image.Pt(slider.Size().X/2, sliderTrackLength(slider, true)+1))
	thumb.DispatchInputEvent(&WindowMouseState{State: input.NOX_MOUSE_LEFT_PRESSED, Pos: nearThumbTop})

	if got := int(d.ScrollOffset); got != 51 {
		t.Fatalf("listbox bottom offset = %d, want 51", got)
	}
	if got := sd.Value; got != sd.Min {
		t.Fatalf("slider value after bottom drag = %d, want minimum %d", got, sd.Min)
	}
	if got, want := slider.LastChild().Offs().Y, sliderTrackLength(slider, true); got != want {
		t.Fatalf("thumb Y after bottom drag = %d, want %d", got, want)
	}
	thumbY := thumb.Offs().Y
	sd.Max, sd.PixelsPerValueBits = 50, 0
	win.DispatchWindowMessage(AsWindowPointerEvent(EventSliderChanged, slider.C(), 0xFFFF0000))
	if d.ScrollOffset != 50 || sd.Max != 53 || sd.PixelsPerValueBits == 0 {
		t.Fatalf("drag should apply the 16-bit value and refresh the range: offset %d, slider %+v", d.ScrollOffset, sd)
	}
	if sd.Value != sd.Min || thumb.Offs().Y != thumbY {
		t.Fatalf("refresh moved the thumb: Y %d, value %d", thumb.Offs().Y, sd.Value)
	}

	win.Destroy()
	g.FreeDestroyed()
}

func TestScrollListBoxResizeRelayoutsAndKeepsControlsWorking(t *testing.T) {
	g := New(nil)
	defer g.alloc.Free()

	parent := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 300, 200, nil)
	draw := WindowData{Window: parent, Style: StyleScrollListBox | StyleMouseTrack}
	win := NewScrollListBoxRaw(g, parent, StatusEnabled, 10, 20, 120, 60, &draw, &ScrollListBoxData{
		Capacity:      10,
		LineHeight:    10,
		OwnsScrollbar: 1,
	})
	if win == nil {
		t.Fatal("NewScrollListBoxRaw returned nil")
	}
	for i := 0; i < 10; i++ {
		if !insertScrollListBoxLine_4A34B8(win, "line", -1) {
			t.Fatalf("failed to add line %d", i)
		}
	}

	if got := win.SetSize(image.Pt(150, 90)); got != 0 {
		t.Fatalf("SetSize returned %d, want 0", got)
	}
	d := scrollListBoxData(win)
	up := scrollListBoxWindow(d.ScrollUpButton)
	down := scrollListBoxWindow(d.ScrollDownButton)
	slider := scrollListBoxWindow(d.ScrollSlider)
	if up == nil || down == nil || slider == nil || slider.LastChild() == nil {
		t.Fatal("resized listbox controls are missing")
	}
	if got := up.Offs(); got != image.Pt(140, 0) {
		t.Fatalf("up button position = %v, want (140,0)", got)
	}
	if got := down.Offs(); got != image.Pt(140, 80) {
		t.Fatalf("down button position = %v, want (140,80)", got)
	}
	if got := slider.Offs(); got != image.Pt(140, 10) {
		t.Fatalf("slider position = %v, want (140,10)", got)
	}
	if got := slider.Size(); got != image.Pt(10, 70) {
		t.Fatalf("slider size = %v, want (10,70)", got)
	}
	if got := d.ViewportHeight; got != 90 {
		t.Fatalf("viewport height = %d, want 90", got)
	}
	sd := sliderData(slider)
	if sd == nil || sd.Max != 23 {
		t.Fatalf("resized slider range = %+v, want maximum 23", sd)
	}
	if got := sliderTrackLength(slider, true); got != 60 {
		t.Fatalf("resized slider track = %d, want 60", got)
	}

	// Exercise the actual button path with a stale slider range.
	sd.Max, sd.PixelsPerValueBits = 1, 0
	down.DispatchInputEvent(&WindowMouseState{State: input.NOX_MOUSE_LEFT_DOWN})
	down.DispatchInputEvent(&WindowMouseState{State: input.NOX_MOUSE_LEFT_UP})
	if got := d.ScrollOffset; got != 12 {
		t.Fatalf("offset after down button = %d, want 12", got)
	}
	if sd.Max != 23 || sd.Value != 11 || sd.PixelsPerValueBits == 0 {
		t.Fatalf("down button left an incorrect slider range or value: %+v", sd)
	}
	up.DispatchInputEvent(&WindowMouseState{State: input.NOX_MOUSE_LEFT_DOWN})
	up.DispatchInputEvent(&WindowMouseState{State: input.NOX_MOUSE_LEFT_UP})
	if got := d.ScrollOffset; got != 0 {
		t.Fatalf("offset after up button = %d, want 0", got)
	}

	// Then drag the resized track to its lower endpoint. The list offset is
	// clamped to content height while the thumb remains at the endpoint.
	thumb := slider.LastChild()
	thumb.SetPos(image.Pt(0, sliderTrackLength(slider, true)))
	nearThumbTop := slider.GlobalPos().Add(image.Pt(slider.Size().X/2, sliderTrackLength(slider, true)+1))
	thumb.DispatchInputEvent(&WindowMouseState{State: input.NOX_MOUSE_LEFT_PRESSED, Pos: nearThumbTop})
	if got := d.ScrollOffset; got != 21 {
		t.Fatalf("bottom offset after resize = %d, want 21", got)
	}
	if got := thumb.Offs().Y; got != sliderTrackLength(slider, true) {
		t.Fatalf("thumb Y after resized drag = %d, want %d", got, sliderTrackLength(slider, true))
	}

	parent.Destroy()
	g.FreeDestroyed()
}

func TestScrollListBoxTitleAndImageControlGeometry(t *testing.T) {
	render := listBoxTestRender(t)
	g := New(render)
	defer g.alloc.Free()
	draw := WindowData{Style: StyleScrollListBox}
	draw.SetFont(render.Fonts.FontPtrByName("default"))
	list := NewScrollListBoxRaw(g, nil, StatusEnabled|StatusImage, 13, 19, 119, 51, &draw, &ScrollListBoxData{
		OwnsScrollbar: 1,
	})
	if list == nil {
		t.Fatal("list creation failed")
	}
	defer func() {
		list.Destroy()
		g.FreeDestroyed()
	}()
	state := scrollListBoxData(list)
	up := scrollListBoxWindow(state.ScrollUpButton)
	down := scrollListBoxWindow(state.ScrollDownButton)
	slider := scrollListBoxWindow(state.ScrollSlider)
	geometry := func() [4]image.Point {
		return [4]image.Point{up.Offs(), down.Offs(), slider.Offs(), slider.Size()}
	}
	before := geometry()
	beforeHeight := state.ViewportHeight
	caption := [...]uint16{0xD801, 'T', 0}
	list.DispatchWindowMessage(AsWindowPointerEvent(EventStaticTextSetText, unsafe.Pointer(&caption[0]), 0))
	if got := list.DrawData().text; got != [64]uint16{0xD801, 'T'} {
		t.Fatalf("caption units = %x", got)
	}
	if geometry() != before || state.ViewportHeight != beforeHeight {
		t.Fatal("setting the ordinary list caption changed its geometry")
	}

	list.SetSize(image.Pt(150, 90))
	want := [4]image.Point{{140, 0}, {140, 77}, {141, 13}, {9, 70}}
	if got := geometry(); got != want {
		t.Fatalf("resized controls = %v, want %v", got, want)
	}
	fontHeight := render.FontHeight(list.DrawData().Font())
	if got := int(state.ViewportHeight); got != 90-fontHeight {
		t.Fatalf("resized viewport height = %d, want %d", got, 90-fontHeight)
	}
}

func TestScrollListBoxConstructorUsesCaptionFontHeight(t *testing.T) {
	render := listBoxTestRender(t)
	g := New(render)
	t.Cleanup(g.DestroyAll)
	draw := WindowData{Style: StyleScrollListBox}
	draw.SetText("Caption")
	draw.SetFont(render.Fonts.FontPtrByName("default"))
	options := ScrollListBoxData{Capacity: 1, LineHeight: 0x8000, OwnsScrollbar: 1}
	list := NewScrollListBoxRaw(g, nil, StatusEnabled|StatusImage, 0, 0, 119, 51, &draw, &options)
	if list == nil {
		t.Fatal("list creation failed")
	}
	fontHeight := render.FontHeight(list.DrawData().Font())
	state := scrollListBoxData(list)
	if int(options.LineHeight) != fontHeight || int(state.ViewportHeight) != 51-fontHeight {
		t.Fatalf("line height %d, viewport %d, font height %d", options.LineHeight, state.ViewportHeight, fontHeight)
	}
	slider := scrollListBoxWindow(state.ScrollSlider)
	if got := slider.LastChild().Offs(); got != (image.Point{}) {
		t.Fatalf("initial thumb position = %v, want the origin", got)
	}
	SetScrollListBoxTextMode(list)
	if int(state.ViewportHeight) != 50-fontHeight {
		t.Fatalf("text viewport height = %d, want %d", state.ViewportHeight, 50-fontHeight)
	}
}

func TestScrollListBoxAssignSliderKeepsRange(t *testing.T) {
	g := NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	parent := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 200, 120, nil)
	list := NewScrollListBoxRaw(g, parent, StatusEnabled, 0, 0, 100, 80,
		&WindowData{Style: StyleScrollListBox}, &ScrollListBoxData{})
	slider := NewSliderRaw(g, parent, StatusEnabled, 95, 0, 10, 80,
		&WindowData{Style: StyleVertSlider, Window: parent}, &SliderData{Max: 50, Value: 25})
	if list == nil || slider == nil {
		t.Fatal("list or slider creation failed")
	}
	before := *sliderData(slider)
	list.DispatchWindowMessage(AsWindowPointerEvent(EventListSetScrollbar, slider.C(), 0))
	if scrollListBoxData(list).ScrollSlider != slider.C() {
		t.Fatal("list did not retain the slider pointer")
	}
	if got := *sliderData(slider); got != before {
		t.Fatalf("assigning the slider changed its range or value: %+v, want %+v", got, before)
	}
	if slider.Parent() != parent || slider.DrawData().Window != parent {
		t.Fatal("assigning the slider changed its parent or notification owner")
	}
}

func TestScrollListBoxMouseWheel(t *testing.T) {
	g := New(nil)
	defer g.alloc.Free()

	parent := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 300, 200, nil)
	newList := func(y int, multiple bool) *Window {
		draw := WindowData{Window: parent, Style: StyleScrollListBox | StyleMouseTrack}
		multi := uint32(0)
		if multiple {
			multi = 1
		}
		win := NewScrollListBoxRaw(g, parent, StatusEnabled, 10, y, 120, 30, &draw, &ScrollListBoxData{
			Capacity:      6,
			LineHeight:    10,
			OwnsScrollbar: 1,
			MultiSelect:   multi,
		})
		if win == nil {
			t.Fatal("NewScrollListBoxRaw returned nil")
		}
		for i := 0; i < 6; i++ {
			if !insertScrollListBoxLine_4A34B8(win, "line", -1) {
				t.Fatalf("failed to add line %d", i)
			}
		}
		return win
	}

	single := newList(0, false)
	for i, step := range []struct {
		event     input.MouseStateCode
		selection int
		offset    uint16
	}{
		{input.NOX_MOUSE_WHEEL_DOWN, 0, 0},
		{input.NOX_MOUSE_WHEEL_DOWN, 1, 0},
		{input.NOX_MOUSE_WHEEL_DOWN, 2, 12},
		{input.NOX_MOUSE_WHEEL_DOWN, 3, 23},
		{input.NOX_MOUSE_WHEEL_DOWN, 4, 34},
		{input.NOX_MOUSE_WHEEL_DOWN, 5, 45},
		{input.NOX_MOUSE_WHEEL_UP, 4, 45},
		{input.NOX_MOUSE_WHEEL_UP, 3, 34},
	} {
		event := AsWindowEvent(int(step.event), 15|20<<16, 0)
		if !EventRespBool(single.DispatchInputEvent(event)) {
			t.Fatalf("wheel event %d was not handled", i)
		}
		if selection, offset := ScrollListBoxSelection(single), scrollListBoxData(single).ScrollOffset; selection != step.selection || offset != step.offset {
			t.Fatalf("wheel event %d: selection=%d offset=%d, want %d,%d", i, selection, offset, step.selection, step.offset)
		}
		if step.offset == 45 {
			// The last row step can extend past the range of the thumb.
			slider := scrollListBoxWindow(scrollListBoxData(single).ScrollSlider)
			if got := sliderData(slider).Value; got != 5 {
				t.Fatalf("thumb value past its lower endpoint = %d, want 5", got)
			}
		}
	}

	multiple := newList(40, true)
	md := scrollListBoxData(multiple)
	multiple.DispatchInputEvent(AsWindowEvent(int(input.NOX_MOUSE_WHEEL_DOWN), 15|50<<16, 0))
	if got := md.ScrollOffset; got == 0 {
		t.Fatal("multi-select wheel-down did not scroll the viewport")
	}
	multiple.DispatchInputEvent(AsWindowEvent(int(input.NOX_MOUSE_WHEEL_UP), 15|50<<16, 0))
	if got := md.ScrollOffset; got != 0 {
		t.Fatalf("multi-select wheel-up offset = %d, want 0", got)
	}

	parent.Destroy()
	g.FreeDestroyed()
}

func TestScrollListBoxTextWheelPreservesReadingPosition(t *testing.T) {
	g := New(nil)
	t.Cleanup(g.DestroyAll)
	list := NewScrollListBoxRaw(g, nil, StatusEnabled, 0, 0, 160, 34,
		&WindowData{Style: StyleScrollListBox}, &ScrollListBoxData{
			Capacity: 6, LineHeight: 10, KeepInsertedLineVisible: 1, OverwriteWhenFull: 1, OwnsScrollbar: 1,
		})
	SetScrollListBoxTextMode(list)
	d := scrollListBoxData(list)
	for _, line := range []string{"one", "two", "three", "four", "five", "six"} {
		AddScrollListBoxLine(list, line)
	}
	if got := d.ScrollOffset; got != 33 {
		t.Fatalf("initial offset = %d, want 33", got)
	}
	if !EventRespBool(list.DispatchInputEvent(&WindowMouseState{State: input.NOX_MOUSE_WHEEL_UP, Wheel: 2})) {
		t.Fatal("text wheel event was ignored")
	}
	if offset, selected := d.ScrollOffset, ScrollListBoxSelection(list); offset != 11 || selected != -1 {
		t.Fatalf("after two upward detents, offset = %d and selection = %d, want 11 and -1", offset, selected)
	}
	AddScrollListBoxLine(list, "seven")
	if got := d.ScrollOffset; got != 0 {
		t.Fatalf("adding a line at capacity should keep row two in view, offset = %d", got)
	}
	if got := alloc.GoString16S(d.AllocatedRows()[5].Text[:]); got != "seven" || d.ItemCount != 6 {
		t.Fatalf("newest line = %q, count = %d", got, d.ItemCount)
	}
	list.DispatchInputEvent(&WindowMouseState{State: input.NOX_MOUSE_WHEEL_DOWN, Wheel: -10})
	AddScrollListBoxLine(list, "eight")
	if got := int(d.ScrollOffset); got != scrollListBoxMaxOffset(d) {
		t.Fatalf("new output should follow the bottom, offset = %d", got)
	}
}

func TestScrollListBoxTextWheelReachesBottomOfSingleWrappedItem(t *testing.T) {
	g := New(nil)
	t.Cleanup(g.DestroyAll)
	parent := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 200, 200, nil)
	list := NewScrollListBoxRaw(g, parent, StatusEnabled, 0, 0, 160, 34,
		&WindowData{Style: StyleScrollListBox}, &ScrollListBoxData{Capacity: 1, LineHeight: 10})
	slider := NewSliderRaw(g, parent, StatusEnabled, 160, 10, 10, 16,
		&WindowData{Style: StyleVertSlider}, &SliderData{})
	up := g.NewWindowRaw(parent, StatusEnabled, 160, 0, 10, 10, nil)
	down := g.NewWindowRaw(parent, StatusEnabled, 160, 26, 10, 10, nil)
	AttachScrollListBoxControls(list, up, down, slider)
	SetScrollListBoxTextMode(list)
	d := scrollListBoxData(list)
	AddScrollListBoxLine(list, "wrapped text")
	d.Items.LineHeight = 88 // Eight wrapped lines stored in a single list item.
	reflowScrollListBox_4A3A70(list, false)
	if !EventRespBool(slider.DispatchInputEvent(AsWindowEvent(int(input.NOX_MOUSE_WHEEL_DOWN), 0, 0))) {
		t.Fatal("wheel event over the sibling scrollbar was ignored")
	}
	if got := d.ScrollOffset; got != 11 {
		t.Fatalf("legacy wheel event scrolled %d pixels, want 11", got)
	}
	list.DispatchInputEvent(&WindowMouseState{State: input.NOX_MOUSE_WHEEL_DOWN, Wheel: -10})
	if got := d.ScrollOffset; got != 56 {
		t.Fatalf("maximum offset = %d, want 56", got)
	}
	if got := sliderData(slider).Value; got != 2 {
		t.Fatalf("thumb at bottom = %d, want the two-pixel legacy allowance", got)
	}
	list.Destroy()
	g.FreeDestroyed()
	if EventRespBool(slider.DispatchInputEvent(AsWindowEvent(int(input.NOX_MOUSE_WHEEL_UP), 0, 0))) {
		t.Fatal("the scrollbar still forwards wheel input to the destroyed list")
	}
}

func TestScrollListBoxUsesNativeHeightByte(t *testing.T) {
	g := New(nil)
	t.Cleanup(g.DestroyAll)
	for _, textOnly := range []bool{false, true} {
		list := NewScrollListBoxRaw(g, nil, StatusEnabled, 0, 0, 80, 50,
			&WindowData{Style: StyleScrollListBox}, &ScrollListBoxData{Capacity: 1, LineHeight: 266})
		if list == nil {
			t.Fatal("list creation failed")
		}
		wantHeight := uint32(10)
		if textOnly {
			SetScrollListBoxTextMode(list)
			wantHeight = 266
		}
		AddScrollListBoxLine(list, "first row")
		data := scrollListBoxData(list)
		if data.Items.LineHeight != wantHeight || data.ContentHeight != wantHeight+1 {
			t.Fatalf("text mode %t gave height %d and content %d, want %d and %d",
				textOnly, data.Items.LineHeight, data.ContentHeight, wantHeight, wantHeight+1)
		}
	}
}

func TestEntryFieldNativeSetAndGet(t *testing.T) {
	g := New(nil)
	defer g.alloc.Free()

	parent := g.NewWindowRaw(nil, StatusEnabled, 0, 0, 300, 200, nil)
	draw := WindowData{Window: parent, Style: StyleEntryField}
	win := NewEntryFieldRaw(g, parent, StatusEnabled, 10, 20, 120, 20, &draw, &EntryFieldData{TextCapacity: 8})
	if win == nil {
		t.Fatal("NewEntryFieldRaw returned nil")
	}
	str := alloc.InternCString16("abcdefghi")
	win.DispatchWindowMessage(AsWindowEvent(EventEntrySetText, uintptr(unsafe.Pointer(str)), 0))
	d := entryFieldData(win)
	if got := alloc.GoString16(&d.Text[0]); got != "abcdefghi" {
		t.Fatalf("native entry text = %q, want %q", got, "abcdefghi")
	}
	d.Text[256], d.Text[257], d.TextLengths = 0x41, 0x42, 2<<16|9
	isolated, free := alloc.New([2]uint16{})
	defer free()
	*isolated = [2]uint16{0xd83d, 0}
	win.DispatchWindowMessage(AsWindowEvent(EventEntrySetText, uintptr(unsafe.Pointer(isolated)), 0))
	if d.Text[0] != 0xd83d || d.Text[1] != 0 || d.Text[2] != 0 {
		t.Fatalf("native entry replaced code units with %#x", d.Text[:3])
	}
	if d.TextLengths != 1 || d.Text[256] != 0 || d.Text[257] != 0x42 {
		t.Fatalf("native entry lengths = %#x, composition = %#x", d.TextLengths, d.Text[256:258])
	}
	SetEntryFieldValue(win, "abcdefghi")
	if got := EntryFieldValue(win); got != "abcdefg" {
		t.Fatalf("programmatic Go entry text = %q, want %q", got, "abcdefg")
	}
	if got := EventRespPtr(win.DispatchWindowMessage(AsWindowEvent(EventEntryGetData, 0, 0))); got != win.WidgetData {
		t.Fatalf("entry data pointer = %p, want %p", got, win.WidgetData)
	}
	win.Destroy()
	g.FreeDestroyed()
}
