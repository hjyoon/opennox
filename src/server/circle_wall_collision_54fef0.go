package server

import (
	"image"
	"math"

	"github.com/opennox/libs/types"
)

// CircleWallDefinition54FFC0 holds the decoded fields of a 24-byte PE32 wall definition.
type CircleWallDefinition54FFC0 struct {
	PositiveSlopePresent   byte    // PE32 +0x00. Read at 00550068.
	NegativeSlopePresent   byte    // PE32 +0x0C. Read at 00550169.
	PositiveSlopeMinOffset float32 // PE32 +0x04. Lower X offset from the tile origin.
	PositiveSlopeMaxOffset float32 // PE32 +0x08. Upper X offset from the tile origin.
	NegativeSlopeMinOffset float32 // PE32 +0x10. Lower X offset from the tile origin.
	NegativeSlopeMaxOffset float32 // PE32 +0x14. Upper X offset from the tile origin.
}

type CircleWallRuntime54FEF0 struct {
	Spring       func() float32
	WallType     func(image.Point, byte) int8
	Definition   func(byte) CircleWallDefinition54FFC0
	EdgeMask     func(byte) byte
	WallObject   func(image.Point) *Wall
	IsGameBall   func(*Object) bool
	AddCollision func(*Object, types.Pointf)
	OpenSecret   func(image.Point, *Object)
}

// NearestPointOnWallDiagonal_550280_5502F0 projects onto the positive diagonal at 00550280 or the negative diagonal at 005502F0.
func NearestPointOnWallDiagonal_550280_5502F0(negativeSlope bool, tileOrigin types.Pointf, minOffset, maxOffset float32, clampMin, clampMax int32, circleCenter types.Pointf, outNearest *types.Pointf) bool {
	add, sub, mul := objectForceAdd53_52DF80, objectForceSub53_52DF80, objectForceMul53_52DF80
	spill, memory := experienceSpill32TowardZero, objectForceMemory32_52DF80
	projectionScale := float64(math.Float32frombits(0x3f350481))
	centerOffsetY := sub(float64(circleCenter.Y), memory(tileOrigin.Y))
	var projectedOffsetX float64
	if negativeSlope {
		centerOffsetX := sub(memory(circleCenter.X), add(float64(tileOrigin.X), 23))
		projectedOffsetX = sub(23, mul(sub(mul(centerOffsetY, projectionScale), mul(centerOffsetX, projectionScale)), projectionScale))
	} else {
		centerOffsetX := sub(float64(circleCenter.X), memory(tileOrigin.X))
		projectedOffsetX = mul(mul(add(centerOffsetX, centerOffsetY), projectionScale), projectionScale)
	}
	if !(projectedOffsetX >= float64(minOffset)) {
		if clampMin == 0 {
			return false
		}
		projectedOffsetX = float64(minOffset)
	}
	if projectedOffsetX > float64(maxOffset) {
		if clampMax == 0 {
			return false
		}
		projectedOffsetX = float64(maxOffset)
	}
	outNearest.X = spill(add(projectedOffsetX, memory(tileOrigin.X)))
	if negativeSlope {
		outNearest.Y = spill(add(sub(23, projectedOffsetX), memory(tileOrigin.Y)))
	} else {
		outNearest.Y = spill(add(projectedOffsetX, memory(tileOrigin.Y)))
	}
	return true
}

func CircleWallResponse550380(circle *Object, contact types.Pointf, runtime CircleWallRuntime54FEF0) bool {
	add, sub, mul, div := objectForceAdd53_52DF80, objectForceSub53_52DF80, objectForceMul53_52DF80, objectForceDiv53_52DF80
	spill, memory := experienceSpill32TowardZero, objectForceMemory32_52DF80
	centerDeltaX := sub(float64(circle.NextPosition.X), memory(contact.X))
	centerDeltaYWide := sub(float64(circle.NextPosition.Y), memory(contact.Y))
	centerDeltaY := spill(centerDeltaYWide)
	distanceWide := collisionSqrt53_5488B0(add(mul(centerDeltaYWide, memory(centerDeltaY)), mul(centerDeltaX, centerDeltaX)))
	distance := spill(distanceWide)
	if distanceWide == 0 || math.IsNaN(distanceWide) {
		distance = math.Float32frombits(0x3c23d70a)
	}
	if distance >= circle.Shape.Circle.Radius {
		return false
	}
	normalX := spill(div(centerDeltaX, memory(distance)))
	normalYWide := div(float64(centerDeltaY), memory(distance))
	normalY := spill(normalYWide)
	normal := types.Ptf(normalX, normalY)
	approachSpeedWide := add(-mul(normalYWide, memory(circle.HorizontalVelocity.Y)), -mul(float64(normalX), memory(circle.HorizontalVelocity.X)))
	approachSpeed := spill(approachSpeedWide)
	if approachSpeedWide > 0 && !runtime.IsGameBall(circle) {
		circle.HorizontalVelocity.X = spill(add(mul(float64(approachSpeed), memory(normalX)), memory(circle.HorizontalVelocity.X)))
		circle.HorizontalVelocity.Y = spill(add(mul(float64(approachSpeed), memory(normalY)), memory(circle.HorizontalVelocity.Y)))
	}
	normalForce := mul(sub(float64(circle.Shape.Circle.Radius), memory(distance)), memory(runtime.Spring()))
	circle.ApplyExternalForce_548600(types.Ptf(spill(mul(normalForce, memory(normalX))), spill(mul(normalForce, memory(normalY)))))
	runtime.AddCollision(circle, normal)
	return true
}

