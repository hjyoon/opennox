package server

import (
	"math"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

// HasCollisionMotion_51B1FD reports whether this pass should queue the object
// for collision checks. GAME.EXE PE32 file offset 0x11B1FD.
func (obj *Object) HasCollisionMotion_51B1FD() bool {
	return !(insideCollisionRestRange(obj.MovementForce.X) && insideCollisionRestRange(obj.MovementForce.Y) &&
		insideCollisionRestRange(obj.HorizontalVelocity.X) && insideCollisionRestRange(obj.HorizontalVelocity.Y) &&
		insideCollisionDisplacementRestRange(obj.NextPosition.X, obj.WorldPosition.X) &&
		insideCollisionDisplacementRestRange(obj.NextPosition.Y, obj.WorldPosition.Y) &&
		insideCollisionRestRange(obj.Elevation) && insideCollisionRestRange(obj.VerticalSpeed))
}

func insideCollisionDisplacementRestRange(next, previous float32) bool {
	if next == previous {
		// Equal finite coordinates have zero displacement. Equal infinities
		// produce an unordered difference and take the collision branch.
		return !math.IsInf(float64(next), 0)
	}
	// 0051B20F and 0051B221 store the displacement toward zero.
	// The symmetric rest interval also covers the original absolute value.
	displacement := experienceSpill32TowardZero(experienceAdd53TowardZero(float64(next), -float64(previous)))
	return insideCollisionRestRange(displacement)
}

func insideCollisionRestRange(value float32) bool {
	const restLimit = float64(0.01) // GAME.EXE binary64 constants at 0x583C60 and 0x583CE8.
	// The original x87 unordered result takes the collision branch.
	motion := float64(value)
	return -restLimit < motion && motion < restLimit
}

// CommitMovementAndRefreshSpeed_51B453 commits the current tick's movement
// and prepares its speed for the next tick. GAME.EXE PE32 file offset 0x11B453.
func (obj *Object) CommitMovementAndRefreshSpeed_51B453() {
	obj.PreviousPosition = obj.WorldPosition
	obj.WorldPosition = obj.NextPosition
	obj.MovementForce = types.Pointf{}
	obj.FacingDirection = obj.NextFacingDirection
	obj.SlowStacks = min(obj.SlowStacks, 4)

	// FLD quiets a signaling bonus when it loads ST(0). FADD adds the base
	// from memory at 0051B492.
	speedWithBonus := objectForceAdd53_52DF80(float64(obj.MovementSpeedBonus), objectForceMemory32_52DF80(obj.BaseMovementSpeed))
	// 0051B4AB through 0051B4B9 apply (5 - stacks), then the binary32
	// constant at 0x583CE4. The slow enchantment reloads that first store.
	slowFactor := 5 - float64(obj.SlowStacks)
	speed := objectForceMul53_52DF80(speedWithBonus, slowFactor)
	obj.MovementSpeed = experienceSpill32TowardZero(objectForceMul53_52DF80(speed, float64(float32(0.2))))
	if obj.HasEnchant(ENCHANT_SLOWED) {
		obj.MovementSpeed = experienceSpill32TowardZero(float64(obj.MovementSpeed) * 0.5)
	}
}

// IntegrateObjectMotion51B810 advances the object and refreshes its collision
// bounds using the x87 arithmetic at GAME.EXE PE32 file offset 0x11B810.
func IntegrateObjectMotion51B810(obj *Object) {
	if obj == nil {
		return
	}
	obj.WorldPosition = obj.NextPosition
	drag := objectForceMemory32_52DF80(obj.LinearDrag)
	velocityX := integrateVelocityWithDrag51B815(obj.MovementForce.X, obj.HorizontalVelocity.X, drag)
	obj.HorizontalVelocity.X = experienceSpill32TowardZero(velocityX)
	velocityY := integrateVelocityWithDrag51B815(obj.MovementForce.Y, obj.HorizontalVelocity.Y, drag)
	obj.HorizontalVelocity.Y = experienceSpill32TowardZero(velocityY)
	// 0051B83D still has the full X velocity in the FPU. Y reloads
	// the binary32 velocity stored on the stack by 0051B836.
	obj.NextPosition.X = experienceSpill32TowardZero(objectForceAdd53_52DF80(velocityX, objectForceMemory32_52DF80(obj.NextPosition.X)))
	obj.NextPosition.Y = experienceSpill32TowardZero(objectForceAdd53_52DF80(float64(obj.HorizontalVelocity.Y), objectForceMemory32_52DF80(obj.NextPosition.Y)))
	obj.UpdateColliderAtCurrentPosition_4E7290()
}

func integrateVelocityWithDrag51B815(force, velocity float32, drag float64) float64 {
	accelerated := objectForceAdd53_52DF80(float64(force), objectForceMemory32_52DF80(velocity))
	return objectForceMul53_52DF80(accelerated, drag)
}

type ObjectFallRuntime51B870 struct {
	Raise        func(*Object, float32)
	Move         func(*Object, types.Pointf)
	Enqueue      func(*Object)
	LandingSound func(*Object)
}

// UpdateObjectFall51B870 updates the original fall speed and flags. A raise
// or collision callback can change the object, so later operations use the
// fields at the same points where GAME.EXE reloads them.
func UpdateObjectFall51B870(obj *Object, rt ObjectFallRuntime51B870) {
	if obj == nil {
		return
	}
	flags, elevation, speed := obj.ObjFlags, obj.Elevation, obj.VerticalSpeed
	if flags.Has(object.FlagInHole) {
		updateFallThroughHole51B88B(obj, rt)
		return
	}
	// Tests of x87 C3 treat an unordered value like zero on this path.
	if !(elevation < 0 || elevation > 0 || speed < 0 || speed > 0) {
		return
	}
	if flags.Has(object.FlagBouncy) {
		updateBouncyFall51B974(obj, rt)
		return
	}
	if flags.Has(object.FlagOnObject) {
		return
	}
	if elevation > 0 {
		if !(speed > 0) {
			obj.ObjFlags = flags | object.FlagFalling
		}
		rt.Raise(obj, nextFallElevation51B88B(obj))
		obj.VerticalSpeed = experienceSpill32TowardZero(objectForceSub53_52DF80(float64(obj.VerticalSpeed), 1))
	}
	if obj.Elevation > 0 {
		return
	}
	obj.ObjFlags &^= object.FlagFalling
	if !(obj.VerticalSpeed >= 0) && !obj.ObjClass.Has(object.ClassMissile) {
		rt.Enqueue(obj)
		if !(obj.VerticalSpeed >= -10) && obj.ObjClass.Has(object.ClassPlayer) {
			rt.LandingSound(obj)
		}
	}
	rt.Raise(obj, 0)
	obj.VerticalSpeed = 0
}

func nextFallElevation51B88B(obj *Object) float32 {
	return experienceSpill32TowardZero(objectForceAdd53_52DF80(float64(obj.Elevation), objectForceMemory32_52DF80(obj.VerticalSpeed)))
}

func updateFallThroughHole51B88B(obj *Object, rt ObjectFallRuntime51B870) {
	rt.Raise(obj, nextFallElevation51B88B(obj))
	speed := experienceSpill32TowardZero(objectForceSub53_52DF80(float64(obj.VerticalSpeed), 1))
	obj.MovementForce = types.Pointf{}
	obj.HorizontalVelocity = types.Pointf{}
	obj.VerticalSpeed = speed

	dx := objectForceSub53_52DF80(float64(obj.WorldPosition.X), objectForceMemory32_52DF80(obj.ReferencePos.X))
	dy := objectForceSub53_52DF80(float64(obj.WorldPosition.Y), objectForceMemory32_52DF80(obj.ReferencePos.Y))
	// The Y store at 0051B8C7 leaves the unrounded value for the product.
	storedY := float64(experienceSpill32TowardZero(dy))
	squaredY := objectForceMul53_52DF80(dy, storedY)
	squaredX := objectForceMul53_52DF80(dx, dx)
	distance := monsterMoveForceSqrtChop53_50D50C(objectForceAdd53_52DF80(squaredX, squaredY))
	if distance > 0 {
		storedDistance := float64(experienceSpill32TowardZero(distance))
		obj.MovementForce.X = experienceSpill32TowardZero(objectForceDiv53_52DF80(objectForceMul53_52DF80(dx, -3), storedDistance))
		obj.MovementForce.Y = experienceSpill32TowardZero(objectForceDiv53_52DF80(objectForceMul53_52DF80(storedY, -3), storedDistance))
	}
	// Tests of x87 C0 alone include unordered values.
	if !(obj.Elevation >= -50) {
		rt.Raise(obj, 90)
		obj.ObjFlags &^= object.FlagInHole
		rt.Move(obj, types.Ptf(math.Float32frombits(obj.WarpDestXBits), math.Float32frombits(obj.WarpDestYBits)))
	}
}

func updateBouncyFall51B974(obj *Object, rt ObjectFallRuntime51B870) {
	rt.Raise(obj, nextFallElevation51B88B(obj))
	if obj.Elevation >= 0 {
		obj.VerticalSpeed = experienceSpill32TowardZero(objectForceSub53_52DF80(float64(obj.VerticalSpeed), .5))
		return
	}
	rt.Raise(obj, 0)
	scale := objectForceMemory32_52DF80(math.Float32frombits(obj.BounceScaleBits))
	rebound := objectForceMul53_52DF80(-float64(obj.VerticalSpeed), scale)
	rebound = objectForceMul53_52DF80(rebound, float64(float32(.1)))
	obj.VerticalSpeed = experienceSpill32TowardZero(rebound)
	if !(rebound >= 2) {
		rt.Raise(obj, 0)
		obj.VerticalSpeed = 0
	}
}
