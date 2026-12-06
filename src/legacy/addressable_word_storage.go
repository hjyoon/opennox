package legacy

import "github.com/opennox/opennox/v1/legacy/common/alloc"

// Callbacks and fixtures retain addresses in this storage. Each word has PE32 width.
type legacyAddressableWordState struct {
	questWinContinueVisible_5A504C          uint32 // GAME.EXE 0044F059 toggles the continue prompt on the score screen.
	collisionPushScaleBits_5CE688           uint32 // Binary32 push scale used by GAME.EXE at 005511CD.
	collisionSpringBits_5CE68C              uint32 // Binary32 spring coefficient used by GAME.EXE at 005489F3.
	inventoryAutoMapThingIndex_6D7C30       uint32 // GAME.EXE 0x466138 caches the AutoMap type.
	inventoryGoldThingIndex_6D7C34          uint32 // GAME.EXE 0x4660AF caches the Gold type.
	inventoryIdentifyThingIndex_6D7C38      uint32 // GAME.EXE 0x466104 caches the Identify type.
	sentryRayCount_7170DC                   uint32
	questMapHistoryCount_74E650             uint32 // GAME.EXE 0x4D0F64 reads the number of map records.
	questMapHistoryClock_74E654             uint32 // GAME.EXE 0x4D0F3A initializes the history clock to 1000.
	importantQueueHeadSlot_7528DC           uint32
	importantQueueTailSlot_7528E0           uint32
	mapgenProgressCurrentTicks_833AA0       uint32 // GAME.EXE 0x52360D stores the current tick count.
	mapgenProgressLastUpdateTicks_833AA4    uint32 // GAME.EXE 0x523666 records the tick count after displaying progress.
	mapgenSecondPrefabStartXBits_833AD8     uint32 // GAME.EXE 0x525F49 writes the second start's X coordinate.
	mapgenSecondPrefabStartYBits_833ADC     uint32 // GAME.EXE 0x525F54 writes the second start's Y coordinate.
	mapgenThirdPrefabStartXBits_833AE0      uint32 // GAME.EXE 0x526034 writes the third start's X coordinate.
	mapgenThirdPrefabStartYBits_833AE4      uint32 // GAME.EXE 0x525FF6 writes the third start's Y coordinate.
	glyphSpellTypeIndex_833B34              uint32 // GAME.EXE 0052C3F9 caches the Glyph type used by Burn and other spells.
	meteorTypeIndex_833B90                  uint32 // GAME.EXE 0052D9E9 caches the Meteor type.
	golemDebrisIndex_834A50                 uint32 // GAME.EXE 0054A132 advances the Golem debris sequence.
	skeletonDebrisIndex_834A58              uint32 // GAME.EXE 0054A72D advances the Skeleton debris sequence.
	questDiamondTypeIndex_834AB0            uint32 // GAME.EXE 0054D0AF caches the Diamond type for Quest losses.
	boulderDebrisIndex_834ACC               uint32 // GAME.EXE 0054E5FD advances the Boulder debris sequence.
	startupCDNotificationPending_611CD0     uint32
	startupCDOpenNotification_611CD4        uint32
	startupWasUnpaused_611CD8               uint32
	startupMusicPaused_611CDC               uint32
	timedPauseDeadline_611CF4               uint32
	importantRecipientMask_85B404           uint32
	gameSettingsDirty_62F180                uint32 // GAME.EXE 0x416236 marks a changed settings record for publication.
	displayModeCount_9753A0                 uint32 // GAME.EXE 0047FD50 writes the number of display mode records.
	mapgenSelectedObjectTypeIndex_97CB90    uint32 // GAME.EXE 0x527957 stores the selected type for generation.
	mapgenNextObjectExtent_97CB94           uint32 // GAME.EXE 0x503DA4 stores the next object extent.
	mapWallMaxX_689580                      uint32 // GAME.EXE 0x42A118 accumulates the wall bounds.
	mapWallMaxY_689588                      uint32 // GAME.EXE 0x42A144 accumulates the wall bounds.
	statsRandomWriteIndex_6896A4            uint32 // GAME.EXE 0042ABD6 uses this index for the table write.
	statsRandomSubtractIndex_6896A8         uint32 // GAME.EXE 0042ABB8 uses this index for the subtrahend.
	wolKickedNoticePending_69B58C           uint32 // GAME.EXE 0x43B73F saves the kick notice until the browser window exists.
	wolTimeoutNoticePending_69B590          uint32 // GAME.EXE 0x43B7AF saves the timeout notice until the browser window exists.
	briefingScrollYBits_69F4C0              uint32 // GAME.EXE 0044E700 stores the current briefing text Y as float bits.
	questWinStatLabelWidth_69F970           uint32 // GAME.EXE 0045093C caps the score label width at 85 pixels.
	questStageEndSoundPending_69F974        uint32 // GAME.EXE 00450A05 requests the sound played at 0044E823.
	fadeObjects_59ABC4                      uint32 // PE32 file offset 0x19ABC4. GAME.EXE 0047560F reads FadeObjects.
	nox_client_highResFloors_154952         uint32
	nox_client_highResFrontWalls_80820      uint32
	nox_client_translucentFrontWalls_805844 uint32
	nox_wol_servers_sorting_166704          uint32
	questStageContinueVisible_5A5080        uint32 // GAME.EXE 0044F23A toggles the continue prompt on the stage screen.
	minimapZoom_5AB6F0                      uint32 // Signed PE32 zoom at file offset 0x1AB6F0, initially 1110.
	floorStampPass_5ACD44                   uint32
}

var legacyAddressableWords = func() *legacyAddressableWordState {
	state, _ := alloc.New(legacyAddressableWordState{})
	*state = legacyAddressableWordState{
		questWinContinueVisible_5A504C:     0x1,
		collisionPushScaleBits_5CE688:      0x42200000,
		collisionSpringBits_5CE68C:         0x42c80000,
		fadeObjects_59ABC4:                 1,
		nox_client_highResFloors_154952:    1,
		nox_client_highResFrontWalls_80820: 0x1,
		nox_wol_servers_sorting_166704:     0x6,
		questStageContinueVisible_5A5080:   0x1,
		minimapZoom_5AB6F0:                 0x456,
		floorStampPass_5ACD44:              0xffffffff,
	}
	return state
}()

// GlyphSpellTypeCache_833B34 returns the shared Glyph type word.
func GlyphSpellTypeCache_833B34() *uint32 {
	return &legacyAddressableWords.glyphSpellTypeIndex_833B34
}

// MeteorTypeCache_833B90 returns the shared Meteor type word.
func MeteorTypeCache_833B90() *uint32 {
	return &legacyAddressableWords.meteorTypeIndex_833B90
}
