package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/player"
	"github.com/opennox/libs/prand"
	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type classSelectionTestServer struct {
	Server
	world *server.Server
}

func (s *classSelectionTestServer) S() *server.Server { return s.world }

func TestClassSelection4A4A20ReadsDescriptionKeyPointer(t *testing.T) {
	world := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(world.Close)
	windows := gui.New(nil)
	t.Cleanup(windows.DestroyAll)
	root := windows.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	next := windows.NewWindowRaw(root, 0, 0, 0, 1, 1, nil)
	description := windows.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 1, 1, nil)
	description.SetID(605)
	button := windows.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 1, 1, nil)
	button.SetID(602)
	selected := memmap.PtrUint32(0x5D4594, 0x7139F0-0x5D4594)
	key := memmap.PtrPtr(0x587000, 0x5B08E4-0x587000)
	inline := memmap.PtrT[[8]byte](0x587000, 0x5B08F4-0x587000)
	oldSelected, oldKey, oldInline := *selected, *key, *inline
	oldServer, oldAudio := GetServer, ClientPlaySoundSpecial
	oldRoot, oldNext, oldProfile := classSelectionWindow_7139EC, classSelectionContinueButton_7139E4, classSelectionProfile_7139E0
	t.Cleanup(func() {
		*selected, *key, *inline = oldSelected, oldKey, oldInline
		GetServer, ClientPlaySoundSpecial = oldServer, oldAudio
		classSelectionWindow_7139EC, classSelectionContinueButton_7139E4, classSelectionProfile_7139E0 = oldRoot, oldNext, oldProfile
	})
	*selected, *key = 601, unsafe.Pointer(alloc.InternCString("fixture:current"))
	*inline = [8]byte{'o', 'l', 'd', 'k', 'e', 'y'}
	GetServer = func() Server { return &classSelectionTestServer{world: world} }
	ClientPlaySoundSpecial = nil
	classSelectionWindow_7139EC, classSelectionContinueButton_7139E4, classSelectionProfile_7139E0 = root, next, new(server.PlayerInfo)
	var displayed string
	description.SetMessageProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
		if event.EventCode() != gui.EventStaticTextSetText {
			return nil
		}
		text, _ := event.EventArgsC()
		displayed = alloc.GoString16((*uint16)(alloc.PointerFromNativeWord(text)))
		if *selected != 601 || classSelectionProfile_7139E0.PlayerClass() != player.Wizard {
			t.Error("profile class changes before the description and selected window ID follows it")
		}
		return nil
	})
	if got := handleClassSelectionEvent_4A4A20(gui.EventControlMouseEnter, button); got != 1 || *selected != 602 {
		t.Fatalf("class selection returned %d and selected %d", got, *selected)
	}
	if want := "MISSING:'fixture:current'"; displayed != want {
		t.Fatalf("description = %q, want %q", displayed, want)
	}
}

func TestClassInitialQuickbar4A4B70(t *testing.T) {
	for _, tc := range []struct {
		name           string
		changeClass    bool
		changeNextSlot bool
		clearSlots     int32
		wantSlots      [5]uint32
		wantRows       int
	}{
		{"reload profile after random draw", true, false, 0, [5]uint32{11, 12, 13, 14, 15}, 1},
		{"read each slot before insertion", false, true, 0, [5]uint32{11, 99, 13, 14, 15}, 5},
		{"clear slots after random draw", false, false, 1, [5]uint32{}, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// GAME.EXE 004A4B84 selects the Wizard seed table before the RNG call.
			seedTable := memmap.PtrT[[20]byte](0x587000, 0x5B0884-0x587000)
			expandedWord := memmap.PtrUint32(0x5D4594, QuickbarExpandedOffset_6D4918)
			oldSeeds, oldExpandedWord, oldExpanded := *seedTable, *expandedWord, quickbarControlStorage.expanded
			oldProfile, oldServer, oldHooks := classSelectionProfile_7139E0, GetServer, game2QuickbarTestHooks
			oldData, oldPlayer := mainQuickbarData_5A7968(), LocalClientPlayer_853BB0()
			t.Cleanup(func() {
				*seedTable, *expandedWord, quickbarControlStorage.expanded = oldSeeds, oldExpandedWord, oldExpanded
				classSelectionProfile_7139E0, GetServer, game2QuickbarTestHooks = oldProfile, oldServer, oldHooks
				worldOwnerStorage.quickbarData_5A7968 = oldData
				SetLocalClientPlayer_853BB0(oldPlayer)
			})
			*seedTable = [20]byte{11, 12, 13, 14, 15}
			*expandedWord, quickbarControlStorage.expanded = 0, 0
			SetLocalClientPlayer_853BB0(nil)
			data := &struct {
				rows        [5][5]quickbarSpellSlot
				selectedRow byte
				_           [3]byte
				rowPointer  uint32
			}{selectedRow: 2}
			const untouched = 77
			for row := range data.rows {
				for slot := range data.rows[row] {
					data.rows[row][slot].actionID = untouched
				}
			}
			worldOwnerStorage.quickbarData_5A7968 = unsafe.Pointer(data)
			classSelectionProfile_7139E0 = new(server.PlayerInfo)
			classSelectionProfile_7139E0.SetPlayerClass(player.Wizard)
			fixture := &classSelectionTestServer{world: new(server.Server)}
			fixture.world.Rand.Other = prand.New(0)
			GetServer = func() Server {
				if tc.changeClass {
					classSelectionProfile_7139E0 = new(server.PlayerInfo)
					classSelectionProfile_7139E0.SetPlayerClass(player.Warrior)
				}
				return fixture
			}
			game2QuickbarTestHooks = &game2QuickbarHooks{
				SpellFlags: func(id, _ uint32) int32 {
					if tc.changeNextSlot && id == 11 {
						seedTable[1] = 99
					}
					return 0
				},
			}

			classSelectionInitialQuickbar_4A4B70(tc.clearSlots)

			if data.selectedRow != 0 || fixture.world.Rand.Other.Index() != 1 {
				t.Errorf("selected row = %d, RNG index = %d, want 0 and 1", data.selectedRow, fixture.world.Rand.Other.Index())
			}
			for row, slots := range data.rows {
				for slot, got := range slots {
					want := uint32(untouched)
					if row < tc.wantRows {
						want = tc.wantSlots[slot]
					}
					if got.actionID != want {
						t.Errorf("row %d slot %d = %d, want %d", row, slot, got.actionID, want)
					}
				}
			}
		})
	}
}
