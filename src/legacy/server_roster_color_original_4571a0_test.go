package legacy

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestServerRosterColorOriginal4571A0(t *testing.T) {
	// GAME.EXE ran the roster lookup, team selection and palette load before
	// storing the row color. Initial colors mark the other allocated rows.
	var fixture struct {
		GameExeSHA256 string
		Players       []uint32
		Teams         [][2]uint32
		Colors        [defaultRenderColorCount]uint32
		Initial       []uint32
		Cases         []struct {
			Name, ReturnValue string
			Count             uint16
			Player, Team      uint32
			Closed            bool
			Rows              []uint32
		}
	}
	raw, err := os.ReadFile("testdata/server_roster_color_original_4571a0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 || len(fixture.Initial) == 0 {
		t.Fatal("missing original roster color fixtures")
	}

	palette, freePalette := alloc.NewHigh([defaultRenderColorCount]uint32{})
	t.Cleanup(freePalette)
	*palette = fixture.Colors
	var oldRefs [defaultRenderColorCount]unsafe.Pointer
	for i := range palette {
		slot := memmap.PtrPtr(0x85B3FC, defaultRenderColorRefsOffset_85B480+4*uintptr(i))
		oldRefs[i], *slot = *slot, unsafe.Pointer(&palette[i])
	}
	t.Cleanup(func() {
		for i, ref := range oldRefs {
			*memmap.PtrPtr(0x85B3FC, defaultRenderColorRefsOffset_85B480+4*uintptr(i)) = ref
		}
	})

	players, freePlayers := alloc.MakeHigh([]serverRosterPlayerEntry{}, len(fixture.Players))
	teams, freeTeams := alloc.MakeHigh([]serverRosterTeamEntry{}, len(fixture.Teams))
	t.Cleanup(freePlayers)
	t.Cleanup(freeTeams)
	savedRoster, savedWindow := *serverRoster, serverWindows.players
	t.Cleanup(func() {
		*serverRoster, serverWindows.players = savedRoster, savedWindow
	})
	accessListNativeClear416720(&serverRoster.players)
	accessListNativeClear416720(&serverRoster.teams)
	for i, netCode := range fixture.Players {
		entry := &players[i]
		entry.netCode = netCode
		accessListNativeInit416720(&entry.link)
		accessListNativeAppend416720(&serverRoster.players, &entry.link)
	}
	for i, team := range fixture.Teams {
		entry := &teams[i]
		entry.teamID, entry.rowColorIndex = team[0], uint8(team[1])
		accessListNativeInit416720(&entry.link)
		accessListNativeAppend416720(&serverRoster.teams, &entry.link)
	}

	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			items, freeItems := alloc.MakeHigh([]gui.ScrollListBoxItem{}, len(fixture.Initial))
			data, freeData := alloc.New(gui.ScrollListBoxData{})
			t.Cleanup(freeItems)
			t.Cleanup(freeData)
			*data = gui.ScrollListBoxData{Items: &items[0], ItemCount: tc.Count, Capacity: uint16(len(items))}
			for i, color := range fixture.Initial {
				items[i].TextColor = color
			}

			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, nil)
			list := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 50, 50, nil)
			list.SetID(serverRosterPlayerListID)
			list.WidgetData = data.CWidgetData()
			serverWindows.players = root
			if tc.Closed {
				serverWindows.players = nil
			}

			// The Go adapter reports a successful write as 1. The original
			// leaves the list's item pointer in EAX on that path.
			wantResult := 0
			if tc.ReturnValue == "items" {
				wantResult = 1
			}
			if got := colorServerRosterPlayer_4571A0(tc.Player, tc.Team); got != wantResult {
				t.Errorf("recolor result = %d, want %d", got, wantResult)
			}
			got := make([]uint32, len(items))
			for i, item := range items {
				got[i] = item.TextColor
			}
			if !slices.Equal(got, tc.Rows) || data.ItemCount != tc.Count {
				t.Errorf("row colors = %#x and count = %d, want %#x and %d", got, data.ItemCount, tc.Rows, tc.Count)
			}
		})
	}
}
