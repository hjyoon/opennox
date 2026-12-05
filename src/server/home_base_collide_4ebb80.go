package server

import (
	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/common/sound"
)

const (
	homeBaseGameBallName4EBB80      = "GameBall"
	homeBaseGameBallStartName4EBB80 = "GameBallStart"
	homeBaseRandomDebugPath4EBB80   = `C:\NoxPost\src\Server\Object\collide\objcoll.c`
	homeBaseRandomDebugLine4EBB80   = int32(0x0f57)
	homeBaseScoreDelta4EBB80        = int32(1)
	homeBaseScoreAudio4EBB80        = uint32(sound.SoundBallHitGoal)
	homeBaseScorePointFX4EBB80      = uint32(netmsg.MSG_FX_WHITE_FLASH)
	homeBaseRespawnPointFX4EBB80    = uint32(netmsg.MSG_FX_BLUE_SPARKS)
)

type homeBaseCollideHooks4EBB80[O, D, T, U, P comparable] struct {
	lookupType          func(string) uint32
	loadTypeIndex       func(O) uint16
	loadUpdate          func(O) D
	loadLastCarrier     func(D) O
	hasTeam             func(O) bool
	loadTeamID          func(O) uint8
	teamByID            func(uint8) T
	changeScore         func(O, int32)
	reportPlayerScore   func(O)
	loadTeamScore       func(T) int32
	changeTeamScore     func(T, int32)
	observerMode        func() uint32
	loadPlayerUpdate    func(O) U
	loadPlayer          func(U) P
	observerUpdate      func(P, P)
	audio               func(uint32, O)
	pointFX             func(uint32, O) uint32
	firstObject         func() O
	nextObject          func(O) O
	randomInt           func(int32, int32, string, int32) int32
	clearOwner          func(O)
	moveToMarker        func(O, O)
	storeVelocityX      func(O, float32)
	storeVelocityY      func(O, float32)
	storeForceX         func(O, float32)
	storeExternalAccelY func(O, float32)
}

// GAME.EXE 004EBB80 (PE32 file offset 0xEBB80) awards a point to the
// home-base team. It credits the last carrier for a personal point when
// the two team pointers are equal. The scores precede the return to a start.
func handleFlagBallHomeBaseCollision_4EBB80[O, D, T, U, P comparable, C any](
	homeBase, collider O,
	_ C,
	hooks homeBaseCollideHooks4EBB80[O, D, T, U, P],
) uint32 {
	gameBallType := hooks.lookupType(homeBaseGameBallName4EBB80)
	startMarkerType := hooks.lookupType(homeBaseGameBallStartName4EBB80)

	var zeroObject O
	if collider == zeroObject {
		return startMarkerType
	}
	colliderType := uint32(hooks.loadTypeIndex(collider))
	if colliderType != gameBallType {
		return colliderType
	}

	ball := collider
	update := hooks.loadUpdate(ball) // 004EBBC0 reads PE32 Object +0x2EC.
	var zeroTeam T
	homeTeam := zeroTeam
	if hooks.hasTeam(homeBase) {
		homeTeam = hooks.teamByID(hooks.loadTeamID(homeBase))
	}

	lastCarrierTeam := zeroTeam
	lastCarrier := hooks.loadLastCarrier(update)
	if lastCarrier != zeroObject && hooks.hasTeam(lastCarrier) {
		lastCarrier = hooks.loadLastCarrier(update)
		lastCarrierTeam = hooks.teamByID(hooks.loadTeamID(lastCarrier))
	}
	if homeTeam == lastCarrierTeam {
		lastCarrier = hooks.loadLastCarrier(update)
		hooks.changeScore(lastCarrier, homeBaseScoreDelta4EBB80)
		lastCarrier = hooks.loadLastCarrier(update)
		hooks.reportPlayerScore(lastCarrier)
	}

	if homeTeam != zeroTeam {
		teamScore := hooks.loadTeamScore(homeTeam)
		hooks.changeTeamScore(homeTeam, teamScore+homeBaseScoreDelta4EBB80)
		if hooks.observerMode() != 0 {
			lastCarrier = hooks.loadLastCarrier(update)
			if lastCarrier != zeroObject {
				playerUpdate := hooks.loadPlayerUpdate(lastCarrier)
				var zeroUpdate U
				if playerUpdate != zeroUpdate {
					player := hooks.loadPlayer(playerUpdate)
					var zeroPlayer P
					hooks.observerUpdate(player, zeroPlayer)
				}
			}
		}
		hooks.audio(homeBaseScoreAudio4EBB80, homeBase)
		hooks.pointFX(homeBaseScorePointFX4EBB80, ball)
	}

	var markerCount int32
	for obj := hooks.firstObject(); obj != zeroObject; obj = hooks.nextObject(obj) {
		if uint32(hooks.loadTypeIndex(obj)) == startMarkerType {
			markerCount++
		}
	}

	selectedMarker := hooks.randomInt(
		0,
		markerCount-1,
		homeBaseRandomDebugPath4EBB80,
		homeBaseRandomDebugLine4EBB80,
	)
	for marker := hooks.firstObject(); marker != zeroObject; marker = hooks.nextObject(marker) {
		if uint32(hooks.loadTypeIndex(marker)) != startMarkerType {
			continue
		}
		if selectedMarker == 0 {
			hooks.clearOwner(ball)
			hooks.moveToMarker(ball, marker)
			respawnFXResult := hooks.pointFX(homeBaseRespawnPointFX4EBB80, ball)
			hooks.storeVelocityX(ball, 0)      // PE32 +0x50, written at 004EBD27.
			hooks.storeVelocityY(ball, 0)      // PE32 +0x54, written at 004EBD2A.
			hooks.storeForceX(ball, 0)         // PE32 +0x58, written at 004EBD2D.
			hooks.storeExternalAccelY(ball, 0) // PE32 +0x64, written at 004EBD30.
			return respawnFXResult
		}
		selectedMarker--
	}
	return 0
}
