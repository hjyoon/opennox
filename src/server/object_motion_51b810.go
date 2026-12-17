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
	add := pointOnLineAddChop53_57C8A0
	mul := pointOnLineMulChop53_57C8A0
	spill := pointOnLineSpill57C8A0

	obj.WorldPosition = obj.NextPosition
	drag := float64(obj.LinearDrag)
	velocityX := mul(add(float64(obj.MovementForce.X), float64(obj.HorizontalVelocity.X)), drag)
	velocityY := mul(add(float64(obj.MovementForce.Y), float64(obj.HorizontalVelocity.Y)), drag)
	obj.HorizontalVelocity = types.Ptf(spill(velocityX), spill(velocityY))
	// 0051B83D still has the full X velocity in the FPU. Y reloads
	// the binary32 velocity stored on the stack by 0051B836.
	obj.NextPosition.X = spill(add(velocityX, float64(obj.NextPosition.X)))
	obj.NextPosition.Y = spill(add(float64(obj.HorizontalVelocity.Y), float64(obj.NextPosition.Y)))
	obj.UpdateColliderAtCurrentPosition_4E7290()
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
	add := pointOnLineAddChop53_57C8A0
	mul := pointOnLineMulChop53_57C8A0
	div := pointOnLineDivChop53_57C8A0
	spill := pointOnLineSpill57C8A0

	flags, z := obj.ObjFlags, obj.Elevation
	if flags.Has(object.FlagInHole) {
		rt.Raise(obj, spill(add(float64(z), float64(obj.VerticalSpeed))))
		vel := spill(add(float64(obj.VerticalSpeed), -1))
		obj.MovementForce = types.Pointf{}
		obj.HorizontalVelocity = types.Pointf{}
		obj.VerticalSpeed = vel

		dx := add(float64(obj.WorldPosition.X), -float64(obj.ReferencePos.X))
		dy := add(float64(obj.WorldPosition.Y), -float64(obj.ReferencePos.Y))
		storedY := float64(spill(dy))
		dist := monsterMoveForceSqrtChop53_50D50C(add(mul(dy, storedY), mul(dx, dx)))
		if dist > 0 {
			storedDist := float64(spill(dist))
			obj.MovementForce.X = spill(div(mul(dx, -3), storedDist))
			obj.MovementForce.Y = spill(div(mul(storedY, -3), storedDist))
		}
		// Tests of x87 C0 alone include unordered values.
		if !(obj.Elevation >= -50) {
			rt.Raise(obj, 90)
			obj.ObjFlags &^= object.FlagInHole
			rt.Move(obj, types.Ptf(math.Float32frombits(obj.WarpDestXBits), math.Float32frombits(obj.WarpDestYBits)))
		}
		return
	}

	vz := obj.VerticalSpeed
	// Tests of x87 C3 treat an unordered value like zero on this path.
	if !(z < 0 || z > 0 || vz < 0 || vz > 0) {
		return
	}
	if flags.Has(object.FlagBouncy) {
		rt.Raise(obj, spill(add(float64(z), float64(vz))))
		if obj.Elevation >= 0 {
			obj.VerticalSpeed = spill(add(float64(obj.VerticalSpeed), -.5))
			return
		}
		rt.Raise(obj, 0)
		rebound := mul(mul(-float64(obj.VerticalSpeed), float64(math.Float32frombits(obj.BounceScaleBits))), float64(float32(.1)))
		obj.VerticalSpeed = spill(rebound)
		if !(rebound >= 2) {
			rt.Raise(obj, 0)
			obj.VerticalSpeed = 0
		}
		return
	}
	if flags.Has(object.FlagOnObject) {
		return
	}
	if z > 0 {
		if !(vz > 0) {
			obj.ObjFlags = flags | object.FlagFalling
		}
		rt.Raise(obj, spill(add(float64(z), float64(vz))))
		obj.VerticalSpeed = spill(add(float64(obj.VerticalSpeed), -1))
	}
	if obj.Elevation > 0 {
		return
	}
	vz = obj.VerticalSpeed
	obj.ObjFlags &^= object.FlagFalling
	if !(vz >= 0) && !obj.ObjClass.Has(object.ClassMissile) {
		rt.Enqueue(obj)
		if !(obj.VerticalSpeed >= -10) && obj.ObjClass.Has(object.ClassPlayer) {
			rt.LandingSound(obj)
		}
	}
	rt.Raise(obj, 0)
	obj.VerticalSpeed = 0
}
