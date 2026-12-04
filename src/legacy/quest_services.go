package legacy

import "github.com/opennox/opennox/v1/common/memmap"

var (
	Nox_server_questNextStageThreshold_4D74F0 func(lvl int32) int32
	SoloQuestSelectionWord_4D6F30             func() int
)

// SoloQuestMenuRequestOffset_75041C is read by GAME.EXE 004D6FA0.
// The connection and server browser use requests 1 (start) and 2 (cancel).
const SoloQuestMenuRequestOffset_75041C = 1556104

// GAME.EXE 004D72D9 saves the previous region count for later comparison.
const questPreviousRegionCountOffset_750438 = 1556132

// GAME.EXE 004D7444 stores readiness for the next Quest map.
const questMapTransitionReadyOffset_750428 = 1556116

// GAME.EXE 004D76E4 stores the queued player restore state.
const questRestoreQueuedOffset_750430 = 1556124

// GAME.EXE 004D7096 saves server access before starting Solo Quest.
const QuestServerWasClosedOffset_75044C = 1556152

// GAME.EXE 004D6F64 stores the selected Quest mode.
const QuestModeSelectionOffset_750454 = 1556160

// GAME.EXE 004D6F84 stores the Quest join selection.
const QuestJoinSelectionOffset_750458 = 1556164

// GAME.EXE 0051A944 stores the minion encounter flag.
const questMinionsEnabledOffset_81B844 = 2388656

// GAME.EXE 0051A924 stores the selected creature generator group.
const questGeneratorGroupOffset_81B848 = 2388660

func legacyQuestStateWord(offset uintptr) *uint32 {
	return memmap.PtrUint32(0x5D4594, offset)
}

func setQuestPolygonCount4D72D0(regionCount int32) int32 {
	previous := uint32(legacyWords.questRegionCount_750434)
	*legacyQuestStateWord(questPreviousRegionCountOffset_750438) = previous
	legacyWords.questRegionCount_750434 = legacyUint32(regionCount)
	return int32(previous)
}
