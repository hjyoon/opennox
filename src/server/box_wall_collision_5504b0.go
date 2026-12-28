package server

import (
	"image"
	"math"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	boxWallGridScale5504B0          = float32(0.043478262)
	boxWallGridStep5504B0           = float32(23.0)
	boxWallSqrtHalf5504B0           = float32(0.70710677)
	boxWallHalfStep5504B0           = float32(16.263456)
	boxWallSpring5504B0             = float32(100.0)
	boxWallDefinitionsOffset_5CE6A8 = 0x5CE6A8 - 0x587000
	boxWallDefinitionStride         = 0x18
)

// Both wall segments use the rotated coordinates set up by GAME.EXE 005505B3.
type boxWallSegmentDefinition struct {
	enabled           byte    // PE32 +0x00.
	excludedQuadrants byte    // PE32 +0x01.
	_                 [2]byte // PE32 +0x02, padding.
	startOffset       float32 // PE32 +0x04, added along the segment's axis.
	length            float32 // PE32 +0x08.
}

type boxWallDefinition struct {
	vertical   boxWallSegmentDefinition // PE32 +0x00, used by 00550A10.
	horizontal boxWallSegmentDefinition // PE32 +0x0C, used by 00550760.
}

var (
	_ [boxWallDefinitionStride]byte = [unsafe.Sizeof(boxWallDefinition{})]byte{}
	_ [0x0C]byte                    = [unsafe.Offsetof(boxWallDefinition{}.horizontal)]byte{}
)

// GAME.EXE 005505F1 uses the wall direction as the 24-byte table index.
func boxWallDefinition_5CE6A8(direction byte) *boxWallDefinition {
	return memmap.PtrT[boxWallDefinition](0x587000, boxWallDefinitionsOffset_5CE6A8+uintptr(direction)*boxWallDefinitionStride)
}

type boxWallBounds5504B0 struct {
	minX float32
	minY float32
	maxX float32
	maxY float32
}

type boxWallCollisionHooks5504B0 struct {
	spring       func() float32
	wallType     func(image.Point, byte) int8
	addCollision func(*Object, types.Pointf)
	openSecret   func(image.Point, *Object)
}

func boxWallRound5504B0(value float32) int {
	return int(X87TruncateSignedDWORD419A70(value))
}

func boxWallGrid5504B0(value float32) int32 {
	return int32(boxWallRound5504B0(experienceSpill32TowardZero(
		objectForceMul53_52DF80(float64(value), float64(boxWallGridScale5504B0)))))
}

func classifyBoxWallQuadrant_550CB0(point, wall types.Pointf) byte {
	x := experienceSpill32TowardZero(objectForceSub53_52DF80(float64(point.X), objectForceMemory32_52DF80(wall.X)))
	y := objectForceSub53_52DF80(float64(point.Y), objectForceMemory32_52DF80(wall.Y))
	// Original C0/ZF tests send unordered comparisons down the <= arms.
	if !(x > boxWallHalfStep5504B0) {
		if !(y > 0) {
			return 1
		}
		return 8
	}
	if !(y > 0) {
		return 2
	}
	return 4
}

