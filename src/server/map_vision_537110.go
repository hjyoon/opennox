package server

import (
	"image"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/legacycrt"
)

const doorSightUsesMidpoint_537130 = object.SubClass(0x4)

// MapTraceVision uses the directed ray and the rectangular object query from
// GAME.EXE 00537110, PE32 file offset 0x137110.
func (s *Server) MapTraceVision(observer, target *Object) bool {
	start := observer.Pos()
	end := target.Pos()
	if target.Class().Has(object.ClassDoor) && target.SubClass().Has(doorSightUsesMidpoint_537130) {
		direction := target.UpdateDataDoor().CurrentDirection
		end = openDoorSightEndpoint_537136(end, DoorSize(byte(direction)))
	}

	// 00537110 sorts the object search bounds and keeps the ray directed.
	bounds := types.RectFromPointsf(start, end)
	ray := types.Rectf{Min: start, Max: end}
	clear := true
	s.Map.VisitObjectsInRect_517C10(&bounds, func(candidate *Object) {
		// 00537230 checks each qualifying candidate, including after a hit.
		if objectBlocksSight_537230(observer, target, candidate, ray) {
			clear = false
		}
	})
	return clear && s.MapTraceRayThroughNearbyWindows_5374B0(start, end)
}

func objectBlocksSight_537230(observer, target, candidate *Object, ray types.Rectf) bool {
	if candidate == observer || candidate == target || !candidate.Flags().Has(object.FlagShadow) {
		return false
	}
	if candidate.Class().Has(object.ClassDoor) {
		if candidate.SubClass().Has(doorSightUsesMidpoint_537130) {
			return false
		}
		direction := candidate.UpdateDataDoor().CurrentDirection
		edge := closedDoorSightEdge_537279(candidate.Pos(), DoorSize(byte(direction)))
		return TraceIntersectsEdge_427980(ray, edge)
	}

	switch candidate.Shape.Kind {
	case ShapeKindCircle:
		center := candidate.Pos()
		nearestPoint, ok := PointOnTheLine(ray.Min, ray.Max, center)
		return ok && circleBlocksRay_50B68B(nearestPoint, center, candidate.Shape.Circle.RadiusSquared)
	case ShapeKindBox:
		for _, edge := range candidate.Shape.Box.traceEdges_50B6CE(candidate.Pos()) {
			if TraceIntersectsEdge_427980(ray, edge) {
				return true
			}
		}
	}
	return false
}

// openDoorSightEndpoint_537136 halves the signed direction DWORDs before
// adding them to the target position. GAME.EXE PE32 file offset 0x137136.
func openDoorSightEndpoint_537136(target types.Pointf, direction image.Point) types.Pointf {
	return offsetSightPoint_53736F(target, float64(direction.X/2), float64(direction.Y/2))
}

// closedDoorSightEdge_537279 reloads the spilled start coordinates before
// adding the full door vector and the endpoint padding. GAME.EXE PE32 file
// offset 0x137279.
func closedDoorSightEdge_537279(position types.Pointf, direction image.Point) types.Rectf {
	const padding_583D54 = 0.125 // GAME.EXE PE32 file offset 0x183D54.
	dx, dy := float64(direction.X), float64(direction.Y)
	paddingX, paddingY := dx*padding_583D54, dy*padding_583D54
	start := offsetSightPoint_53736F(position, -paddingX, -paddingY)
	endX := legacycrt.Add53TowardZero(dx, float64(start.X))
	endY := legacycrt.Add53TowardZero(dy, float64(start.Y))
	end := types.Ptf(
		legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(endX, paddingX)),
		legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(endY, paddingY)),
	)
	return types.Rectf{Min: start, Max: end}
}

// offsetSightPoint_53736F adds the corner offsets and spills each resulting
// coordinate as binary32. GAME.EXE PE32 file offset 0x13736F.
func offsetSightPoint_53736F(position types.Pointf, offsetX, offsetY float64) types.Pointf {
	return types.Ptf(
		legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(offsetX, float64(position.X))),
		legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(offsetY, float64(position.Y))),
	)
}
