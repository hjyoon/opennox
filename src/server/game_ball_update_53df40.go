package server

import (
	"math"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
)

const (
	gameBallUpdateDragBits53DF40      = uint32(0x3C23D70A) // GAME.EXE 0053DF4F writes 0.01f to Object +0x70.
	gameBallInactiveLimitMillis53DF40 = uint64(20000)      // GAME.EXE 0053DF98 compares unsigned elapsed milliseconds.
	gameBallUpdateTraceFlags53DF40    = uint8(MapTraceIncludeDoors | MapTraceIgnoreWindows)
	gameBallUpdateOwnerGap53DF40      = float64(10)
	gameBallUpdateReleaseOffset53DF40 = float64(20)
	gameBallUpdateReleaseForce53DF40  = float32(30)
)

type gameBallUpdateHooks53DF40[O comparable, D any] struct {
	loadUpdate                func(O) D
	storeDrag                 func(O, uint32)
	loadLastCarrier           func(D) O
	loadFlagsLow              func(O) uint8
	carrierState              func(O, O)
	changeTeam                func(O)
	ballStatus                func(uint8, uint16)
	loadMillis                func() uint64
	loadLastActiveMillis      func(D) uint64
	resetBall                 func(O)
	loadOwner                 func(O) O
	loadFrame                 func() uint32
	loadLastCarrierFrame      func(D) uint32
	loadPossessionLimitFrames func(D) uint32
	loadFlags                 func(O) uint32
	storeFlags                func(O, uint32)
	storeLastActiveMillis     func(D, uint64)
	clearOwner                func(O)
	loadRadius                func(O) float32
	loadPosX                  func(O) float32
	loadPosY                  func(O) float32
	loadDirection             func(O) int16
	loadDirectionCos          func(uint8) float32
	loadDirectionSin          func(uint8) float32
	trace                     func(types.Pointf, types.Pointf, uint8) bool
	move                      func(O, types.Pointf)
	storeDamageSource         func(O, O)
	randomInt                 func(int32, int32) int32
	applyForce                func(O, types.Pointf, float32)
	audio                     func(uint32, O)
	loadVelocityX             func(O) float32
	loadVelocityY             func(O) float32
	loadCarrierClearSpeed     func(D) float32
	storeLastCarrier          func(D, O)
}

// GAME.EXE 0053DF40 (PE32 file offset 0x13DF40) updates possession, motion and
// return timing. The update record is read once at entry. Ownership and the
// last carrier are read again after the callbacks that can change them.
func gameBallUpdate53DF40[O comparable, D any](
	ball O,
	hooks gameBallUpdateHooks53DF40[O, D],
) {
	update := hooks.loadUpdate(ball)
	hooks.storeDrag(ball, gameBallUpdateDragBits53DF40)

	var zero O
	lastCarrier := hooks.loadLastCarrier(update)
	if lastCarrier != zero && hooks.loadFlagsLow(lastCarrier)&uint8(object.FlagDestroyed) != 0 {
		hooks.carrierState(ball, zero)
		hooks.changeTeam(ball)
		hooks.ballStatus(GameBallAway, 0)
	}

	if hooks.loadMillis()-hooks.loadLastActiveMillis(update) > gameBallInactiveLimitMillis53DF40 {
		hooks.resetBall(ball)
		return
	}

	owner := hooks.loadOwner(ball)
	if owner == zero {
		velocityY := hooks.loadVelocityY(ball)
		velocityX := hooks.loadVelocityX(ball)
		flags := hooks.loadFlags(ball)
		hooks.storeFlags(ball, flags&^uint32(object.FlagNoCollide))
		speed := math.Sqrt(float64(velocityX)*float64(velocityX) + float64(velocityY)*float64(velocityY))
		if float64(hooks.loadCarrierClearSpeed(update)) > speed {
			hooks.storeLastCarrier(update, zero)
		}
		return
	}

	if owner != hooks.loadLastCarrier(update) ||
		hooks.loadFrame()-hooks.loadLastCarrierFrame(update) <= hooks.loadPossessionLimitFrames(update) {
		flags := hooks.loadFlags(ball)
		hooks.storeFlags(ball, flags|uint32(object.FlagNoCollide))
		hooks.storeLastActiveMillis(update, hooks.loadMillis())

		owner = hooks.loadOwner(ball)
		if hooks.loadFlags(owner)&uint32(object.FlagDead|object.FlagDestroyed) != 0 {
			hooks.clearOwner(ball)
			hooks.carrierState(ball, zero)
			hooks.changeTeam(ball)
			hooks.ballStatus(GameBallAway, 0)
			return
		}

		ownerRadius := hooks.loadRadius(owner)
		startX := hooks.loadPosX(owner)
		ballRadius := hooks.loadRadius(ball)
		startY := hooks.loadPosY(owner)
		distance := float64(ownerRadius) + float64(ballRadius) + gameBallUpdateOwnerGap53DF40
		cosine := hooks.loadDirectionCos(uint8(hooks.loadDirection(owner)))
		destinationX := float32(distance*float64(cosine) + float64(hooks.loadPosX(owner)))
		sine := hooks.loadDirectionSin(uint8(hooks.loadDirection(owner)))
		destinationY := float32(distance*float64(sine) + float64(hooks.loadPosY(owner)))
		destination := types.Pointf{X: destinationX, Y: destinationY}
		if hooks.trace(types.Pointf{X: startX, Y: startY}, destination, gameBallUpdateTraceFlags53DF40) {
			hooks.move(ball, destination)
		}
		return
	}

	flags := hooks.loadFlags(ball)
	hooks.storeFlags(ball, flags&^uint32(object.FlagNoCollide))
	hooks.storeDamageSource(ball, zero) // PE32 Object +0x208, cleared at 0053DFF1.
	releaseOwner := hooks.loadOwner(ball)
	direction := uint8(int32(hooks.loadDirection(releaseOwner)) + hooks.randomInt(-32, 32))
	cosine := hooks.loadDirectionCos(direction)
	sine := hooks.loadDirectionSin(direction)
	origin := types.Pointf{
		X: float32(float64(hooks.loadPosX(ball)) - float64(cosine)*gameBallUpdateReleaseOffset53DF40),
		Y: float32(float64(hooks.loadPosY(ball)) - float64(sine)*gameBallUpdateReleaseOffset53DF40),
	}
	hooks.applyForce(ball, origin, gameBallUpdateReleaseForce53DF40)
	hooks.clearOwner(ball)
	hooks.ballStatus(GameBallAway, 0)
	hooks.audio(uint32(sound.SoundBallThrow), ball)
}