// applyBoxWallContactResponse retains the wide spring/damping result until its
// component stores. The first wall rotates it before both equal stores;
// the second rotates the unspilled result separately for X and Y.
func applyBoxWallContactResponse(obj *Object, velocity, penetration, spring, overlap float32, first bool, coefficient func() float32, addCollision func(*Object, types.Pointf)) {
	mul, add, sub := objectForceMul53_52DF80, objectForceAdd53_52DF80, objectForceSub53_52DF80
	spill := experienceSpill32TowardZero
	k := float64(boxWallSqrtHalf5504B0)
	force := mul(mul(collisionSqrt53_5488B0(mul(mul(float64(obj.Mass), objectForceMemory32_52DF80(coefficient())), 4)), -float64(velocity)), .5)
	force = mul(add(force, float64(spring)), float64(overlap))
	var impulse types.Pointf
	normal := types.Ptf(-boxWallSqrtHalf5504B0, boxWallSqrtHalf5504B0)
	if first {
		value := spill(mul(force, k))
		impulse = types.Ptf(value, value)
		normal.X = boxWallSqrtHalf5504B0
	} else {
		impulse = types.Ptf(spill(mul(force, -k)), spill(mul(force, k)))
	}
	if !(penetration >= 0) {
		normal.X, normal.Y = -normal.X, -normal.Y
	}
	vn := add(mul(float64(normal.X), float64(obj.HorizontalVelocity.X)), mul(float64(normal.Y), float64(obj.HorizontalVelocity.Y)))
	if !(vn >= 0) {
		obj.HorizontalVelocity.X = spill(sub(float64(obj.HorizontalVelocity.X), mul(vn, float64(normal.X))))
		obj.HorizontalVelocity.Y = spill(sub(float64(obj.HorizontalVelocity.Y), mul(vn, float64(normal.Y))))
	}
	tangent := types.Ptf(-normal.Y, normal.X)
	vt := spill(add(mul(float64(tangent.X), float64(obj.HorizontalVelocity.X)), mul(float64(tangent.Y), float64(obj.HorizontalVelocity.Y))))
	frictionX := mul(mul(mul(float64(obj.Mass), float64(vt)), float64(tangent.X)), float64(float32(.7)))
	impulse.X = spill(sub(float64(impulse.X), frictionX))
	frictionY := mul(mul(mul(float64(obj.Mass), float64(vt)), float64(tangent.Y)), float64(float32(.7)))
	impulse.Y = spill(sub(float64(impulse.Y), frictionY))
	obj.ApplyExternalForce_548600(impulse)
	addCollision(obj, impulse)
}

func resolveBoxHorizontalWallContact_550760(obj *Object, current, previous *types.Pointf, bounds *boxWallBounds5504B0, line types.Pointf, length float32, coefficient func() float32, addCollision func(*Object, types.Pointf)) bool {
	add, sub, mul, div := objectForceAdd53_52DF80, objectForceSub53_52DF80, objectForceMul53_52DF80, objectForceDiv53_52DF80
	spill, memory := experienceSpill32TowardZero, objectForceMemory32_52DF80
	end := add(float64(length), memory(line.X))
	low := line.X
	if bounds.minX > line.X {
		low = bounds.minX
	}
	high := spill(end)
	if float64(bounds.maxX) < end || math.IsNaN(float64(bounds.maxX)) || math.IsNaN(end) {
		high = bounds.maxX
	}
	if float64(low) > end || !(high >= line.X) {
		return false
	}

	delta := sub(float64(current.Y), memory(line.Y))
	previousWide := sub(float64(previous.Y), memory(line.Y))
	previousDelta := spill(previousWide)
	if !(mul(previousWide, delta) >= 0) {
		if previousDelta >= 0 {
			current.Y = spill(add(float64(line.Y), 2))
		} else {
			current.Y = spill(sub(float64(line.Y), 2))
		}
		obj.NextPosition.X = spill(mul(sub(float64(current.X), memory(current.Y)), float64(boxWallSqrtHalf5504B0)))
		obj.NextPosition.Y = spill(mul(add(float64(current.X), memory(current.Y)), float64(boxWallSqrtHalf5504B0)))
		bounds.minY = spill(sub(float64(current.Y), mul(float64(obj.Shape.Box.Height), .5)))
		bounds.maxY = spill(add(mul(float64(obj.Shape.Box.Height), .5), memory(current.Y)))
		delta = sub(float64(current.Y), memory(line.Y))
	}
	if bounds.minY > line.Y || !(bounds.maxY >= line.Y) {
		return false
	}

	overlap := spill(div(sub(float64(high), memory(low)), sub(float64(bounds.maxX), memory(bounds.minX))))
	velocity := spill(mul(sub(float64(obj.HorizontalVelocity.Y), memory(obj.HorizontalVelocity.X)), float64(boxWallSqrtHalf5504B0)))
	var penetration float32
	if delta >= 0 {
		penetration = spill(sub(float64(line.Y), memory(bounds.minY)))
	} else {
		penetration = spill(sub(float64(bounds.maxY), memory(line.Y)))
	}
	spring := mul(float64(coefficient()), float64(penetration))
	if !(delta >= 0) {
		spring = -spring
	}
	applyBoxWallContactResponse(obj, velocity, penetration, spill(spring), overlap, false, coefficient, addCollision)
	return true
}

