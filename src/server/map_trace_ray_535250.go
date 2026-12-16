package server

import (
	"image"
	"math"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/types"
)

// MapTraceRayAt walks original wall-cell spans and reports the first obstruction.
// GAME.EXE 00535250, PE32 offset 0x135250.
func (s *Server) MapTraceRayAt(start, end types.Pointf, outPos *types.Pointf, outGrid *image.Point, flags MapTraceFlags) bool {
	startCell := image.Pt(mapTraceEndpointCell_535262(start.X), mapTraceEndpointCell_535262(start.Y))
	endCell := image.Pt(mapTraceEndpointCell_535262(end.X), mapTraceEndpointCell_535262(end.Y))
	if startCell.X < 0 || startCell.X >= WallGridSize || startCell.Y < 0 || startCell.Y >= WallGridSize {
		return false
	}
	traceCell := func(cell image.Point) bool {
		var intersections [2]types.Pointf
		if s.traceWallCell_57C9A0(cell, start, end, &intersections, flags) == 0 {
			return false
		}
		if outPos != nil {
			*outPos = intersections[0]
		}
		if outGrid != nil {
			*outGrid = cell
		}
		return true
	}
	if startCell.X == endCell.X {
		step := int64(1)
		if !(end.Y >= start.Y) {
			step = -1
		}
		for row := int64(startCell.Y); row*step <= int64(endCell.Y)*step; row += step {
			if traceCell(image.Pt(startCell.X, int(row))) {
				return false
			}
		}
		return true
	}
	if startCell.Y == endCell.Y {
		step := int64(1)
		if !(end.X >= start.X) {
			step = -1
		}
		for column := int64(startCell.X); column*step <= int64(endCell.X)*step; column += step {
			if traceCell(image.Pt(int(column), startCell.Y)) {
				return false
			}
		}
		return true
	}

	// 005353F6 keeps the wider Y difference for the slope. The intercept
	// reloads the spilled Y difference, multiplies before dividing, and spills.
	dx := float64(experienceSpill32TowardZero(objectForceSub53_52DF80(float64(end.X), objectForceMemory32_52DF80(start.X))))
	dy := objectForceSub53_52DF80(float64(end.Y), objectForceMemory32_52DF80(start.Y))
	dySpill := float64(experienceSpill32TowardZero(dy))
	slope := float64(experienceSpill32TowardZero(objectForceDiv53_52DF80(dy, dx)))
	intercept := float64(experienceSpill32TowardZero(objectForceSub53_52DF80(float64(start.Y),
		objectForceDiv53_52DF80(objectForceMul53_52DF80(dySpill, float64(start.X)), dx))))
	// Walk the shorter axis and cover the span of the other axis in each cell.
	sweepColumns := math.Abs(dySpill) >= math.Abs(dx)
	outerFrom, outerTo := float64(start.Y), float64(end.Y)
	innerFrom, innerTo := float64(start.X), float64(end.X)
	if sweepColumns {
		outerFrom, outerTo = innerFrom, innerTo
		innerFrom, innerTo = float64(start.Y), float64(end.Y)
	}
	outerStep := mapTraceDirection_535438(outerFrom, outerTo)
	innerStep := mapTraceDirection_535438(innerFrom, innerTo)
	lower, upper := outerFrom, outerTo
	if outerStep < 0 {
		lower, upper = upper, lower
	}
	innerAt := func(edge float64) float64 {
		if sweepColumns {
			return objectForceAdd53_52DF80(objectForceMul53_52DF80(edge, slope), intercept)
		}
		return objectForceDiv53_52DF80(objectForceSub53_52DF80(edge, intercept), slope)
	}
	for outer := outerFrom; outer >= lower && !(outer > upper); {
		outerIndex := mapTraceIntegralCell_5354B0(outer)
		firstEdge := float64(experienceSpill32TowardZero(outerIndex * common.GridStep))
		lastEdge := float64(experienceSpill32TowardZero(firstEdge + common.GridStep))
		if outerStep < 0 {
			firstEdge, lastEdge = lastEdge, firstEdge
		}

		// The first edge stays wide while 0053558A/0053581B spill the last.
		first := innerAt(firstEdge)
		last := float64(experienceSpill32TowardZero(innerAt(lastEdge)))
		if (innerStep > 0 && !(first >= innerFrom)) || (innerStep < 0 && first > innerFrom) {
			first = innerFrom
		}
		if (innerStep > 0 && last > innerTo) || (innerStep < 0 && !(last >= innerTo)) {
			last = innerTo
		}
		firstCell := int(x87TruncSignedQwordLow566DCC(mapTraceIntegralCell_5354B0(first) - innerStep))
		lastCell := int(x87TruncSignedQwordLow566DCC(mapTraceIntegralCell_5354B0(last) + innerStep))
		fixedCoordinate := int(x87TruncSignedQwordLow566DCC(outerIndex))
		step := 1
		if firstCell >= lastCell {
			step = -1
		}
		for movingCoordinate := firstCell; ; movingCoordinate += step {
			cell := image.Pt(movingCoordinate, fixedCoordinate)
			if sweepColumns {
				cell.X, cell.Y = cell.Y, cell.X
			}
			if traceCell(cell) {
				return false
			}
			if movingCoordinate == lastCell {
				break
			}
		}

		next := objectForceAdd53_52DF80(lastEdge, outerStep*float64(float32(0.1)))
		// A truncated cell at a negative map edge can repeat the same position.
		if (outerStep > 0 && !(next > outer)) || (outerStep < 0 && !(next < outer)) {
			break
		}
		outer = next
	}
	return true
}

func mapTraceEndpointCell_535262(position float32) int {
	const inverseCellSize = float32(0x1.642c86p-5)
	return int(X87TruncateSignedDWORD419A70(experienceSpill32TowardZero(float64(position) * float64(inverseCellSize))))
}

func mapTraceDirection_535438(start, end float64) float64 {
	if !(start >= end) {
		return 1
	}
	return -1
}

func mapTraceIntegralCell_5354B0(position float64) float64 {
	// GAME.EXE 005354C1 keeps modf's integral part before adding the span margin.
	return math.Trunc(objectForceDiv53_52DF80(position, common.GridStep))
}
