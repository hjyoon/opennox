package legacy

import "github.com/opennox/opennox/v1/common/memmap"

var (
	Nox_server_questNextStageThreshold_4D74F0 func(lvl int32) int32
	Sub_4D6F30                                func() int
)

// SoloQuestMenuRequestOffset_75041C is read by GAME.EXE 004D6FA0.
// The connection and server browser use requests 1 (start) and 2 (cancel).
const SoloQuestMenuRequestOffset_75041C = 1556104

// GAME.EXE 004D72D9 saves the previous region count for later comparison.
const questPreviousRegionCountOffset_750438 = 1556132

func legacyQuestStateWord(offset uintptr) *uint32 {
	return memmap.PtrUint32(0x5D4594, offset)
}

func setQuestPolygonCount4D72D0(regionCount int32) int32 {
	previous := uint32(legacyWords.questRegionCount_750434)
	*legacyQuestStateWord(questPreviousRegionCountOffset_750438) = previous
	legacyWords.questRegionCount_750434 = legacyUint32(regionCount)
	return int32(previous)
}
