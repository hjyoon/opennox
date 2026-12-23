package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestServerRosterRefreshOriginal456500(t *testing.T) {
	// The capture runs the original refresh, rename and removal routines with
	// synthetic team records and list controls that record their row events.
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name, Query, Rename string
			GameFlags           noxflags.GameFlag
			NoRendering         bool
			WorldNames          [2]string
			Refreshes           int
			RemoveQuery         bool
			RemovedTeam         server.TeamID
			Events              []string
			CountsAfterRefresh  [][2]int
			Result              *int
			PlayerNames         []string
			TeamNames           []string
			CachedTeamNames     []string
			Enabled             [4]bool
		}
	}
	raw, err := os.ReadFile("testdata/server_roster_refresh_original_456500.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing roster refresh vectors for GAME.EXE")
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			world := teamPacketTestWorld(t)
			noxflags.SetGame(tc.GameFlags)
			oldClient, oldWindows, oldRoster := GetClient, *serverWindows, *serverRoster
			oldEngine := noxflags.GetEngine()
			settings := (*server.GameSettingsRecord)(activeGameSettingsRecord_4165B0())
			palette := memmap.PtrUint8(0x587000, serverRosterTeamColorTableOffset_5A67C8)
			oldSettingsFlags, oldColor := settings.GameFlags, *palette
			t.Cleanup(func() {
				clearServerRosterList(&serverRoster.players)
				clearServerRosterList(&serverRoster.teams)
				GetClient, *serverWindows, *serverRoster = oldClient, oldWindows, oldRoster
				settings.GameFlags, *palette = oldSettingsFlags, oldColor
				noxflags.ResetEngine()
				noxflags.SetEngine(oldEngine)
			})
			settings.GameFlags, *palette = 0, 7
			noxflags.UnsetEngine(noxflags.EngineNoRendering)
			if tc.NoRendering {
				noxflags.SetEngine(noxflags.EngineNoRendering)
			}
			accessListNativeClear416720(&serverRoster.players)
			accessListNativeClear416720(&serverRoster.teams)
			red, blue := world.Teams.Create(7), world.Teams.Create(11)
			red.ColorInd, blue.ColorInd = 0, 0
			red.SetNameUTF16(alloc.InternCString16(tc.WorldNames[0]), 0)
			blue.SetNameUTF16(alloc.InternCString16(tc.WorldNames[1]), 0)
			tanner, dedicated := world.Players.ResetInd(2), world.Players.ResetInd(server.HostPlayerIndex)
			tanner.SetName("Tanner")
			dedicated.SetName("Dedicated host")
			tanner.NetCodeVal, dedicated.NetCodeVal = 0x10001, 0x10002
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			GetClient = func() Client { return clientMeterWindowTestClient{front: &client.Client{GUI: g}} }
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 0, 0, nil)
			serverWindows.players = root
			makeControl := func(id uint) *gui.Window {
				win := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 0, 0, nil)
				win.SetID(id)
				return win
			}
			serverWindows.joinTeam = makeControl(serverRosterJoinTeamID)
			serverWindows.renameTeam = makeControl(serverRosterRenameTeamID)
			var playerNames, teamNames, events []string
			makeList := func(id uint, role string, rows *[]string) *gui.Window {
				win := makeControl(id)
				insertIndex := -1
				win.SetMessageProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					first, second := event.EventArgsC()
					row := int(int32(first))
					switch event.EventCode() {
					case gui.EventListClear:
						*rows = (*rows)[:0]
						events = append(events, role+":clear")
					case gui.EventListAddText:
						name := alloc.GoString16((*uint16)(alloc.PointerFromNativeWord(first)))
						if insertIndex >= 0 {
							*rows = slices.Insert(*rows, insertIndex, name)
							insertIndex = -1
						} else {
							*rows = append(*rows, name)
						}
						events = append(events, fmt.Sprintf("%s:add:%s:%d", role, name, second))
						return gui.RawEventResp(1)
					case gui.EventListGetSelection:
						events = append(events, role+":selection")
						return gui.RawEventResp(0)
					case gui.EventListDeleteItem:
						*rows = slices.Delete(*rows, row, row+1)
						events = append(events, fmt.Sprintf("%s:delete:%d", role, row))
					case gui.EventListSetInsertIndex:
						insertIndex = row
						events = append(events, fmt.Sprintf("%s:insert_at:%d", role, row))
					case gui.EventListSetSelection:
						events = append(events, fmt.Sprintf("%s:select:%d", role, row))
					}
					return nil
				})
				return win
			}
			players := makeList(serverRosterPlayerListID, "players", &playerNames)
			teams := makeList(serverRosterTeamListID, "teams", &teamNames)
			count := func(head *accessListNode416720) int {
				n := 0
				for node := accessListNativeNext416720(head); node != nil; node = accessListNativeNext416720(node) {
					n++
				}
				return n
			}
			for i, originalCount := range tc.CountsAfterRefresh {
				refreshServerRoster_456500()
				got := [2]int{count(&serverRoster.players), count(&serverRoster.teams)}
				// OpenNox discards the previous records before rebuilding.
				want := tc.CountsAfterRefresh[0]
				if got != want {
					t.Errorf("roster records after refresh %d = %v, want %v (original %v)", i+1, got, want, originalCount)
				}
			}
			if tc.Rename != "" {
				renameServerRosterTeam_418CD0(red, alloc.InternCString16(tc.Rename))
				if red.Name() != tc.Rename {
					t.Errorf("renamed team = %q, original %q", red.Name(), tc.Rename)
				}
			}
			if tc.RemovedTeam != 0 {
				world.Teams.RetireTeam_418FD4(world.Teams.ByID(tc.RemovedTeam))
				removeServerRosterTeam_456EA0(alloc.InternCString16(tc.Query))
			} else if tc.Result != nil {
				if got := findServerRosterTeam_456F10(alloc.InternCString16(tc.Query), tc.RemoveQuery); got != *tc.Result {
					t.Errorf("cached team lookup %q = %d, original %d", tc.Query, got, *tc.Result)
				}
			}
			if !slices.Equal(events, tc.Events) {
				t.Errorf("roster events = %v, original %v", events, tc.Events)
			}
			if !slices.Equal(playerNames, tc.PlayerNames) || !slices.Equal(teamNames, tc.TeamNames) {
				t.Errorf("visible players/teams = %q/%q, original %q/%q", playerNames, teamNames, tc.PlayerNames, tc.TeamNames)
			}
			var cached []string
			for node := accessListNativeNext416720(&serverRoster.teams); node != nil; node = accessListNativeNext416720(node) {
				entry := (*serverRosterTeamEntry)(unsafe.Pointer(node))
				cached = append(cached, alloc.GoString16S(entry.teamName[:]))
			}
			wantCached := tc.CachedTeamNames
			if tc.Refreshes > 1 || tc.RemovedTeam != 0 {
				wantCached = tc.TeamNames
			}
			if !slices.Equal(cached, wantCached) {
				t.Errorf("cached teams = %q, want %q (original %q)", cached, wantCached, tc.CachedTeamNames)
			}
			var enabled [4]bool
			for i, win := range []*gui.Window{players, teams, serverWindows.joinTeam, serverWindows.renameTeam} {
				enabled[i] = win.Flags.IsEnabled()
			}
			if enabled != tc.Enabled {
				t.Errorf("roster enabled = %v, original %v", enabled, tc.Enabled)
			}
		})
	}
}
