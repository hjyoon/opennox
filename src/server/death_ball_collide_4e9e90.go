package server

import (
	"math"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/legacycrt"
)

const (
	deathBallDoorClassMask4E9E90      = uint8(0x80)
	deathBallDamageType4E9E90         = uint32(2)
	deathBallWallReflectAudio4E9E90   = uint32(37)
	deathBallDoorReflectAudio4E9E90   = uint32(283)
	deathBallCollideDamageKey4E9E90   = "DeathBallCollideDamage"
	deathBallReflectEpsilonBits57B770 = uint32(0x3dcccccd)
)

type deathBallCollideHooks4E9E90[O, C, U, P comparable] struct {
	loadClassByte     func(O) uint8
	loadDoorUpdate    func(O) U
	loadPrevX         func(O) float32
	loadPrevY         func(O) float32
	storeNewX         func(O, float32)
	storeNewY         func(O, float32)
	loadPosX          func(O) float32
	loadPosY          func(O) float32
	loadDoorDirection func(U) int32
	loadDirectionY    func(int32) int32
	loadDirectionX    func(int32) int32
	doorReflect       func(O, float32, float32)
	audio             func(uint32, O)
	balanceFloat      func(string) float64
	floatToInt        func(float32) int32
	findParent        func(O) O
	targetDamage      func(O, O, O, int32, uint32) int32
	wallReflect       func(C, O)
	traceHitPoint     func() P
	loadTraceY        func(P) int32
	loadTraceX        func(P) int32
	damageMap         func(int32, int32, int32, uint32, O)
}

// deathBallCollide4E9E90 preserves GAME.EXE 004E9E90. The target class is
// the first object field observed. Door collisions copy both previous-position
// words before any live position reload, construct the original table normal,
// and return after reflection and audio. Non-Door targets use a freshly rounded
// balance value, then a live owner-chain and Damage callback. The wall path
// reflects and emits audio before acquiring the trace point; after balance
// conversion it reads trace Y before X.
func deathBallCollide4E9E90[O, C, U, P comparable](
	source, target O,
	collision C,
	hooks deathBallCollideHooks4E9E90[O, C, U, P],
) {
	var zeroObject O
	if target != zeroObject {
		if hooks.loadClassByte(target)&deathBallDoorClassMask4E9E90 != 0 {
			update := hooks.loadDoorUpdate(target)
			previousX := hooks.loadPrevX(source)
			previousY := hooks.loadPrevY(source)
			hooks.storeNewX(source, previousX)
			hooks.storeNewY(source, previousY)

			targetX := hooks.loadPosX(target)
			deltaX := objectForceSub53_52DF80(float64(targetX), objectForceMemory32_52DF80(hooks.loadPrevX(source)))
			targetY := hooks.loadPosY(target)
			directionY := hooks.loadDoorDirection(update)
			deltaY := objectForceSub53_52DF80(float64(targetY), objectForceMemory32_52DF80(hooks.loadPrevY(source)))

			normalX := legacycrt.Float32TowardZero(-float64(hooks.loadDirectionY(directionY)))
			directionX := hooks.loadDoorDirection(update)
			wideNormalY := float64(hooks.loadDirectionX(directionX))
			normalY := legacycrt.Float32TowardZero(wideNormalY)
			dot := objectForceAdd53_52DF80(
				objectForceMul53_52DF80(wideNormalY, deltaY),
				objectForceMul53_52DF80(float64(normalX), deltaX),
			)
			// GAME.EXE negates only for an ordered, strict positive result.
			// Equal, negative, and unordered values keep the original normal.
			if dot > 0 {
				normalX = -normalX
				normalY = -normalY
			}
			hooks.doorReflect(source, normalX, normalY)
			hooks.audio(deathBallDoorReflectAudio4E9E90, source)
			return
		}

		damage := hooks.floatToInt(legacycrt.Float32TowardZero(hooks.balanceFloat(deathBallCollideDamageKey4E9E90)))
		parent := hooks.findParent(source)
		_ = hooks.targetDamage(target, parent, source, damage, deathBallDamageType4E9E90)
		return
	}

	var zeroCollision C
	if collision == zeroCollision {
		return
	}
	hooks.wallReflect(collision, source)
	hooks.audio(deathBallWallReflectAudio4E9E90, source)
	point := hooks.traceHitPoint()
	var zeroPoint P
	if point == zeroPoint {
		return
	}
	damage := hooks.floatToInt(legacycrt.Float32TowardZero(hooks.balanceFloat(deathBallCollideDamageKey4E9E90)))
	y := hooks.loadTraceY(point)
	x := hooks.loadTraceX(point)
	hooks.damageMap(x, y, damage, deathBallDamageType4E9E90, source)
}

