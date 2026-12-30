package legacy

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestServerEquipmentToggleOriginal453476(t *testing.T) {
	// The original event callback ran the list offset calculation, title table
	// search and mask update. The fixture observed the row message and supplied
	// synthetic, localized equipment rows.
	var fixture struct {
		GameExeSHA256 string
		Weapons       map[uint32]string
		Armor         map[uint32]string
		Cases         []struct {
			Name, ListTitle               string
			Rows, Events                  []string
			Kind, KindAfter               uint32
			KindAfterRow, KindAfterLookup *uint32
			Checked, CheckedAfter         bool
			CheckedAfterRow               *bool
			InitialWeapons, InitialArmor  uint32
			WeaponsAfter, ArmorAfter      uint32
			ControlRow                    uint
			Scroll                        uint16
			DirtyAfter, Result            int
		}
	}
	raw, err := os.ReadFile("testdata/server_equipment_toggle_original_453476.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original equipment checkbox cases")
	}

	installEquipmentFilterTestTitles(t, titleWeapon415960, fixture.Weapons)
	installEquipmentFilterTestTitles(t, titleArmor415960, fixture.Armor)
	weapons, armor := serverWeaponAllowanceMask_453600(), serverArmorFilterMask_6D3964()
	savedWeapons, savedArmor := *weapons, *armor
	savedKind, savedDirty := legacyWords.serverEquipmentFilterArmorSelected_6D3968, ServerOptionsDirty_459D60()
	savedWindows, savedSound := *serverWindows, ClientPlaySoundSpecial
	t.Cleanup(func() {
		*weapons, *armor = savedWeapons, savedArmor
		legacyWords.serverEquipmentFilterArmorSelected_6D3968 = savedKind
		SetServerOptionsDirty_459D50(savedDirty)
		*serverWindows, ClientPlaySoundSpecial = savedWindows, savedSound
	})
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			if len(tc.Rows) == 0 {
				t.Fatal("missing equipment list rows")
			}
			*weapons, *armor = server.WeaponAllowanceMaskFromWord(tc.InitialWeapons), tc.InitialArmor
			legacyWords.serverEquipmentFilterArmorSelected_6D3968 = legacyUint32(tc.Kind)
			SetServerOptionsDirty_459D50(0)

			rows, freeRows := alloc.Make([]gui.ScrollListBoxItem{}, len(tc.Rows))
			t.Cleanup(freeRows)
			for i, row := range tc.Rows {
				rows[i].ContentBottom = uint32(12 * (i + 1))
				alloc.StrCopyZero16(rows[i].Text[:], row)
			}
			data, freeData := alloc.New(gui.ScrollListBoxData{})
			t.Cleanup(freeData)
			*data = gui.ScrollListBoxData{Items: &rows[0], Capacity: uint16(len(rows)), ItemCount: uint16(len(rows)), ScrollOffset: tc.Scroll}
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			panel := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, serverObjectFilterEvent)
			control := g.NewWindowRaw(panel, gui.StatusEnabled, 0, 0, 20, 15, nil)
			control.SetID(1520 + tc.ControlRow)
			// Include a second bit so a checkbox update must preserve it.
			control.DrawData().StateFlags = 0x40
			setOptionRadio(control, tc.Checked)

			var events []string
			list := g.NewWindowRaw(panel, gui.StatusEnabled, 0, 0, 40, 30, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
				if event.EventCode() != gui.EventListGetItemText {
					return nil
				}
				row, reserved := event.EventArgsC()
				if row >= uintptr(len(rows)) || reserved != 0 {
					t.Errorf("unexpected row message (%d, %#x)", row, reserved)
					return nil
				}
				events = append(events, fmt.Sprintf("row:%d", row))
				if tc.KindAfterRow != nil {
					legacyWords.serverEquipmentFilterArmorSelected_6D3968 = legacyUint32(*tc.KindAfterRow)
				}
				if tc.CheckedAfterRow != nil {
					setOptionRadio(control, *tc.CheckedAfterRow)
				}
				if tc.ListTitle != "" {
					return gui.RawEventResp(uintptr(unsafe.Pointer(alloc.InternCString16(tc.ListTitle))))
				}
				return gui.RawEventResp(uintptr(unsafe.Pointer(&rows[row].Text[0])))
			})
			list.WidgetData = data.CWidgetData()
			serverWindows.objectFilter, serverWindows.objectList = panel, list
			var table uintptr
			var lookupSeen bool
			t.Cleanup(titlePushObserver415960(&titleObserver415960{
				Access: func(event titleAccess415960) { table = event.Table },
				Compare: func(query, _ unsafe.Pointer) (int32, bool) {
					if !lookupSeen {
						lookupSeen = true
						kind := "weapons"
						if table == titleArmor415960.Base {
							kind = "armor"
						}
						events = append(events, "lookup:"+kind+":"+alloc.GoString16((*uint16)(query)))
						if tc.KindAfterLookup != nil {
							legacyWords.serverEquipmentFilterArmorSelected_6D3968 = legacyUint32(*tc.KindAfterLookup)
						}
					}
					return 0, false
				},
			}))
			ClientPlaySoundSpecial = func(id sound.ID, gain int) {
				events = append(events, fmt.Sprintf("sound:%d:%d", id, gain))
			}

			event := gui.AsWindowPointerEvent(gui.EventControlActivated, control.C(), 0)
			if result := int(panel.DispatchWindowMessage(event).EventRespC()); result != tc.Result || !slices.Equal(events, tc.Events) {
				t.Errorf("checkbox result and events = %d, %q, want %d, %q", result, events, tc.Result, tc.Events)
			}
			if weaponBits := binary.LittleEndian.Uint32(weapons[:]); weaponBits != tc.WeaponsAfter || *armor != tc.ArmorAfter {
				t.Errorf("weapon and armor allowances = %#x, %#x, want %#x, %#x", weaponBits, *armor, tc.WeaponsAfter, tc.ArmorAfter)
			}
			wantCheck := uint32(0x40)
			if tc.CheckedAfter {
				wantCheck |= 4
			}
			kind, dirty, check := uint32(legacyWords.serverEquipmentFilterArmorSelected_6D3968), ServerOptionsDirty_459D60(), control.DrawData().StateFlags
			if kind != tc.KindAfter || dirty != tc.DirtyAfter || check != wantCheck || control.Flags.IsHidden() {
				t.Errorf("kind, dirty flag and checkbox = %d, %d, %#x (hidden %t), want %d, %d, %#x (visible)",
					kind, dirty, check, control.Flags.IsHidden(), tc.KindAfter, tc.DirtyAfter, wantCheck)
			}
		})
	}
}
