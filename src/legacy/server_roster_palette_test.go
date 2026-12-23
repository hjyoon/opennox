package legacy

import (
	"testing"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestServerRoster4571A0AndListRowsShareTheLivePalette(t *testing.T) {
	var previousWords [17]uint32
	var previousRefs [17]unsafe.Pointer
	var colors [17]noxcolor.RGBA5551
	words := defaultRenderColorWords()
	for i, word := range words {
		previousWords[i] = *word
		previousRefs[i] = *memmap.PtrPtr(0x85B3FC, 0x85B480-0x85B3FC+4*uintptr(i))
		colors[i] = noxcolor.RGBA5551(i + 1)
	}
	t.Cleanup(func() {
		for i, word := range words {
			*word = previousWords[i]
			*memmap.PtrPtr(0x85B3FC, 0x85B480-0x85B3FC+4*uintptr(i)) = previousRefs[i]
		}
	})
	InitializeDefaultRenderColors_4A94A0(colors)
	for i, color := range colors {
		got, ok := DefaultListBoxColor_85B480(i)
		if !ok || got != color.Color32() {
			t.Errorf("palette index %d = %#x, want %#x", i, got, color.Color32())
		}
	}

	windows := gui.NewHigh(nil)
	t.Cleanup(windows.DestroyAll)
	windows.SetListBoxColorLookup(DefaultListBoxColor_85B480)
	oldClient, oldPlayerWindow, oldRoster := GetClient, serverWindows.players, *serverRoster
	t.Cleanup(func() {
		clearServerRosterList(&serverRoster.players)
		GetClient, serverWindows.players, *serverRoster = oldClient, oldPlayerWindow, oldRoster
	})
	GetClient = func() Client { return clientMeterWindowTestClient{front: &client.Client{GUI: windows}} }
	accessListNativeClear416720(&serverRoster.teams)
	accessListNativeClear416720(&serverRoster.players)
	root := windows.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 200, 200, nil)
	serverWindows.players = root
	list := gui.NewScrollListBoxRaw(windows, root, gui.StatusEnabled, 0, 0, 100, 100,
		&gui.WindowData{Style: gui.StyleScrollListBox, TextColorVal: 0xDEADBEEF},
		&gui.ScrollListBoxData{Capacity: 3, LineHeight: 10})
	if list == nil {
		t.Fatal("could not create roster list")
	}
	list.SetID(10501)
	data := (*gui.ScrollListBoxData)(list.WidgetData)
	addServerRosterPlayer_457140(77, alloc.InternCString16("Player"))
	if data.ItemCount != 1 || data.Items.TextColor != colors[3].Color32() {
		t.Fatalf("initial roster row color = %#x, row count = %d", data.Items.TextColor, data.ItemCount)
	}

	// A duplicated team ID still uses the last matching entry in 004571EF.
	teams, freeTeams := alloc.NewHigh([2]serverRosterTeamEntry{})
	t.Cleanup(freeTeams)
	*teams = [2]serverRosterTeamEntry{
		{teamID: 42, rowColorIndex: 5},
		{teamID: 42, rowColorIndex: 8},
	}
	for i := range teams {
		accessListNativeInit416720(&teams[i].link)
		accessListNativeAppend416720(&serverRoster.teams, &teams[i].link)
	}
	replacement, free := alloc.NewHigh(uint32(0))
	t.Cleanup(free)
	*replacement = 0xCAFEBABE
	*memmap.PtrPtr(0x85B3FC, 0x85B480-0x85B3FC+4*8) = unsafe.Pointer(replacement)
	if colorServerRosterPlayer_4571A0(77, 42) != 1 || data.Items.TextColor != *replacement {
		t.Fatalf("recolored roster row = %#x, want %#x", data.Items.TextColor, *replacement)
	}
	*replacement = 0x12345678
	ownedServerWindowText(list, 16397, nil, 8)
	ownedServerWindowText(list, 16397, nil, ^uintptr(0))
	items := data.AllocatedRows()
	if data.ItemCount != 3 || items[1].TextColor != *replacement || items[2].TextColor != 0xDEADBEEF {
		t.Fatalf("inserted colors = %#x and %#x, row count = %d", items[1].TextColor, items[2].TextColor, data.ItemCount)
	}
	if colorServerRosterPlayer_4571A0(77, 43) != 1 || items[0].TextColor != colors[3].Color32() {
		t.Errorf("missing team color = %#x, want %#x", items[0].TextColor, colors[3].Color32())
	}
}
