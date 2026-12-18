package legacy

import "github.com/opennox/opennox/v1/legacy/common/alloc"

type worldWordState struct {
	wolSelectedLoginRecordIndex_595A8C uint32 // GAME.EXE 0x41FC2F stores the current login slot.
	buffIterationTableCount_597244     uint32 // GAME.EXE 00424CB0 reads the number of IDs in the buff iteration table.
	wolServiceCallsDisabled_5D707C     uint32 // GAME.EXE 0x40D259 checks this before calling the WOL service.
	deathFeedWriteIndex_6FA410         uint32 // GAME.EXE 004952CD advances the insertion index in the death feed.
	deathFeedOldestIndex_6FA414        uint32 // GAME.EXE 0049522F advances the oldest slot on wrap.
	nearbyServerCount_7139DC           uint32 // GAME.EXE 004A2658 counts entries stored in the proximity popup.
	summonBlueSparkTypeIndex_715160    uint32 // GAME.EXE 004B7F11 caches the BlueSpark drawable type used by the summon effect.
	sphericalShieldSpriteFound_715190  uint32 // GAME.EXE 004B8204 marks an existing shield sprite during the scan.
	chakramSelectedTargetPE32_75324C   uint32 // GAME.EXE 004EB3CA stores the selected target pointer in the PE32 scratch state.
	scriptWideStringCount_75AE20       uint32 // GAME.EXE 0x512E98 advances the wide string table count.
	projectileWallTraceReady_833EC0    uint32 // GAME.EXE 00537950 marks the recorded wall grid point available.
	serverGameplayRules_5D5330         uint32 // GAME.EXE 00409E4E stores the server option bits.
	mapFlagObjectCount_654D58          uint32 // GAME.EXE 00417EE1 counts map Flag objects for team setup.
	clientHighlightColor_853BAC        uint32 // GAME.EXE 004A956E stores the green highlight color used for the local player.
	nextMapPolygonIndex_595BC0         uint32 // GAME.EXE 00421157 advances the polygon allocation limit.
}

var worldWordStorage = func() *worldWordState {
	// The settings comparisons read up to 16 bytes on either side of a word.
	allocation, _ := alloc.New(struct {
		before [16]byte
		state  worldWordState
		after  [16]byte
	}{})
	state := &allocation.state
	state.wolSelectedLoginRecordIndex_595A8C = wolNoSavedLoginRecord
	state.buffIterationTableCount_597244 = 0x1d
	state.nextMapPolygonIndex_595BC0 = 0x1
	return state
}()

func ProjectileWallTraceReady_833EC0() uint32 {
	return worldWordStorage.projectileWallTraceReady_833EC0
}

func SetProjectileWallTraceReady_833EC0(ready uint32) {
	worldWordStorage.projectileWallTraceReady_833EC0 = ready
}
