package server

import "github.com/opennox/libs/types"

// PlayerCursorHeight54AFB0 is the elevation sum compared at GAME.EXE 0054B299.
func PlayerCursorHeight54AFB0(candidate *Object) float64 {
	return objectForceAdd53_52DF80(float64(candidate.Elevation), objectForceMemory32_52DF80(candidate.WorldPosition.Y))
}

// PlayerCursorGeometry54AFB0 tests the projected shape used by the server's
// cursor picker. All native field stores keep the original binary32 spills.
func PlayerCursorGeometry54AFB0(candidate *Object, cursorWorld *types.Pointf, truncateRadiusSquared func(float32) int32) bool {
	add, sub, mul := objectForceAdd53_52DF80, objectForceSub53_52DF80, objectForceMul53_52DF80
	spill, memory := experienceSpill32TowardZero, objectForceMemory32_52DF80
	projectedY := spill(sub(float64(candidate.WorldPosition.Y), memory(candidate.Elevation)))
	switch candidate.Shape.Kind {
	case ShapeKindCircle:
		radius := candidate.Shape.Circle.Radius
		radiusSquared := truncateRadiusSquared(spill(mul(float64(radius), memory(radius))))
		if cursorWorld.Y > projectedY || cursorWorld.Y < projectedY {
			deltaX, deltaY := sub(float64(cursorWorld.X), memory(candidate.WorldPosition.X)), sub(float64(cursorWorld.Y), memory(projectedY))
			return !(float64(radiusSquared) <= add(mul(deltaY, deltaY), mul(deltaX, deltaX)))
		}
		return cursorWorld.X > spill(sub(float64(candidate.WorldPosition.X), memory(radius))) &&
			cursorWorld.X < spill(add(float64(radius), memory(candidate.WorldPosition.X)))
	case ShapeKindBox:
		shapeCenter := types.Ptf(candidate.WorldPosition.X, projectedY)
		if MapPointInBox57B850(&shapeCenter, &candidate.Shape, cursorWorld) {
			return true
		}
		box := &candidate.Shape.Box
		return add(float64(box.WestX), memory(candidate.WorldPosition.X)) < float64(cursorWorld.X) && cursorWorld.X < candidate.WorldPosition.X &&
			add(float64(projectedY), memory(box.WestY)) < float64(cursorWorld.Y) && add(float64(projectedY), memory(box.WestY)) > float64(cursorWorld.Y) ||
			cursorWorld.X >= candidate.WorldPosition.X && add(float64(box.EastX), memory(candidate.WorldPosition.X)) > float64(cursorWorld.X) &&
				add(float64(projectedY), memory(box.EastY)) < float64(cursorWorld.Y) && add(float64(projectedY), memory(box.EastY)) > float64(cursorWorld.Y)
	}
	return false
}
