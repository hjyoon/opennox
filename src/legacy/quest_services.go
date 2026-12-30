package legacy

import "github.com/opennox/opennox/v1/common/memmap"

var (
	Nox_server_questNextStageThreshold_4D74F0 func(lvl int32) int32
	SoloQuestSelectionWord_4D6F30             func() int
)

const questStateBase_5D4594 = 0x5D4594

const (
	// The connection and server browser use menu requests 1 (start) and 2 (cancel).
	SoloQuestMenuRequestOffset_75041C     = 0x75041C - questStateBase_5D4594 // Read by GAME.EXE 004D6FA0.
	questWarpEntryFrameOffset_750420      = 0x750420 - questStateBase_5D4594 // GAME.EXE 004D75F4 stores the frame on warp entry.
	questMapTransitionReadyOffset_750428  = 0x750428 - questStateBase_5D4594 // GAME.EXE 004D7444 stores map readiness.
	questWarpEnabledOffset_75042C         = 0x75042C - questStateBase_5D4594 // GAME.EXE 004D75CA stores the full DWORD.
	questRestoreQueuedOffset_750430       = 0x750430 - questStateBase_5D4594 // GAME.EXE 004D76E4 stores the queued player restore state.
	questPreviousRegionCountOffset_750438 = 0x750438 - questStateBase_5D4594 // GAME.EXE 004D72D9 saves the previous region count.
	QuestServerWasClosedOffset_75044C     = 0x75044C - questStateBase_5D4594 // GAME.EXE 004D7096 saves server access before Solo Quest.
	QuestModeSelectionOffset_750454       = 0x750454 - questStateBase_5D4594 // GAME.EXE 004D6F64 stores the selected Quest mode.
	QuestJoinSelectionOffset_750458       = 0x750458 - questStateBase_5D4594 // GAME.EXE 004D6F84 stores the Quest join selection.
	questMinionsEnabledOffset_81B844      = 0x81B844 - questStateBase_5D4594 // GAME.EXE 0051A944 stores the minion encounter flag.
	questGeneratorGroupOffset_81B848      = 0x81B848 - questStateBase_5D4594 // GAME.EXE 0051A924 stores the creature generator group.
)

func legacyQuestStateWord(offset uintptr) *uint32 {
	return memmap.PtrUint32(questStateBase_5D4594, offset)
}

func SoloQuestMenuRequest_4D6FA0() uint32 {
	return *legacyQuestStateWord(SoloQuestMenuRequestOffset_75041C)
}

func setQuestPolygonCount4D72D0(regionCount int32) int32 {
	previous := uint32(legacyWords.questRegionCount_750434)
	*legacyQuestStateWord(questPreviousRegionCountOffset_750438) = previous
	legacyWords.questRegionCount_750434 = legacyUint32(regionCount)
	return int32(previous)
}

func previousQuestPolygonCount_4D7300() int32 {
	return int32(*legacyQuestStateWord(questPreviousRegionCountOffset_750438))
}

func (t mapPolygonTable) setQuestRegionCount(regionCount int32) {
	if t.state == nil {
		setQuestPolygonCount4D72D0(regionCount)
		return
	}
	t.state.PreviousQuestRegionCount = t.state.QuestRegionCount
	t.state.QuestRegionCount = regionCount
}

func (t mapPolygonTable) previousQuestRegionCount() uint16 {
	if t.state == nil {
		return uint16(previousQuestPolygonCount_4D7300())
	}
	return uint16(t.state.PreviousQuestRegionCount)
}
