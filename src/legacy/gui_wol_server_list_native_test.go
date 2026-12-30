//go:build cgo

package legacy

import (
	"bytes"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestWOLNativeWheelReloadsSender438EF0(t *testing.T) {
	// In the original wheel-down case at 00438F1D the master receives the old
	// arrow, then each column receives the arrow installed during that call.
	g := newWidgetCallbackGUI(t)
	t.Cleanup(g.DestroyAll)
	saved := wolWindows
	t.Cleanup(func() { wolWindows = saved })
	source := gui.NewScrollListBoxRaw(g, nil, gui.StatusEnabled, 0, 0, 100, 60,
		&gui.WindowData{Style: gui.StyleScrollListBox}, &gui.ScrollListBoxData{})
	if source == nil {
		t.Fatal("could not create source list")
	}
	data := (*gui.ScrollListBoxData)(source.WidgetData)
	oldArrow := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, nil)
	newArrow := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, nil)
	data.ScrollDownButton = oldArrow.C()
	var calls [][2]uintptr
	for i := range 1 + len(wolWindows.gameColumns) {
		win := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 60, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
			if event.EventCode() == gui.EventControlActivated {
				arrow, detail := event.EventArgsC()
				if detail != 0 {
					t.Errorf("wheel forwarded detail %d, want zero", detail)
				}
				calls = append(calls, [2]uintptr{uintptr(i), arrow})
				if i == 0 {
					data.ScrollDownButton = newArrow.C()
				}
			}
			return nil
		})
		if i == 0 {
			wolWindows.gameList = (*nox_window)(win.C())
		} else {
			wolWindows.gameColumns[i-1] = (*nox_window)(win.C())
		}
	}
	if got := sub_438EF0((*nox_window)(source.C()), 20, 0, 0); got != 0 {
		t.Errorf("wheel response %d, want 0", got)
	}
	want := [][2]uintptr{{0, uintptr(oldArrow.C())}}
	for i := range wolWindows.gameColumns {
		want = append(want, [2]uintptr{uintptr(i + 1), uintptr(newArrow.C())})
	}
	if !slices.Equal(calls, want) {
		t.Errorf("wheel dispatches %v, want %v", calls, want)
	}
}

func TestWOLServerListKeepsPackedRecordsAndNativeRows(t *testing.T) {
	head := sub_4A0020()
	initialized := memmap.PtrUint32(0x5D4594, 1305808)
	sortMode := WOLServerSortMode_5AFB30()
	savedHead, savedInit, savedSort := *head, *initialized, *sortMode
	nox_common_list_clear_425760(head)
	*initialized, *sortMode = 1, 0
	t.Cleanup(func() {
		sub_49FFA0(0)
		*head, *initialized, *sortMode = savedHead, savedInit, savedSort
	})

	makeRecord := func(id uint32, name string) *Nox_gui_server_ent_t {
		srv := &Nox_gui_server_ent_t{ResultIndex: id, PingMilliseconds: 777, CurrentPlayerCount: 9, NewGame: 0xba}
		copy(srv.ServerNameText[:], name)
		srv.SetAddr("127.0.0.1")
		srv.SetPort(18590)
		return srv
	}
	first := makeRecord(1, "Arena")
	second := makeRecord(2, "arena")
	if got := nox_wol_servers_addResult_4A0030(first.C()); got != 0 {
		t.Fatalf("first insertion index = %d", got)
	}
	if got := nox_wol_servers_addResult_4A0030(second.C()); got != 0 {
		t.Fatalf("equal names must insert before the existing row, got index %d", got)
	}
	entry := sub_4A0490(1)
	if entry == nil || entry != sub_4A04C0(1) || sub_4A0490(2) != sub_4A04C0(0) {
		t.Fatal("record lookup lost native identity or order")
	}
	rows := func(p unsafe.Pointer) []byte { return unsafe.Slice((*byte)(p), 169) }
	if !bytes.Equal(rows(unsafe.Pointer(first)), rows(unsafe.Pointer(entry))) {
		t.Fatal("insertion changed a byte in the packed server payload")
	}
	row, free := alloc.NewHigh(nox_window{})
	t.Cleanup(free)
	nox_wol_server_row_set(entry, row)
	if wolServerNode(unsafe.Pointer(entry)).row != row || !bytes.Equal(rows(unsafe.Pointer(first)), rows(unsafe.Pointer(entry))) {
		t.Fatal("row identity overlapped the packed server payload")
	}
	if sub_4A0410(internCStr("127.0.0.1"), 18590) != 0 || sub_4A0410(internCStr("127.0.0.1"), 18591) != 1 {
		t.Fatal("address/port lookup missed the inserted records")
	}

	secondEntry := sub_4A0490(2)
	secondRow, freeSecondRow := alloc.NewHigh(nox_window{})
	t.Cleanup(freeSecondRow)
	nox_wol_server_row_set(secondEntry, secondRow)
	listMode := LobbyListMode_59C570()
	SetLobbyListMode_59C570(0)
	t.Cleanup(func() { SetLobbyListMode_59C570(listMode) })
	if got := sub_4A0390(); got != nil {
		t.Fatalf("resort result = %p, want nil", got)
	}
	if sub_4A04C0(0) != entry || sub_4A04C0(1) != secondEntry {
		t.Fatal("reinserting two equal sort keys inverts their relative order")
	}
	if nox_wol_server_row_get(entry) != row || nox_wol_server_row_get(secondEntry) != secondRow {
		t.Fatal("resort replaced a row owner")
	}
}