func resolveBoxVerticalWallContact_550A10(obj *Object, current, previous *types.Pointf, bounds *boxWallBounds5504B0, line types.Pointf, length float32, coefficient func() float32, addCollision func(*Object, types.Pointf)) bool {
	add, sub, mul, div := objectForceAdd53_52DF80, objectForceSub53_52DF80, objectForceMul53_52DF80, objectForceDiv53_52DF80
	spill, memory := experienceSpill32TowardZero, objectForceMemory32_52DF80
	end := add(float64(length), memory(line.Y))
	low := line.Y
	if line.Y < bounds.minY || math.IsNaN(float64(line.Y)) || math.IsNaN(float64(bounds.minY)) {
		low = bounds.minY
	}
	high := spill(end)
	if float64(bounds.maxY) < end || math.IsNaN(float64(bounds.maxY)) || math.IsNaN(end) {
		high = bounds.maxY
	}
	if float64(low) > end || !(high >= line.Y) {
		return false
	}

	delta := sub(float64(current.X), memory(line.X))
	previousWide := sub(float64(previous.X), memory(line.X))
	previousDelta := spill(previousWide)
	if !(mul(previousWide, delta) >= 0) {
		if previousDelta >= 0 {
			current.X = spill(add(float64(line.X), 2))
		} else {
			current.X = spill(sub(float64(line.X), 2))
		}
		obj.NextPosition.X = spill(mul(sub(float64(current.X), memory(current.Y)), float64(boxWallSqrtHalf5504B0)))
		obj.NextPosition.Y = spill(mul(add(float64(current.Y), memory(current.X)), float64(boxWallSqrtHalf5504B0)))
		bounds.minX = spill(sub(float64(current.X), mul(float64(obj.Shape.Box.Width), .5)))
		bounds.maxX = spill(add(mul(float64(obj.Shape.Box.Width), .5), memory(current.X)))
		delta = sub(float64(current.X), memory(line.X))
	}
	if bounds.minX > line.X || !(bounds.maxX >= line.X) {
		return false
	}

	overlap := spill(div(sub(float64(high), memory(low)), sub(float64(bounds.maxY), memory(bounds.minY))))
	velocity := spill(mul(add(float64(obj.HorizontalVelocity.X), memory(obj.HorizontalVelocity.Y)), float64(boxWallSqrtHalf5504B0)))
	var penetration float32
	if delta >= 0 {
		penetration = spill(sub(float64(line.X), memory(bounds.minX)))
	} else {
		penetration = spill(sub(float64(bounds.maxX), memory(line.X)))
	}
	spring := mul(float64(coefficient()), float64(penetration))
	if !(delta >= 0) {
		spring = -spring
	}
	applyBoxWallContactResponse(obj, velocity, penetration, spill(spring), overlap, true, coefficient, addCollision)
	return true
}

