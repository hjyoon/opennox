package legacy

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func TestWOLServerFilterRecordRoundTrip48A020(t *testing.T) {
	// GAME.EXE 00489FF0 returns 11*index. 0048A020 returns the mode and
	// the address of the saved record, including all four reserved words.
	lan := WOLServerFilter{1, 2, 3, 4, 5, 6, [4]uint32{7, 8, 9, 10}, 11}
	online := WOLServerFilter{12, 13, 14, 15, 16, 17, [4]uint32{18, 19, 20, 21}, 22}
	modes := [2]int32{-1, -2147483648}
	for i, filter := range []WOLServerFilter{lan, online} {
		index := int32(i)
		prevMode, prev := ServerBrowserFilter_48A020(index)
		t.Cleanup(func() { StoreServerBrowserFilter_489FF0(index, prevMode, prev) })
		if got := StoreServerBrowserFilter_489FF0(index, modes[i], filter); got != 11*index {
			t.Fatalf("profile %d saved offset %d", i, got)
		}
	}
	for i, want := range []WOLServerFilter{lan, online} {
		mode, got := ServerBrowserFilter_48A020(int32(i))
		if mode != modes[i] || got != want {
			t.Fatalf("profile %d returned mode %d and %+v", i, mode, got)
		}
		got.Reserved[0] = 0
		if *wolServerFilterRecord(int32(i)) != want {
			t.Fatal("editing a Go snapshot changed the saved filter before applying it")
		}
	}
	for i := range 22 {
		if got := memmap.Uint32(0x5D4594, 0x6F7B40-0x5D4594+uintptr(4*i)); got != uint32(i+1) {
			t.Fatalf("PE32 filter word %d = %x, want %x", i, got, i+1)
		}
	}
}

func TestWOLServerFilterUnsignedPingAndSignedResolution(t *testing.T) {
	oldConnection, oldInternet := ConnectionMode_43AF70(), InternetGameFlag_85B7B0()
	oldLANMode, oldLAN := ServerBrowserFilter_48A020(0)
	oldOnlineMode, oldOnline := ServerBrowserFilter_48A020(1)
	t.Cleanup(func() {
		StoreServerBrowserFilter_489FF0(0, oldLANMode, oldLAN)
		StoreServerBrowserFilter_489FF0(1, oldOnlineMode, oldOnline)
		SetConnectionMode_43AF50(int(oldConnection))
		SetInternetGameFlag_85B7B0(oldInternet)
	})
	StoreServerBrowserFilter_489FF0(0, 0, WOLServerFilter{})
	SetConnectionMode_43AF50(1)
	filter := WOLServerFilter{CheckLatency: 1, MaxLatency: 100, ExcludePrivate: 1, ResolutionFilterSelection: 20}
	StoreServerBrowserFilter_489FF0(1, 2, filter)
	for _, tc := range []struct {
		name       string
		ping       int32
		status     server.ServerFlags
		resolution byte
		want       int
	}{
		{"maximum ping", 100, 0, 0, 1},
		{"above maximum", 101, 0, 0, 0},
		{"unknown ping", 9999, 0, 0, 1},
		{"unsigned ping", -1, 0, 0, 0},
		{"private server", 100, server.ServerPrivate, 0, 0},
		{"closed remains eligible", 100, server.ServerClosed, 0, 1},
		{"limited display mode below minimum", 100, 0, 0x80 | 19, 0},
		{"limited display mode at minimum", 100, 0, 0x80 | 20, 1},
		{"unlimited display mode", 100, 0, 19, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry := Nox_gui_server_ent_t{PingMilliseconds: tc.ping, AccessFlags: byte(tc.status), ResolutionAndFlags: tc.resolution}
			if got := EvaluateLobbyFilter_4899C0(&entry); got != tc.want {
				t.Fatalf("filter returned %d, want %d", got, tc.want)
			}
		})
	}
	limited := Nox_gui_server_ent_t{PingMilliseconds: 100, ResolutionAndFlags: byte(server.ServerLimitMaxRes)}
	filter.ResolutionFilterSelection = ^uint32(0)
	StoreServerBrowserFilter_489FF0(1, 2, filter)
	if EvaluateLobbyFilter_4899C0(&limited) != 1 {
		t.Fatal("a negative saved resolution filter should allow the limited room")
	}
	SetConnectionMode_43AF50(0)
	private := Nox_gui_server_ent_t{PingMilliseconds: 101, AccessFlags: byte(server.ServerPrivate)}
	if EvaluateLobbyFilter_4899C0(&private) != 1 {
		t.Fatal("LAN should use its own unfiltered profile")
	}
}

func TestWOLServerFilterDefaultAndUnknownRules(t *testing.T) {
	mode, filter := wolServerFilterMode(0), wolServerFilterRecord(0)
	savedMode, saved := *mode, *filter
	t.Cleanup(func() { *mode, *filter = savedMode, saved })
	*mode = 1
	entry := Nox_gui_server_ent_t{ProtocolVersion: legacyProtocolVersion}
	if !WOLServerPassesFilter(false, &entry, false) {
		t.Fatal("default filter rejected an open server on this protocol")
	}
	entry.AccessFlags = byte(server.ServerPrivate)
	if WOLServerPassesFilter(false, &entry, true) {
		t.Fatal("default filter accepted a password-protected server")
	}
	entry.AccessFlags = 0
	entry.ProtocolVersion ^= 1
	if WOLServerPassesFilter(false, &entry, true) {
		t.Fatal("default filter accepted a different protocol")
	}
	*mode = 2
	*filter = WOLServerFilter{MatchRules: 1}
	if WOLServerPassesFilter(false, &entry, false) {
		t.Fatal("a server with unavailable UDP rules cannot qualify as unmodified")
	}
	entry.SetMapName("map/sub")
	for _, mask := range [][]byte{entry.AllowedSpellMask[:], entry.AllowedWeaponMask[:], entry.AllowedArmorMask[:]} {
		for i := range mask {
			mask[i] = 0xff
		}
	}
	if WOLServerPassesFilter(false, &entry, true) {
		t.Fatal("a map name containing a path separator cannot qualify as unmodified")
	}
}

