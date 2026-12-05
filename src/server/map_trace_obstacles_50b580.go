package server

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

type mapTraceObstaclesHooks50B580 struct {
	eachObject  func(types.Rectf, func(*Object))
	isEnemy     func(*Object, *Object) bool
	pointOnLine func(types.Pointf, types.Pointf, types.Pointf) (types.Pointf, bool)
	lineTrace   func(types.Rectf, types.Rectf) bool
}

// circleBlocksRay_50B68B follows the shared x87 circle test at PE32 file
// offsets 0x10B68B and 0x13732B. C0 or C3 marks an intersection, including
// points on the boundary and unordered comparisons.
func circleBlocksRay_50B68B(projected, center types.Pointf, radiusSquared float32) bool {
	deltaX := experienceAdd53TowardZero(float64(projected.X), -float64(center.X))
	deltaY := experienceAdd53TowardZero(float64(projected.Y), -float64(center.Y))
	distanceSquared := experienceAdd53TowardZero(
		experienceMul53TowardZero(deltaY, deltaY),
		experienceMul53TowardZero(deltaX, deltaX),
	)
	return !(distanceSquared > float64(radiusSquared))
}

// mapTraceObstacles_50B580 follows GAME.EXE at PE32 file offsets 0x10B580
// and 0x10B600. The rectangle iterator keeps visiting objects after its
// callback clears the global result. Later callbacks leave the result alone.
func mapTraceObstacles_50B580(source *Object, rayStart, rayEnd types.Pointf, hooks mapTraceObstaclesHooks50B580) bool {
	ray := types.Rectf{Min: rayStart, Max: rayEnd}
	pathClear := true // Native trace result at 0081AE80, initialized at PE32 file offset 0x10B5E1.
	// Search bounds are canonical; 0050B580/0050B600 retain the ray and
	// box edges as directed endpoint pairs for the intersection helper.
	hooks.eachObject(types.RectFromPointsf(rayStart, rayEnd), func(candidate *Object) {
		if !pathClear || source == candidate {
			return
		}
		class := candidate.Class()
		if class.HasAny(object.MaskUnits) {
			if hooks.isEnemy(source, candidate) {
				return
			}
		} else if !class.HasAny(object.ClassImmobile | object.ClassObstacle) {
			return
		}
		if candidate.Flags().HasAny(object.FlagNoCollide|object.FlagAllowOverlap) || candidate.Class().Has(object.ClassDoor) {
			return
		}

		candidateCenter := candidate.Pos()
		shape := &candidate.Shape
		switch shape.Kind {
		case ShapeKindCircle:
			nearestRayPoint, ok := hooks.pointOnLine(rayStart, rayEnd, candidate.WorldPosition)
			if !ok {
				return
			}
			if circleBlocksRay_50B68B(nearestRayPoint, candidateCenter, shape.Circle.RadiusSquared) {
				pathClear = false
			}
		case ShapeKindBox:
			edges := [...]types.Rectf{
				{
					Min: candidateCenter.Add(types.Ptf(shape.Box.NorthX, shape.Box.NorthY)),
					Max: candidateCenter.Add(types.Ptf(shape.Box.WestX, shape.Box.WestY)),
				},
				{
					Min: candidateCenter.Add(types.Ptf(shape.Box.NorthX, shape.Box.NorthY)),
					Max: candidateCenter.Add(types.Ptf(shape.Box.EastX, shape.Box.EastY)),
				},
				{
					Min: candidateCenter.Add(types.Ptf(shape.Box.SouthX, shape.Box.SouthY)),
					Max: candidateCenter.Add(types.Ptf(shape.Box.EastX, shape.Box.EastY)),
				},
				{
					Min: candidateCenter.Add(types.Ptf(shape.Box.SouthX, shape.Box.SouthY)),
					Max: candidateCenter.Add(types.Ptf(shape.Box.WestX, shape.Box.WestY)),
				},
			}
			for _, edge := range edges {
				if hooks.lineTrace(ray, edge) {
					pathClear = false
					break
				}
			}
		}
	})
	return pathClear
}

func (s *Server) MapTraceObstacles(source *Object, rayStart, rayEnd types.Pointf) bool {
	return mapTraceObstacles_50B580(source, rayStart, rayEnd, mapTraceObstaclesHooks50B580{
		eachObject: func(bounds types.Rectf, visit func(*Object)) {
			s.Map.EachObjInRect(bounds, func(candidate *Object) bool {
				visit(candidate)
				return true
			})
		},
		isEnemy:     s.IsEnemyTo,
		pointOnLine: PointOnTheLine,
		lineTrace:   TraceIntersectsEdge_427980,
	})
}
