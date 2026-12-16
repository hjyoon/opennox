package server

import (
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/legacycrt"
)

func storedTraceDelta_427AA3(end, start float32) float64 {
	delta := legacycrt.Add53TowardZero(float64(end), -float64(start))
	return float64(legacycrt.Float32TowardZero(delta))
}

// TraceIntersectsEdge_427980 uses the directed endpoints and separate search
// bounds at GAME.EXE 00427980.
func TraceIntersectsEdge_427980(segment, edge types.Rectf) bool {
	segmentMinX, segmentMaxX := projectionBounds(segment.Min.X, segment.Max.X)
	segmentMinY, segmentMaxY := projectionBounds(segment.Min.Y, segment.Max.Y)
	edgeMinX, edgeMaxX := projectionBounds(edge.Min.X, edge.Max.X)
	edgeMinY, edgeMaxY := projectionBounds(edge.Min.Y, edge.Max.Y)
	// 00427A35 and 00427A63 reject a less-than or unordered comparison.
	if !(segmentMaxX >= edgeMinX) || segmentMinX > edgeMaxX ||
		!(segmentMaxY >= edgeMinY) || segmentMinY > edgeMaxY {
		return false
	}
	// The horizontal shortcut tests x87 C3, which also covers unordered Y.
	if !(segment.Min.Y < segment.Max.Y || segment.Min.Y > segment.Max.Y) &&
		!(edge.Min.Y < edge.Max.Y || edge.Min.Y > edge.Max.Y) {
		return true
	}

	segmentDX := storedTraceDelta_427AA3(segment.Max.X, segment.Min.X)
	segmentDY := storedTraceDelta_427AA3(segment.Max.Y, segment.Min.Y)
	edgeDX := storedTraceDelta_427AA3(edge.Max.X, edge.Min.X)
	edgeDY := storedTraceDelta_427AA3(edge.Max.Y, edge.Min.Y)
	startDeltaX := storedTraceDelta_427AA3(edge.Min.X, segment.Min.X)
	startDeltaY := legacycrt.Add53TowardZero(float64(edge.Min.Y), -float64(segment.Min.Y))
	storedStartDeltaY := legacycrt.Float32TowardZero(startDeltaY)
	// After FSTS at 00427AE1, the first numerator uses the retained Y delta.
	edgeNumerator := legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(
		legacycrt.Mul53TowardZero(startDeltaY, segmentDX), -startDeltaX*segmentDY))
	determinant := legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(
		edgeDX*segmentDY, -edgeDY*segmentDX))
	determinantMagnitude := fabs(determinant)
	if !(determinantMagnitude > 0) {
		return false
	}
	inside := func(numerator float32) bool {
		return !(numerator < 0 && determinant > 0 || numerator > 0 && determinant < 0) &&
			determinantMagnitude >= fabs(numerator)
	}
	if edgeNumerator == 0 || !inside(edgeNumerator) {
		return false
	}
	// 00427BD1 reloads the binary32 Y delta for the second numerator.
	segmentNumerator := legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(
		float64(storedStartDeltaY)*edgeDX, -startDeltaX*edgeDY))
	return inside(segmentNumerator)
}
