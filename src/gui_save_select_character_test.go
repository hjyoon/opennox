package opennox

import (
	"fmt"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func TestSaveCharacterSelectionRejectsUnavailableSlot(t *testing.T) {
	oldList, oldSlots, oldName := characterSelectionDetailColumn_713A14, characterSelectionSaves_713A18, saveNamePendingDeletion_7139FC
	deleteIndex := memmap.PtrInt32(0x5D4594, characterDeleteSlotOffset_713A10)
	oldDeleteIndex := *deleteIndex
	t.Cleanup(func() {
		characterSelectionDetailColumn_713A14, characterSelectionSaves_713A18, saveNamePendingDeletion_7139FC = oldList, oldSlots, oldName
		*deleteIndex = oldDeleteIndex
	})
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	list := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, nil)
	button := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 10, 10, nil)
	for _, id := range []uint{502, 503} {
		button.SetID(id)
		for _, tc := range []struct {
			name     string
			index    int
			missing  bool
			nilReply bool
			empty    bool
		}{
			{name: "missing list", missing: true},
			{name: "nil response", nilReply: true},
			{name: "unselected", index: -1},
			{name: "negative", index: -2},
			{name: "past slots", index: maxSaveSlots},
			{name: "large index", index: 1 << 30},
			{name: "empty slot array", empty: true},
			{name: "empty manual load slot", index: 1},
		} {
			if id == 503 && tc.index == 1 {
				continue // The original empty-delete path records the choice before rejecting it.
			}
			t.Run(fmt.Sprintf("%s button %d", tc.name, id), func(t *testing.T) {
				characterSelectionSaves_713A18 = make([]server.SaveGameInfo, maxSaveSlots)
				copy(characterSelectionSaves_713A18[0].PathBuf[:], "Save/AUTOSAVE/Player.plr")
				if tc.empty {
					characterSelectionSaves_713A18 = nil
				}
				before := slices.Clone(characterSelectionSaves_713A18)
				saveNamePendingDeletion_7139FC = "unchanged delete choice"
				*deleteIndex = 7
				calls := 0
				list.SetMessageProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
					calls++
					a, b := ev.EventArgsC()
					if ev.EventCode() != 0x4014 || a != 0 || b != 0 {
						t.Fatal("character menu wrote to the save list")
					}
					if tc.nilReply {
						return nil
					}
					return gui.RawEventResp(uintptr(uint32(int32(tc.index))))
				})
				t.Cleanup(func() { list.SetMessageProc(nil) })
				characterSelectionDetailColumn_713A14 = list
				if tc.missing {
					characterSelectionDetailColumn_713A14 = nil
				}
				resp := handleCharacterSelection_4A5710(nil, &WindowControlActivated{Control: button})
				wantCalls := 1
				if tc.missing || tc.empty {
					wantCalls = 0
				}
				if gui.EventRespInt(resp) != 1 || calls != wantCalls || !slices.Equal(characterSelectionSaves_713A18, before) ||
					saveNamePendingDeletion_7139FC != "unchanged delete choice" || *deleteIndex != 7 {
					t.Fatal("rejected selection loaded/deleted a save, changed delete choice, or used an invalid query")
				}
			})
		}
	}
}
