package legacy

import "github.com/opennox/opennox/v1/common/ntype"

const (
	PendingCharacterSaveTransfersOffset_6552F8 = 0x6552F8 - questStateBase_5D4594
	QuestDisconnectAfterSaveOffset_7504E0      = 0x7504E0 - questStateBase_5D4594
)

// The x86 DWORD shifts at 00419EB9 and 004D7969 use the low five slot bits.
func questSavePlayerBit(player ntype.PlayerInd) uint32 {
	return uint32(1) << (uint32(player) & 31)
}

func PendingCharacterSaveTransfers_419F00() bool {
	return *legacyQuestStateWord(PendingCharacterSaveTransfersOffset_6552F8) != 0
}

func SetCharacterSaveTransferPending_419EB0(player ntype.PlayerInd, pending int) {
	transfers := legacyQuestStateWord(PendingCharacterSaveTransfersOffset_6552F8)
	bit := questSavePlayerBit(player)
	if pending == 1 {
		*transfers |= bit
	} else {
		*transfers &^= bit
	}
}

func CharacterSaveTransferPending_419EE0(player ntype.PlayerInd) bool {
	return *legacyQuestStateWord(PendingCharacterSaveTransfersOffset_6552F8)&questSavePlayerBit(player) != 0
}

func MarkQuestDisconnectAfterSave_4D7960(player ntype.PlayerInd) {
	*legacyQuestStateWord(QuestDisconnectAfterSaveOffset_7504E0) |= questSavePlayerBit(player)
}

func QuestDisconnectAfterSave_4D7980(player ntype.PlayerInd) bool {
	return *legacyQuestStateWord(QuestDisconnectAfterSaveOffset_7504E0)&questSavePlayerBit(player) != 0
}

func clearQuestDisconnectAfterSave_4D79A0(player uint8) int32 {
	mask := ^questSavePlayerBit(ntype.PlayerInd(player))
	*legacyQuestStateWord(QuestDisconnectAfterSaveOffset_7504E0) &= mask
	return int32(mask)
}

func ClearQuestDisconnectAfterSave_4D79A0(player ntype.PlayerInd) {
	clearQuestDisconnectAfterSave_4D79A0(uint8(player))
}
