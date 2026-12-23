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
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestServerRosterRemovalOriginal456D60(t *testing.T) {
	// The capture runs the PE32 list traversal, unlinking, removal dispatch
	// and ID remapping with controlled window and allocation services.
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name, Op, Swap, Root             string
			Players, Teams                   []uint32
			Lookup                           uint32
			Active, ListA, ListB, Destroy    bool
			OldID, NewID                     int32
			Result                           int32
			Events                           []string
			RemainingPlayers, RemainingTeams []uint32
		}
	}
	raw, err := os.ReadFile("testdata/server_roster_removal_original_456d60.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing roster removal vectors for GAME.EXE")
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			oldRoster, oldWindows, oldClient := *serverRoster, *serverWindows, GetClient
			oldRelease := game2ServerReleaseService
			t.Cleanup(func() {
				*serverRoster, *serverWindows, GetClient = oldRoster, oldWindows, oldClient
				game2ServerReleaseService = oldRelease
			})
			accessListNativeClear416720(&serverRoster.players)
			accessListNativeClear416720(&serverRoster.teams)
			records := make(map[unsafe.Pointer]string)
			for i, code := range tc.Players {
				entry, free := alloc.NewHigh(serverRosterPlayerEntry{})
				t.Cleanup(free)
				entry.netCode = code
				accessListNativeInit416720(&entry.link)
				accessListNativeAppend416720(&serverRoster.players, &entry.link)
				records[unsafe.Pointer(entry)] = fmt.Sprintf("player%d", i)
			}
			for i, id := range tc.Teams {
				entry, free := alloc.NewHigh(serverRosterTeamEntry{})
				t.Cleanup(free)
				entry.teamID = id
				accessListNativeInit416720(&entry.link)
				accessListNativeAppend416720(&serverRoster.teams, &entry.link)
				records[unsafe.Pointer(entry)] = fmt.Sprintf("team%d", i)
			}
			ids := func(teams bool) []uint32 {
				head := &serverRoster.players
				if teams {
					head = &serverRoster.teams
				}
				var result []uint32
				for node := accessListNativeNext416720(head); node != nil; node = accessListNativeNext416720(node) {
					if teams {
						result = append(result, (*serverRosterTeamEntry)(unsafe.Pointer(node)).teamID)
					} else {
						result = append(result, (*serverRosterPlayerEntry)(unsafe.Pointer(node)).netCode)
					}
				}
				return result
			}

			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			GetClient = func() Client { return clientMeterWindowTestClient{front: &client.Client{GUI: g}} }
			var events []string
			a := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 0, 0, nil)
			b := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 0, 0, nil)
			setList := func(root *gui.Window, role string, result uint32) {
				list := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 0, 0, nil)
				list.SetID(serverRosterPlayerListID)
				list.SetMessageProc(func(_ *gui.Window, e gui.WindowEvent) gui.WindowEventResp {
					if e.EventCode() != gui.EventListDeleteItem {
						return nil
					}
					row, extra := e.EventArgsC()
					if extra != 0 {
						t.Errorf("delete event argument = %d, want 0", extra)
					}
					events = append(events, fmt.Sprintf("delete:%s:%d", role, row))
					return gui.RawEventResp(result)
				})
			}
			if tc.ListA {
				setList(a, "a", 0xc0123450)
			}
			if tc.ListB {
				setList(b, "b", 0xc0123451)
			}
			serverWindows.players = nil
			if tc.Active {
				serverWindows.players = a
			}
			serverWindows.joinTeam = g.NewWindowRaw(a, gui.StatusEnabled, 0, 0, 0, 0, nil)
			serverWindows.renameTeam = g.NewWindowRaw(a, gui.StatusEnabled, 0, 0, 0, 0, nil)
			game2ServerReleaseService = func(p unsafe.Pointer) {
				node := (*accessListNode416720)(p)
				if node.Next != node || node.Prev != node {
					t.Error("roster record must be unlinked before release")
				}
				events = append(events, fmt.Sprintf("release:%s:%d:%d", records[p], len(ids(false)), len(ids(true))))
				switch tc.Swap {
				case "b":
					serverWindows.players = b
				case "clear":
					serverWindows.players = nil
				}
			}
			if tc.Active && tc.Destroy {
				a.SetMessageProc(func(_ *gui.Window, e gui.WindowEvent) gui.WindowEventResp {
					switch e {
					case gui.WindowFocusGained:
						return gui.RawEventResp(1)
					case gui.WindowFocusLost:
						events = append(events, fmt.Sprintf("destroy:a:%d:%d", len(ids(false)), len(ids(true))))
					}
					return nil
				})
				g.Focus(a)
			}
			switch tc.Op {
			case "remove":
				if got := removeServerRosterPlayer_456DF0(tc.Lookup); got != tc.Result {
					t.Errorf("remove returned %d, original %d", got, tc.Result)
				}
			case "close":
				closeServerRoster_456D60(tc.Destroy)
				if a.Flags.Has(gui.StatusDestroyed) != (tc.Active && tc.Destroy) {
					t.Error("unexpected roster window destruction")
				}
				if serverWindows.joinTeam != nil || serverWindows.renameTeam != nil {
					t.Error("Go cleanup retained roster button references")
				}
			case "remap":
				remapServerRosterTeamID_457350(uint32(tc.OldID), uint32(tc.NewID))
			default:
				t.Fatalf("unknown fixture operation %q", tc.Op)
			}
			if !slices.Equal(events, tc.Events) {
				t.Errorf("roster removal events = %v, original %v", events, tc.Events)
			}
			if got := ids(false); !slices.Equal(got, tc.RemainingPlayers) {
				t.Errorf("player records = %x, original %x", got, tc.RemainingPlayers)
			}
			if got := ids(true); !slices.Equal(got, tc.RemainingTeams) {
				t.Errorf("team records = %x, original %x", got, tc.RemainingTeams)
			}
			if root := map[*gui.Window]string{nil: "", a: "a", b: "b"}[serverWindows.players]; root != tc.Root {
				t.Errorf("active roster = %q, original %q", root, tc.Root)
			}
		})
	}
}