func boxWallCollisionAt550580(grid image.Point, obj *Object, hooks boxWallCollisionHooks5504B0) bool {
	wallType := hooks.wallType(grid, 0x40)
	if wallType == -1 {
		return false
	}
	add, sub, mul := objectForceAdd53_52DF80, objectForceSub53_52DF80, objectForceMul53_52DF80
	spill, memory := experienceSpill32TowardZero, objectForceMemory32_52DF80
	k := float64(boxWallSqrtHalf5504B0)
	// The original multiplies signed DWORD grid coordinates by 23 before FILD.
	wallX := float64(int32(grid.X) * int32(boxWallGridStep5504B0))
	wallY := float64(int32(grid.Y) * int32(boxWallGridStep5504B0))
	current := types.Ptf(
		spill(mul(add(float64(obj.NextPosition.Y), memory(obj.NextPosition.X)), k)),
		spill(mul(sub(float64(obj.NextPosition.Y), memory(obj.NextPosition.X)), k)),
	)
	previous := types.Ptf(
		spill(mul(add(float64(obj.PreviousPosition.Y), memory(obj.PreviousPosition.X)), k)),
		spill(mul(sub(float64(obj.PreviousPosition.Y), memory(obj.PreviousPosition.X)), k)),
	)
	halfW := mul(float64(obj.Shape.Box.Width), .5)
	halfH := spill(mul(float64(obj.Shape.Box.Height), .5))
	bounds := boxWallBounds5504B0{
		minX: spill(sub(float64(current.X), halfW)),
		minY: spill(sub(float64(current.Y), memory(halfH))),
		maxX: spill(add(halfW, memory(current.X))),
		maxY: spill(add(float64(halfH), memory(current.Y))),
	}
	wall := types.Ptf(spill(mul(add(wallY, wallX), k)), spill(mul(sub(wallY, wallX), k)))
	quadrant := classifyBoxWallQuadrant_550CB0(current, wall)
	collided := false
	definition := boxWallDefinition_5CE6A8(byte(wallType))
	if definition.vertical.enabled != 0 && quadrant&definition.vertical.excludedQuadrants == 0 {
		line := types.Ptf(
			spill(add(float64(wall.X), float64(boxWallHalfStep5504B0))),
			spill(add(sub(float64(wall.Y), float64(boxWallHalfStep5504B0)), memory(definition.vertical.startOffset))),
		)
		if resolveBoxVerticalWallContact_550A10(obj, &current, &previous, &bounds, line, definition.vertical.length, hooks.spring, hooks.addCollision) {
			collided = true
		}
	}
	// 005506F6 reads the horizontal segment after any vertical collision callbacks.
	if definition.horizontal.enabled != 0 && quadrant&definition.horizontal.excludedQuadrants == 0 {
		line := types.Ptf(spill(add(float64(wall.X), memory(definition.horizontal.startOffset))), wall.Y)
		if resolveBoxHorizontalWallContact_550760(obj, &current, &previous, &bounds, line, definition.horizontal.length, hooks.spring, hooks.addCollision) {
			collided = true
		}
	}
	return collided
}

// boxWallCollision5504B0 restores GAME.EXE 005504B0 and its box/wall
// narrow-phase routines without indexing Object through PE32 float slots.
func boxWallCollision5504B0(obj *Object, hooks boxWallCollisionHooks5504B0) {
	if obj == nil || obj.ObjClass&0x00400000 != 0 {
		return
	}
	minX := boxWallGrid5504B0(obj.CollisionBoundsMin.X)
	minY := boxWallGrid5504B0(obj.CollisionBoundsMin.Y)
	maxX := boxWallGrid5504B0(obj.CollisionBoundsMax.X)
	maxY := boxWallGrid5504B0(obj.CollisionBoundsMax.Y)
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			grid := image.Pt(int(x), int(y))
			if boxWallCollisionAt550580(grid, obj, hooks) {
				hooks.openSecret(grid, obj)
			}
		}
	}
}

// BoxWallCollision5504B0 binds the restored box/wall collision to the live
// server wall lookup and the legacy collision queue callbacks.
func (s *Server) BoxWallCollision5504B0(obj *Object, spring func() float32, addCollision func(*Object, types.Pointf), openSecret func(image.Point, *Object)) {
	boxWallCollision5504B0(obj, boxWallCollisionHooks5504B0{
		spring:       spring,
		wallType:     s.WallDirectionAt_57B500,
		addCollision: addCollision,
		openSecret:   openSecret,
	})
}
