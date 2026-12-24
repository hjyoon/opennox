package legacy

/*
#include "GAME3_2.h"

*/
import "C"

import "github.com/opennox/opennox/v1/server"

func setLegacyQuestStateWord(offset uintptr, value C.int) C.int {
	*legacyQuestStateWord(offset) = uint32(value)
	return value
}

//export nox_xxx_isQuest_4D6F50
func nox_xxx_isQuest_4D6F50() C.int {
	return C.int(int32(*legacyQuestStateWord(QuestModeSelectionOffset_750454)))
}

//export nox_xxx_setQuest_4D6F60
func nox_xxx_setQuest_4D6F60(value C.int) C.int {
	return setLegacyQuestStateWord(QuestModeSelectionOffset_750454, value)
}

//export sub_4D6F70
func sub_4D6F70() C.int {
	return C.int(int32(*legacyQuestStateWord(QuestJoinSelectionOffset_750458)))
}

//export sub_4D6F80
func sub_4D6F80(value C.int) C.int {
	SetQuestJoinSelection_4D6F80(int(value))
	return value
}

//export sub_4D6FA0
func sub_4D6FA0() C.int {
	return C.int(int32(*legacyQuestStateWord(SoloQuestMenuRequestOffset_75041C)))
}

//export sub_4D71E0
func sub_4D71E0(startFrame C.int) C.int {
	SetQuestExitCountdownStart_4D71E0(int(startFrame))
	return startFrame
}

//export sub_4D7280
func sub_4D7280(recipient C.int, status C.char) C.int {
	packet := server.EncodeQuestSilverKeySharingPacket_4D7280(byte(status))
	return sendImportantPacketBytes(recipient, packet[:], true, true)
}

//export sub_4D72D0
func sub_4D72D0(regionCount C.int) C.int {
	return C.int(setQuestPolygonCount4D72D0(int32(regionCount)))
}

//export sub_4D7300
func sub_4D7300() C.int {
	return C.int(int32(*legacyQuestStateWord(questPreviousRegionCountOffset_750438)))
}

//export sub_4D7430
func sub_4D7430() C.int {
	return C.int(QuestMapTransitionReady_4D7430())
}

//export sub_4D7440
func sub_4D7440(value C.int) C.int {
	SetQuestMapTransitionReady_4D7440(int(value))
	return value
}

//export sub_4D7450
func sub_4D7450(recipient C.int, stage C.short) C.int {
	return C.int(sendQuestStage4D7450(int32(recipient), uint16(stage)))
}

//export sub_4D75F0
func sub_4D75F0(frame C.int) C.int {
	storeQuestWarpEntryFrame_4D75F0(uint32(frame))
	return frame
}

//export sub_4D76E0
func sub_4D76E0(value C.int) C.int {
	SetQuestRestoreQueued_4D76E0(int(value))
	return value
}

//export sub_4D76F0
func sub_4D76F0() C.int {
	return C.int(QuestRestoreQueued_4D76F0())
}

//export sub_4D79A0
func sub_4D79A0(player C.char) C.int {
	return C.int(clearQuestDisconnectAfterSave_4D79A0(uint8(player)))
}