func CircleWallAt54FFC0(grid image.Point, circle *Object, runtime CircleWallRuntime54FEF0) bool {
	wallQueryFlags := byte(64)
	if circle.ObjFlags&0x4000 != 0 && circle.Shape.Kind == ShapeKindCircle && !(circle.Shape.Circle.Radius > 9) {
		wallQueryFlags = 0
	}
	wallDirection := byte(runtime.WallType(grid, wallQueryFlags))
	if wallDirection == 255 {
		return false
	}
	tileOrigin := types.Ptf(experienceSpill32TowardZero(float64(int32(uint32(grid.X)*23))), experienceSpill32TowardZero(float64(int32(uint32(grid.Y)*23))))
	clampMin, clampMax := int32(0), int32(0)
	collided := false
	neighbor := func(deltaX, deltaY int32) image.Point {
		return image.Pt(int(int32(grid.X)+deltaX), int(int32(grid.Y)+deltaY))
	}
	rememberWall := func() {
		if circle.ObjClass&4 != 0 && circle.UpdateData != nil {
			update := circle.UpdateDataPlayer()
			update.CollisionWall = runtime.WallObject(grid)
		}
	}
	if runtime.Definition(wallDirection).PositiveSlopePresent != 0 {
		if runtime.EdgeMask(wallDirection)&2 != 0 && runtime.WallType(neighbor(-1, -1), wallQueryFlags) == -1 {
			clampMin = 1
		}
		if runtime.EdgeMask(wallDirection)&4 != 0 && runtime.WallType(neighbor(1, 1), wallQueryFlags) == -1 {
			clampMax = 1
		}
		if wallDirection == 7 || wallDirection == 10 {
			clampMax = 1
		} else if wallDirection == 8 || wallDirection == 9 {
			clampMin = 1
		}
		definition := runtime.Definition(wallDirection)
		var nearestPoint types.Pointf
		if NearestPointOnWallDiagonal_550280_5502F0(false, tileOrigin, definition.PositiveSlopeMinOffset,
			definition.PositiveSlopeMaxOffset, clampMin, clampMax, circle.NextPosition, &nearestPoint) {
			rememberWall()
			if CircleWallResponse550380(circle, nearestPoint, runtime) {
				collided = true
			}
		}
	}
	// The negative diagonal reloads its definition after the positive diagonal response.
	// The endpoint clamp flags carry over to the negative diagonal.
	if runtime.Definition(wallDirection).NegativeSlopePresent != 0 {
		if runtime.EdgeMask(wallDirection)&8 != 0 && runtime.WallType(neighbor(-1, 1), wallQueryFlags) == -1 {
			clampMin = 1
		}
		if runtime.EdgeMask(wallDirection)&1 != 0 && runtime.WallType(neighbor(1, -1), wallQueryFlags) == -1 {
			clampMax = 1
		}
		if wallDirection == 7 || wallDirection == 8 {
			clampMin = 1
		} else if wallDirection == 9 || wallDirection == 10 {
			clampMax = 1
		}
		definition := runtime.Definition(wallDirection)
		var nearestPoint types.Pointf
		if NearestPointOnWallDiagonal_550280_5502F0(true, tileOrigin, definition.NegativeSlopeMinOffset,
			definition.NegativeSlopeMaxOffset, clampMin, clampMax, circle.NextPosition, &nearestPoint) {
			rememberWall()
			if CircleWallResponse550380(circle, nearestPoint, runtime) {
				collided = true
			}
		}
	}
	return collided
}

func CircleWallCollision54FEF0(circle *Object, runtime CircleWallRuntime54FEF0) {
	if circle.ObjClass&0x400000 != 0 {
		return
	}
	minX, minY := boxWallGrid5504B0(circle.CollisionBoundsMin.X), boxWallGrid5504B0(circle.CollisionBoundsMin.Y)
	maxX, maxY := boxWallGrid5504B0(circle.CollisionBoundsMax.X), boxWallGrid5504B0(circle.CollisionBoundsMax.Y)
	for y := int64(minY); y <= int64(maxY); y++ {
		for x := int64(minX); x <= int64(maxX); x++ {
			grid := image.Pt(int(x), int(y))
			if CircleWallAt54FFC0(grid, circle, runtime) {
				runtime.OpenSecret(grid, circle)
			}
		}
	}
}
