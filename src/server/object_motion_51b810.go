package server

import (
	"math"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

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
