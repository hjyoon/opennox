package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/common/ntype"
)

func TestQuestSavePlayerFlagsUseNativeSlotWidth(t *testing.T) {
	transfers := legacyQuestStateWord(PendingCharacterSaveTransfersOffset_6552F8)
	disconnects := legacyQuestStateWord(QuestDisconnectAfterSaveOffset_7504E0)
	oldTransfers, oldDisconnects := *transfers, *disconnects
	t.Cleanup(func() { *transfers, *disconnects = oldTransfers, oldDisconnects })

	const other = 0x100
	for _, tc := range [...]struct {
		slot ntype.PlayerInd
		bit  uint32
	}{
		{0, 1}, {31, 0x80000000}, {32, 1}, {33, 2}, {255, 0x80000000}, {-1, 0x80000000},
	} {
		*transfers, *disconnects = other, other
		SetCharacterSaveTransferPending_419EB0(tc.slot, 1)
		MarkQuestDisconnectAfterSave_4D7960(tc.slot)
		if *transfers != other|tc.bit || *disconnects != other|tc.bit ||
			!CharacterSaveTransferPending_419EE0(tc.slot) || !QuestDisconnectAfterSave_4D7980(tc.slot) {
			t.Fatalf("slot %d: pending=%#x, disconnect=%#x, bit=%#x", tc.slot, *transfers, *disconnects, tc.bit)
		}
		SetCharacterSaveTransferPending_419EB0(tc.slot, 2)
		if mask := uint32(clearQuestDisconnectAfterSave_4D79A0(uint8(tc.slot))); mask != ^tc.bit {
			t.Fatalf("slot %d: clear return %#x, want %#x", tc.slot, mask, ^tc.bit)
		}
		if *transfers != other || *disconnects != other || CharacterSaveTransferPending_419EE0(tc.slot) ||
			QuestDisconnectAfterSave_4D7980(tc.slot) || !PendingCharacterSaveTransfers_419F00() {
			t.Fatalf("slot %d: clear changed another slot, pending=%#x, disconnect=%#x", tc.slot, *transfers, *disconnects)
		}
	}
}
