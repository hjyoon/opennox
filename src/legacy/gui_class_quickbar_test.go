package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/player"
	"github.com/opennox/libs/prand"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type classQuickbarTestServer struct {
	Server
	world server.Server
}

func (s *classQuickbarTestServer) S() *server.Server { return &s.world }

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
			oldProfile, oldServer, oldHooks := classSelectProfile, GetServer, game2QuickbarTestHooks
			oldData, oldPlayer := mainQuickbarData_5A7968(), LocalClientPlayer_853BB0()
			t.Cleanup(func() {
				*seedTable, *expandedWord, quickbarControlStorage.expanded = oldSeeds, oldExpandedWord, oldExpanded
				classSelectProfile, GetServer, game2QuickbarTestHooks = oldProfile, oldServer, oldHooks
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
			classSelectProfile = new(server.PlayerInfo)
			classSelectProfile.SetPlayerClass(player.Wizard)
			fixture := new(classQuickbarTestServer)
			fixture.world.Rand.Other = prand.New(0)
			GetServer = func() Server {
				if tc.changeClass {
					classSelectProfile = new(server.PlayerInfo)
					classSelectProfile.SetPlayerClass(player.Warrior)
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
