package legacy

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestServerOptionReadbackOriginal459AA0(t *testing.T) {
	// GAME.EXE ran the original wide-string parsing, control lookups and
	// settings record writes with observers replacing the selected map list.
	var fixture struct {
		GameExeSHA256, InitialRecord, Masks string
		Strings                             map[string][]string
		Cases                               []struct {
			Name, ServerName, Score, Time, Record string
			NextList                              *string
			Rows                                  map[string]string
			Events                                []string
			NewGame                               bool
			Selection, Result                     int32
		}
	}
	raw, err := os.ReadFile("testdata/server_option_readback_original_459aa0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Gameplay Controls readback cases")
	}
	initial, err := hex.DecodeString(fixture.InitialRecord)
	if err != nil || len(initial) != server.SettingsRecordSizePE32 {
		t.Fatalf("invalid initial settings record %q: %v", fixture.InitialRecord, err)
	}
	masks, err := hex.DecodeString(fixture.Masks)
	if err != nil || len(masks) != server.SettingsModeFlagsOffset-server.SettingsSpellMaskOffset {
		t.Fatalf("invalid filter mask data %q: %v", fixture.Masks, err)
	}
	useLocalizedVariantTestCatalog(t, serverOptionModeTestCatalog(t, fixture.Strings))
	loadServerOptionModeTitles_457410()

	savedRoot, savedName, savedChildren := serverWindows.options, serverOptionsNameEntry_6D3D84, serverOptionChildren
	spellMask, weaponMask, armorMask := serverSpellAllowanceMask_453F90(), serverWeaponAllowanceMask_453600(), serverArmorFilterMask_6D3964()
	savedSpell, savedWeapon, savedArmor := *spellMask, *weaponMask, *armorMask
	t.Cleanup(func() {
		serverWindows.options, serverOptionsNameEntry_6D3D84, serverOptionChildren = savedRoot, savedName, savedChildren
		*spellMask, *weaponMask, *armorMask = savedSpell, savedWeapon, savedArmor
	})
	weaponOffset := server.SettingsWeaponMaskOffset - server.SettingsSpellMaskOffset
	armorOffset := server.SettingsArmorMaskOffset - server.SettingsSpellMaskOffset
	for i := range spellMask.Words {
		spellMask.Words[i] = binary.LittleEndian.Uint32(masks[i*4:])
	}
	copy(weaponMask[:], masks[weaponOffset:armorOffset])
	*armorMask = binary.LittleEndian.Uint32(masks[armorOffset:])
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, nil)
			serverWindows.options = root
			mode := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 15, nil)
			mode.SetID(serverOptionModeButtonID)
			mode.DrawData().SetText("Arena")
			newGame := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 15, nil)
			newGame.SetID(10122)
			newGame.DrawData().StateFlags = 8
			if tc.NewGame {
				newGame.DrawData().StateFlags |= 4
			}
			var events []string
			entry := func(role, text string) *gui.Window {
				wide := alloc.InternCString16(text)
				return g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 15, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					if event.EventCode() == gui.EventEntryGetData {
						events = append(events, "a:"+role)
						return gui.RawEventResp(uintptr(unsafe.Pointer(wide)))
					}
					return nil
				})
			}
			serverOptionsNameEntry_6D3D84 = entry("name", tc.ServerName)
			serverOptionChildren.scoreLimitEntry_6D3D88 = entry("score", tc.Score)
			serverOptionChildren.timeLimitEntry_6D3D8C = entry("time", tc.Time)
			lists := make(map[string]*gui.Window)
			for _, role := range []string{"a", "b"} {
				row := alloc.InternCString16(tc.Rows[role])
				lists[role] = g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 15, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					switch event.EventCode() {
					case gui.EventListGetSelection:
						events = append(events, role+":select")
						if tc.NextList != nil {
							serverOptionChildren.mapList_6D3D74 = lists[*tc.NextList]
						}
						return gui.RawEventResp(uintptr(uint32(tc.Selection)))
					case gui.EventListGetItemText:
						index, _ := event.EventArgsC()
						events = append(events, fmt.Sprintf("%s:row:%d", role, uint32(index)))
						return gui.RawEventResp(uintptr(unsafe.Pointer(row)))
					}
					return nil
				})
			}
			serverOptionChildren.mapList_6D3D74 = lists["a"]

			var storage [server.SettingsRecordSizePE32 + 8]byte
			copy(storage[:4], "head")
			copy(storage[4:], initial)
			copy(storage[4+server.SettingsRecordSizePE32:], "tail")
			settings := (*server.GameSettingsRecord)(unsafe.Pointer(&storage[4]))
			if result := readServerGUISettings_459AA0(settings); result != tc.Result {
				t.Errorf("readback result = %d, want %d", result, tc.Result)
			}
			record := settings.PE32Bytes()
			if got := hex.EncodeToString(record[:]); got != tc.Record {
				t.Errorf("readback record = %s, want %s", got, tc.Record)
			}
			if !slices.Equal(events, tc.Events) {
				t.Errorf("widget messages = %q, want %q", events, tc.Events)
			}
			if string(storage[:4]) != "head" || string(storage[4+server.SettingsRecordSizePE32:]) != "tail" {
				t.Error("the readback wrote outside the PE32 record")
			}
		})
	}
}