// deathBallTraceHitResult537760 preserves GAME.EXE 00537760: the fixed trace
// point is not acquired at all when the ready word is zero.
func deathBallTraceHitResult537760[P comparable](ready func() uint32, point func() P) P {
	if ready() == 0 {
		var zero P
		return zero
	}
	return point()
}

type deathBallDoorReflectHooks57B770[V comparable] struct {
	loadVelocityX  func(V) float32
	loadVelocityY  func(V) float32
	storeVelocityX func(V, float32)
	storeVelocityY func(V, float32)
}

// deathBallDoorReflectCore57B770 uses the gameplay x87 precision and store
// boundaries of GAME.EXE 0057B770. It reloads velocity in X,Y,Y,X order
// and stores X before Y.
func deathBallDoorReflectCore57B770[V comparable](
	velocity V,
	normalX, normalY float32,
	hooks deathBallDoorReflectHooks57B770[V],
) {
	memory := objectForceMemory32_52DF80
	add, sub := objectForceAdd53_52DF80, objectForceSub53_52DF80
	mul, div := objectForceMul53_52DF80, objectForceDiv53_52DF80
	spill := legacycrt.Float32TowardZero
	nx, ny := float64(normalX), float64(normalY)
	nxMem, nyMem := memory(normalX), memory(normalY)
	lengthSquared := add(mul(nx, nx), mul(ny, ny))
	denominator := add(
		monsterMoveForceSqrtChop53_50D50C(lengthSquared),
		float64(math.Float32frombits(deathBallReflectEpsilonBits57B770)),
	)

	velocityXForParallel := hooks.loadVelocityX(velocity)
	velocityYForParallel := hooks.loadVelocityY(velocity)
	parallel := div(
		add(
			mul(float64(velocityXForParallel), nxMem),
			mul(float64(velocityYForParallel), nyMem),
		),
		denominator,
	)
	negativeY := -ny
	velocityYForOrthogonal := hooks.loadVelocityY(velocity)
	velocityXForOrthogonal := hooks.loadVelocityX(velocity)
	orthogonal := spill(div(
		add(
			mul(nx, memory(velocityYForOrthogonal)),
			mul(negativeY, memory(velocityXForOrthogonal)),
		),
		denominator,
	))
	parallelX := spill(div(mul(parallel, nxMem), denominator))
	parallelY := spill(div(mul(parallel, nyMem), denominator))
	orthogonalX := spill(div(mul(float64(orthogonal), negativeY), denominator))
	orthogonalY := div(mul(float64(orthogonal), nxMem), denominator)
	hooks.storeVelocityX(velocity, spill(sub(float64(orthogonalX), memory(parallelX))))
	hooks.storeVelocityY(velocity, spill(sub(orthogonalY, memory(parallelY))))
}

func deathBallDoorReflect57B770(velocityX, velocityY, normalX, normalY float32) (float32, float32) {
	type velocity57B770 struct {
		x float32
		y float32
	}
	velocity := &velocity57B770{x: velocityX, y: velocityY}
	deathBallDoorReflectCore57B770(velocity, normalX, normalY, deathBallDoorReflectHooks57B770[*velocity57B770]{
		loadVelocityX: func(value *velocity57B770) float32 { return value.x },
		loadVelocityY: func(value *velocity57B770) float32 { return value.y },
		storeVelocityX: func(value *velocity57B770, result float32) {
			value.x = result
		},
		storeVelocityY: func(value *velocity57B770, result float32) {
			value.y = result
		},
	})
	return velocity.x, velocity.y
}

func deathBallDoorDirection4E9E90(direction int32) ntype.Point32 {
	if direction < 0 || direction >= int32(len(doorDirectionVectors_5B6E58)) {
		panic("DeathBall Door direction is outside the original 0..31 table")
	}
	return doorDirectionVectors_5B6E58[direction]
}

// DoorDirectionX exposes the native signed X component shared by Door
// transfer and DeathBall collision handling.
func DoorDirectionX(direction int32) int32 {
	return deathBallDoorDirection4E9E90(direction).X
}

// DoorDirectionY exposes the native signed Y component shared by Door
// transfer and DeathBall collision handling.
func DoorDirectionY(direction int32) int32 {
	return deathBallDoorDirection4E9E90(direction).Y
}