func TestWOLFilterWindowEditsOnlyItsBrowserProfile(t *testing.T) {
	g := gui.New(nil)
	oldLoader := Nox_new_window_from_file
	oldRoot, oldOptions, oldIndex := wolFilterWindow, wolFilterOptions, wolFilterSetIndex
	oldLANMode, oldLAN := ServerBrowserFilter_48A020(0)
	oldOnlineMode, oldOnline := ServerBrowserFilter_48A020(1)
	t.Cleanup(func() {
		g.DestroyAll()
		Nox_new_window_from_file = oldLoader
		wolFilterWindow, wolFilterOptions, wolFilterSetIndex = oldRoot, oldOptions, oldIndex
		StoreServerBrowserFilter_489FF0(0, oldLANMode, oldLAN)
		StoreServerBrowserFilter_489FF0(1, oldOnlineMode, oldOnline)
	})
	lan := WOLServerFilter{MaxLatency: 250, Reserved: [4]uint32{1, 0, 1, 1}}
	internet := WOLServerFilter{CheckLatency: 1, MaxLatency: 100, ExcludeClosed: 1}
	StoreServerBrowserFilter_489FF0(0, 0, lan)
	StoreServerBrowserFilter_489FF0(1, 2, internet)
	Nox_new_window_from_file = func(name string, proc gui.WindowFunc) *gui.Window {
		if name != "filter.wnd" {
			t.Fatalf("unexpected window %q", name)
		}
		root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 320, 240, proc)
		options := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 160, 120, nil)
		options.SetID(10012)
		for _, id := range []uint{10024, 10025, 10026} {
			g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 20, nil).SetID(id)
		}
		for _, id := range []uint{10014, 10015, 10016, 10017, 10018, 10028, 10029, 10030} {
			g.NewWindowRaw(options, gui.StatusEnabled, 0, 0, 20, 20, nil).SetID(id)
		}
		ping := gui.NewEntryFieldRaw(g, options, gui.StatusEnabled|gui.StatusOneLine,
			0, 0, 20, 20, &gui.WindowData{Style: gui.StyleEntryField}, &gui.EntryFieldData{TextCapacity: 24})
		ping.SetID(10031)
		return root
	}
	parent := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	win := NewWOLFilter_489B80(parent, true)
	ping := win.ChildByID(10031)
	if got := gui.EntryFieldValue(ping); got != "100" || wolFilterSelected(win.ChildByID(10026)) != 1 {
		t.Fatalf("Internet filter dialog opened with ping %q and wrong selection or profile", got)
	}
	handleWOLFilterEvent(16391, win.ChildByID(10024))
	if mode, _ := ServerBrowserFilter_48A020(1); mode != 0 {
		t.Fatalf("Internet mode after selecting show all = %d", mode)
	}
	handleWOLFilterEvent(16391, win.ChildByID(10026))
	gui.SetEntryFieldValue(ping, "180")
	HideWOLFilter_489870()
	internet.MaxLatency = 180
	if mode, got := ServerBrowserFilter_48A020(1); mode != 2 || got != internet {
		t.Fatalf("Internet profile = (%d, %+v), want (2, %+v)", mode, got, internet)
	}
	if mode, got := ServerBrowserFilter_48A020(0); mode != 0 || got != lan {
		t.Fatalf("LAN profile changed = (%d, %+v), want (0, %+v)", mode, got, lan)
	}
	t.Run("original latency readback", func(t *testing.T) {
		testWOLFilterLatencyReadback(t, parent)
	})
}

func testWOLFilterLatencyReadback(t *testing.T, parent *gui.Window) {
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name, Text      string
			SetIndex, Mode  int32
			Initial, Stored uint32
		}
	}
	data, err := os.ReadFile("../testdata/nox_world_filter_latency_original_489870.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) != 12 {
		t.Fatal("missing original Nox World latency cases")
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			const otherLatency = 5678
			StoreServerBrowserFilter_489FF0(tc.SetIndex, tc.Mode, WOLServerFilter{MaxLatency: tc.Initial})
			StoreServerBrowserFilter_489FF0(1-tc.SetIndex, 2, WOLServerFilter{MaxLatency: otherLatency})
			win := NewWOLFilter_489B80(parent, tc.SetIndex == 1)
			t.Cleanup(win.Destroy)
			gui.SetEntryFieldValue(win.ChildByID(10031), tc.Text)
			if status := HideWOLFilter_489870(); status != 0 || !win.GetFlags().IsHidden() {
				t.Errorf("filter hide returned %d with hidden flag %t", status, win.GetFlags().IsHidden())
			}
			if mode, filter := ServerBrowserFilter_48A020(tc.SetIndex); mode != tc.Mode || filter.MaxLatency != tc.Stored {
				t.Errorf("saved %q as %d in mode %d, want %d in mode %d", tc.Text, filter.MaxLatency, mode, tc.Stored, tc.Mode)
			}
			if _, other := ServerBrowserFilter_48A020(1 - tc.SetIndex); other.MaxLatency != otherLatency {
				t.Errorf("saved the active profile into the other profile: %+v", other)
			}
		})
	}
}
