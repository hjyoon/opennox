package legacy

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestServerOptionMapListOriginal458230(t *testing.T) {
	// GAME.EXE executed the catalog, format, row-selection and default rule
	// routines with observed list messages and an empty rule-file directory.
	var fixture struct {
		GameExeSHA256 string
		Catalog       []struct {
			Name             string
			Available        int32
			Flags            uint32
			Minimum, Maximum uint8
		}
		Strings map[string][]string
		Cases   []struct {
			Name, Requested, SwitchOn, Settings0, Settings1 string
			Mode, Active                                    int32
			Apply, SwitchRecord, MissingFormat              bool
			Events                                          []string
		}
	}
	raw, err := os.ReadFile("testdata/server_option_map_list_original_458230.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Gameplay Controls map list fixtures")
	}
	t.Chdir(t.TempDir())
	oldHead, oldModeConversion := mapListHead_748308, Nox_mapToGameFlags
	head, releaseHead := alloc.NewHigh(intrusiveListNode425760{})
	t.Cleanup(func() {
		mapListHead_748308, Nox_mapToGameFlags = oldHead, oldModeConversion
		releaseHead()
	})
	mapListHead_748308 = head
	intrusiveListClear425760(head)
	for _, item := range fixture.Catalog {
		entry, release := alloc.NewHigh(Nox_map_list_item{})
		*entry = Nox_map_list_item{
			Available: item.Available, MapModeFlags: item.Flags,
			MinRecommendedPlayers: item.Minimum, MaxRecommendedPlayers: item.Maximum,
		}
		t.Cleanup(release)
		alloc.StrCopyZero(entry.Name[:], item.Name)
		InitMapListEntry_425770(entry)
		InsertMapListEntry_4D0760(entry)
	}
	gameModes := map[uint32]noxflags.GameFlag{
		0x04: noxflags.GameModeArena, 0x08: noxflags.GameModeCTF,
		0x0c: noxflags.GameModeArena | noxflags.GameModeCTF, 0x80000000: noxflags.GameModeChat,
	}
	Nox_mapToGameFlags = func(flags int) noxflags.GameFlag { return gameModes[uint32(flags)] }

	mapMode := memmap.PtrUint32(0x5D4594, serverOptionMapModeOffset_6D3DAC)
	spells, weapons, armor := serverSpellAllowanceMask_453F90(), serverWeaponAllowanceMask_453600(), serverArmorFilterMask_6D3964()
	oldMode, oldSpells, oldWeapons, oldArmor := *mapMode, *spells, *weapons, *armor
	oldInternet, oldFlags := InternetGameFlag_85B7B0(), noxflags.GetGame()
	oldRoot, oldChildren, oldName := serverWindows.options, serverOptionChildren, serverOptionsNameEntry_6D3D84
	t.Cleanup(func() {
		*mapMode, *spells, *weapons, *armor = oldMode, oldSpells, oldWeapons, oldArmor
		SetInternetGameFlag_85B7B0(oldInternet)
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		serverWindows.options, serverOptionChildren, serverOptionsNameEntry_6D3D84 = oldRoot, oldChildren, oldName
	})
	SetInternetGameFlag_85B7B0(0)
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeChat)
	serverOptionsNameEntry_6D3D84 = nil
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			catalog := maps.Clone(fixture.Strings)
			if tc.MissingFormat {
				delete(catalog, "guiserv.c:RecPlayers")
			}
			useLocalizedVariantTestCatalog(t, serverOptionModeTestCatalog(t, catalog))
			region, release := alloc.MakeHigh([]byte{}, 320)
			t.Cleanup(release)
			t.Cleanup(pushGameSettingsNativeObserver4161E0(&gameSettingsNativeObserver4161E0{Region: unsafe.Pointer(&region[0])}))
			first := (*server.GameSettingsRecord)(selectGameSettingsRecord_4165D0(0))
			second := (*server.GameSettingsRecord)(indexedGameSettingsRecord_416590(1))
			copy(first.MapAndServerName[:], "lastold\x00Z")
			copy(second.MapAndServerName[:], "backup\x00XY")
			const beforeMode = 0xa5a5a5a5
			*mapMode = beforeMode
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, nil)
			serverWindows.options = root
			var events []string
			mapCaption := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 10, 10, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
				if event.EventCode() == gui.EventStaticTextSetText {
					events = append(events, "labels")
				}
				return nil
			})
			mapCaption.SetID(serverOptionMapCaptionID)
			g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 10, 10, nil).SetID(10122)

			windows := make(map[string]*gui.Window)
			for _, role := range []string{"a", "b"} {
				selected := int32(-1)
				var rows []string
				if role == "b" {
					rows, selected = []string{"drift\tPlayers 2-6", "cove\tPlayers 2-4"}, 0
				}
				windows[role] = g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 40, 40, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					word, detail := event.EventArgsC()
					action, eventDetails := "", ""
					var reply uintptr
					switch event.EventCode() {
					case gui.EventListClear:
						if *mapMode != beforeMode {
							t.Error("map mode was published before the clear")
						}
						action, rows, selected = "clear", nil, -1
					case gui.EventListAddText:
						if *mapMode != uint32(tc.Mode) {
							t.Error("row was added before publishing the game mode")
						}
						label := alloc.GoString16((*uint16)(alloc.PointerFromNativeWord(word)))
						rows = append(rows, label)
						action, eventDetails = "add", fmt.Sprintf(":%x:%s", uint32(detail), label)
					case gui.EventListSetSelection:
						action = "select"
						selected = -1
						if word < uintptr(len(rows)) {
							selected = int32(word)
						}
					case gui.EventListScrollToRow:
						action = "scroll"
					case gui.EventListGetSelection:
						action, reply = "selection", uintptr(uint32(selected))
						if tc.SwitchRecord {
							selectGameSettingsRecord_4165D0(1)
						}
					case gui.EventListGetItemText:
						action = "row"
						if word >= uintptr(len(rows)) {
							t.Fatalf("row %d outside %s list of %d entries", word, role, len(rows))
						}
						reply = uintptr(unsafe.Pointer(alloc.InternCString16(rows[word])))
					default:
						return nil
					}
					if action == "row" || action == "select" || action == "scroll" {
						eventDetails = fmt.Sprintf(":%d", uint32(word))
					}
					phase := role + ":" + action
					events = append(events, phase+eventDetails)
					if phase == tc.SwitchOn {
						serverOptionChildren.mapList_6D3D74 = windows["b"]
					}
					return gui.RawEventResp(reply)
				})
			}
			serverOptionChildren = serverOptionWindowChildren{mapList_6D3D74: windows["a"]}
			rebuildServerOptionMapList_458230(tc.Mode, alloc.InternCString(tc.Requested), tc.Apply)
			if !slices.Equal(events, tc.Events) {
				t.Errorf("list events = %q, want %q", events, tc.Events)
			}
			firstBytes, secondBytes := first.PE32Bytes(), second.PE32Bytes()
			if got0, got1 := hex.EncodeToString(firstBytes[:]), hex.EncodeToString(secondBytes[:]); got0 != tc.Settings0 || got1 != tc.Settings1 {
				t.Errorf("settings records = %s and %s, want %s and %s", got0, got1, tc.Settings0, tc.Settings1)
			}
			if active := ActiveGameSettingsIndex_416580(); active != tc.Active || *mapMode != uint32(tc.Mode) {
				t.Errorf("active record and list mode = %d, %#x, want %d, %#x", active, *mapMode, tc.Active, tc.Mode)
			}
		})
	}
}
