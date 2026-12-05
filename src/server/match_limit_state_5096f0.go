package server

import (
	"encoding/binary"

	"github.com/opennox/libs/noxnet/netmsg"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
)

const (
	timerExpiryTeamModes5096F0      = uint32(noxflags.GameModeCTF | noxflags.GameModeFlagBall) // GAME.EXE 00509832.
	timerExpiryHighScoreModes5096F0 = uint32(noxflags.GameModeKOTR | noxflags.GameModeArena)   // 00509854.
	timerExpiryQuestPlaying5096F0   = uint32(1)                                                // 0050974F checks Player PE32 +0x12B8.
	suddenDeathAudioKind5096F0      = int32(2)                                                 // 00509807 passes the object sound kind.
)

type matchTimerExpiryHooks5096F0[O, U, P comparable] struct {
	timerExpired              func() int32
	hasGameFlags              func(uint32) bool
	switchToNextMap           func()
	printAutoExit             func()
	firstPlayerUnit           func() O
	nextPlayerUnit            func(O) O
	loadUpdate                func(O) U
	loadQuestExitObject       func(U) O
	loadPlayer                func(U) P
	loadQuestParticipation    func(P) uint32
	recordQuestProgress       func(O)
	countdownOverrideActive   func() int32
	resolveTeamWinner         func() int32
	resolveHighScoreWinner    func() int32
	resolveLowScoreWinner     func() int32
	setGameFlags              func(uint32)
	loadViewCenterX           func(P) float32
	loadViewCenterY           func(P) float32
	loadPlayerIndex           func(P) uint8
	sendSuddenDeathWhiteFlash func(uint8, [5]byte)
	loadNetCode               func(O) uint32
	audioEvent                func(uint32, O, int32, uint32)
	disableMatchTimer         func() int32
}

func encodeSuddenDeathWhiteFlash_5096F0(viewCenterX, viewCenterY float32) [5]byte {
	packet := [5]byte{byte(netmsg.MSG_FX_WHITE_FLASH)}                                                    // 00509798 sets the opcode.
	binary.LittleEndian.PutUint16(packet[1:], uint16(x87TruncSignedQwordLow566DCC(float64(viewCenterX)))) // 005097C8.
	binary.LittleEndian.PutUint16(packet[3:], uint16(x87TruncSignedQwordLow566DCC(float64(viewCenterY)))) // 005097DE.
	return packet
}

// GAME.EXE 005096F0 (PE32 file offset 0x1096F0) dispatches an expired timer to
// the Quest transition, round winner, or sudden-death path. The flash reloads
// Player for both view-center coordinates and the recipient index.
func handleMatchTimerExpiry_5096F0[O, U, P comparable](hooks matchTimerExpiryHooks5096F0[O, U, P]) int32 {
	result := hooks.timerExpired()
	if result == 0 {
		return result
	}

	var nilObject O
	var nilUpdate U
	if hooks.hasGameFlags(uint32(noxflags.GameModeQuest)) {
		hooks.switchToNextMap()
		hooks.printAutoExit()
		for unit := hooks.firstPlayerUnit(); unit != nilObject; unit = hooks.nextPlayerUnit(unit) {
			update := hooks.loadUpdate(unit)
			if hooks.loadQuestExitObject(update) == nilObject {
				player := hooks.loadPlayer(update)
				if hooks.loadQuestParticipation(player) == timerExpiryQuestPlaying5096F0 {
					hooks.recordQuestProgress(unit)
				}
			}
		}
		return hooks.disableMatchTimer()
	}

	if hooks.countdownOverrideActive() == 0 {
		if hooks.hasGameFlags(timerExpiryTeamModes5096F0) {
			_ = hooks.resolveTeamWinner()
			return hooks.disableMatchTimer()
		}
		if hooks.hasGameFlags(timerExpiryHighScoreModes5096F0) {
			_ = hooks.resolveHighScoreWinner()
			return hooks.disableMatchTimer()
		}
		if hooks.hasGameFlags(uint32(noxflags.GameModeElimination)) {
			_ = hooks.resolveLowScoreWinner()
		}
		return hooks.disableMatchTimer()
	}

	hooks.setGameFlags(uint32(noxflags.GameSuddenDeath))
	for unit := hooks.firstPlayerUnit(); unit != nilObject; unit = hooks.nextPlayerUnit(unit) {
		update := hooks.loadUpdate(unit)
		if update != nilUpdate {
			player := hooks.loadPlayer(update)
			viewCenterX := hooks.loadViewCenterX(player)
			player = hooks.loadPlayer(update)
			viewCenterY := hooks.loadViewCenterY(player)
			player = hooks.loadPlayer(update)
			recipient := hooks.loadPlayerIndex(player)
			hooks.sendSuddenDeathWhiteFlash(recipient, encodeSuddenDeathWhiteFlash_5096F0(viewCenterX, viewCenterY))
		}
		hooks.audioEvent(
			uint32(sound.SoundHecubahTaunt), // GAME.EXE 0050980A pushes 582.
			unit,
			suddenDeathAudioKind5096F0,
			hooks.loadNetCode(unit),
		)
	}
	return hooks.disableMatchTimer()
}
