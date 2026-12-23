package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestServerRosterActionsOriginal4567C0(t *testing.T) {
	// GAME.EXE dispatches the original window events and parses team rows and
	// dialog text. The capture supplies player records, team links, and strings.
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name, SwapOn, TeamARow, TeamBRow, Entry string
			Sender                                  uint
			Event                                   int
			TeamAIndex, TeamBIndex                  int32
			PlayersA, PlayersB                      []int32
			LocalTeam                               server.TeamID
			LocalBlocked                            bool
			Events                                  []string
			MemberIDs                               []server.TeamID
			TeamNames                               [2]string
			JoinCount                               uint32
		}
	}
	raw, err := os.ReadFile("testdata/server_roster_actions_original_4567c0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing roster action vectors for GAME.EXE")
	}
	labels := filepath.Join(t.TempDir(), "strings.json")
	const strings = `{"entries":[{"id":"playrlst.c:NewName","vals":[{"str":"NewName"}]},{"id":"playrlst.c:Rename","vals":[{"str":"Rename"}]}]}`
	if err := os.WriteFile(labels, []byte(strings), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			world := teamPacketTestWorld(t)
			if err := world.Strings().ReadJSON(labels); err != nil {
				t.Fatal(err)
			}
			settings := (*server.GameSettingsRecord)(activeGameSettingsRecord_4165B0())
			joinCount := memmap.PtrUint32(0x5D4594, rosterTeamJoinRequestsOffset_6D3A54)
			palette := memmap.PtrUint8(0x587000, serverRosterTeamColorTableOffset_5A67C8)
			oldFlags, oldCount, oldColor := settings.GameFlags, *joinCount, *palette
			oldClient, oldCode, oldLocal := GetClient, clientPlayerNetCode, LocalClientPlayer_853BB0()
			oldSound, oldEntry, oldDialog := ClientPlaySoundSpecial, ModalDialogEntryTextPointer_449E60, OpenModalDialog_449A10
			t.Cleanup(func() {
				settings.GameFlags, *joinCount, *palette = oldFlags, oldCount, oldColor
				GetClient, clientPlayerNetCode = oldClient, oldCode
				SetLocalClientPlayer_853BB0(oldLocal)
				ClientPlaySoundSpecial, ModalDialogEntryTextPointer_449E60, OpenModalDialog_449A10 = oldSound, oldEntry, oldDialog
				world.Objs.Pending = nil
			})
			settings.GameFlags, *joinCount, *palette = 0, 0, 7
			if tc.Sender == serverRosterAssignTeamID || tc.Sender == serverRosterJoinTeamID {
				noxflags.SetGame(noxflags.GameHost | noxflags.GameModeChat)
			}
			red, blue := world.Teams.Create(7), world.Teams.Create(11)
			red.ColorInd, blue.ColorInd = 0, 0
			red.SetNameUTF16(alloc.InternCString16("Red"), 0)
			blue.SetNameUTF16(alloc.InternCString16("Blue"), 0)
			const localCode = 0x20000
			clientPlayerNetCode = localCode
			SetLocalClientPlayer_853BB0(nil)
			playerNames := []string{"Alice", "Bob", "Away", "Blocked", "Missing", "Departed"}
			units := make([]*server.Object, 0, 5)
			for i, name := range playerNames[:5] {
				code := 0x10001 + uint32(i)
				player := world.Players.FindOrAllocateByNetCode_416F60(code)
				player.SetName(name)
				switch name {
				case "Away":
					player.StatusFlags |= 1
				case "Blocked":
					player.WeaponEquip |= 1
					if tc.LocalBlocked {
						SetLocalClientPlayer_853BB0(player)
					}
				case "Missing":
					continue
				}
				unit := &server.Object{NetCode: code, ObjNext: world.Objs.Pending}
				world.Objs.Pending = unit
				units = append(units, unit)
			}
			local := &server.Object{NetCode: localCode, ObjNext: world.Objs.Pending}
			world.Objs.Pending = local
			units = append(units, local)
			world.Teams.AttachObject(&units[0].TeamVal, blue.ID())
			if tc.LocalTeam != 0 {
				world.Teams.AttachObject(&local.TeamVal, tc.LocalTeam)
			}

			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			GetClient = func() Client { return clientMeterWindowTestClient{front: &client.Client{GUI: g}} }
			rosterA := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 0, 0, nil)
			rosterB := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 0, 0, nil)
			rosterA.SetMessageProc(serverRosterEvent)
			serverWindows.players = rosterA
			var events []string
			trace := func(event string) {
				events = append(events, event)
				if event == tc.SwapOn {
					serverWindows.players = rosterB
				}
			}
			makeList := func(root *gui.Window, id uint, role string, selected uintptr, text func(int) *uint16) {
				win := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 0, 0, nil)
				win.SetID(id)
				win.SetMessageProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					first, second := event.EventArgsC()
					row := int(int32(first))
					switch event.EventCode() {
					case gui.EventListGetSelection:
						trace(role + ":selection")
						return gui.RawEventResp(selected)
					case gui.EventListGetItemText:
						trace(fmt.Sprintf("%s:row:%d", role, row))
						return gui.RawEventResp(uintptr(unsafe.Pointer(text(row))))
					case gui.EventListSetSelection:
						if row == -1 {
							trace(role + ":clear")
						} else {
							trace(fmt.Sprintf("%s:select:%d", role, row))
						}
					case gui.EventListDeleteItem:
						trace(fmt.Sprintf("%s:delete:%d", role, row))
					case gui.EventListSetInsertIndex:
						trace(fmt.Sprintf("%s:insert_at:%d", role, row))
					case gui.EventListAddText:
						text := alloc.GoString16((*uint16)(alloc.PointerFromNativeWord(first)))
						trace(fmt.Sprintf("%s:insert:%s:%d", role, text, second))
					}
					return nil
				})
			}
			makePlayers := func(root *gui.Window, role string, selected []int32) {
				indices, free := alloc.MakeHigh(selected, len(selected))
				t.Cleanup(free)
				makeList(root, serverRosterPlayerListID, role, uintptr(unsafe.Pointer(&indices[0])), func(row int) *uint16 {
					return alloc.InternCString16(playerNames[row])
				})
			}
			makePlayers(rosterA, "player_a", tc.PlayersA)
			makePlayers(rosterB, "player_b", tc.PlayersB)
			makeList(rosterA, serverRosterTeamListID, "team_a", uintptr(uint32(tc.TeamAIndex)), func(int) *uint16 {
				return alloc.InternCString16(tc.TeamARow)
			})
			makeList(rosterB, serverRosterTeamListID, "team_b", uintptr(uint32(tc.TeamBIndex)), func(int) *uint16 {
				return alloc.InternCString16(tc.TeamBRow)
			})
			ClientPlaySoundSpecial = func(id sound.ID, volume int) {
				trace(fmt.Sprintf("sound:%d:%d", id, volume))
			}
			ModalDialogEntryTextPointer_449E60 = func(selector int8) uintptr {
				if selector < 0 {
					trace("entry_2")
					return uintptr(unsafe.Pointer(alloc.InternCString16(tc.Entry)))
				}
				trace("entry_1")
				return uintptr(unsafe.Pointer(alloc.InternCString16("Wrong entry")))
			}
			OpenModalDialog_449A10 = func(owner *gui.Window, title, message string, flags gui.DialogFlags, confirm, cancel func()) {
				if title != "Rename" || message != "NewName" || confirm != nil || cancel != nil {
					t.Errorf("unexpected roster rename dialog %q, %q", title, message)
				}
				role := "a"
				if owner == rosterB {
					role = "b"
				} else if owner != rosterA {
					t.Errorf("unexpected roster dialog parent %p", owner)
				}
				trace(fmt.Sprintf("dialog:%s:%d", role, flags))
			}
			sender := g.NewWindowRaw(rosterA, gui.StatusEnabled, 0, 0, 0, 0, nil)
			sender.SetID(tc.Sender)
			response := rosterA.DispatchWindowMessage(gui.AsWindowEvent(tc.Event, uintptr(sender.C()), 0))
			if gui.EventRespInt(response) != 0 {
				t.Errorf("roster response = %v, original 0", response)
			}
			if !slices.Equal(events, tc.Events) {
				t.Errorf("roster events = %v, original %v", events, tc.Events)
			}
			var memberIDs []server.TeamID
			for _, unit := range units {
				memberIDs = append(memberIDs, unit.TeamVal.ID)
			}
			if !slices.Equal(memberIDs, tc.MemberIDs) {
				t.Errorf("memberships = %v, original %v", memberIDs, tc.MemberIDs)
			}
			if names := [2]string{red.Name(), blue.Name()}; names != tc.TeamNames {
				t.Errorf("team names = %v, original %v", names, tc.TeamNames)
			}
			if *joinCount != tc.JoinCount {
				t.Errorf("join count = %d, original %d", *joinCount, tc.JoinCount)
			}
		})
	}
}
