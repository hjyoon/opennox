package legacy

import (
	"math"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/memmap/nox/blobdata"
)

// Offsets in the original 0x587000 region.
const (
	plasmaForwardDifferenceMatrixOffset_5B30EC = 0x5B30EC - 0x587000
	effectDirectionVectorsOffset_5B6658        = 194136
)

// GAME.EXE 004BEB25 and 004BEE44 address the Hermite basis at 00583AE0.
const plasmaHermiteBasisOffset_583AE0 = 0x583AE0 - 0x581450

const (
	plasmaCubicTerm = iota
	plasmaQuadraticTerm
	plasmaLinearTerm
	plasmaConstantTerm
	plasmaTermCount
)

const (
	plasmaCurveValue = iota
	plasmaFirstDifference
	plasmaSecondDifference
	plasmaThirdDifference
	plasmaDifferenceCount
)

type plasmaHermiteBasisRow struct {
	start        int32 // PE32 +0x00.
	end          int32 // PE32 +0x04.
	startTangent int32 // PE32 +0x08.
	endTangent   int32 // PE32 +0x0C.
}

type plasmaForwardDifferenceRow struct {
	cubic     float32 // PE32 +0x00.
	quadratic float32 // PE32 +0x04.
	linear    float32 // PE32 +0x08.
	constant  float32 // PE32 +0x0C.
}

type plasmaCurvePoint = rayPoint

func plasmaCurveCoefficients(start, end, startTangent, endTangent plasmaCurvePoint) (xCoefficients, yCoefficients [plasmaTermCount]int32) {
	matrix := memmap.PtrT[[plasmaTermCount]plasmaHermiteBasisRow](0x581450, plasmaHermiteBasisOffset_583AE0)
	for i, row := range matrix {
		xCoefficients[i] = row.start*start.x + row.end*end.x + row.startTangent*startTangent.x + row.endTangent*endTangent.x
		yCoefficients[i] = row.start*start.y + row.end*end.y + row.startTangent*startTangent.y + row.endTangent*endTangent.y
	}
	return xCoefficients, yCoefficients
}

func plasmaCurveForwardDeltas(steps int32, xCoefficients, yCoefficients [plasmaTermCount]int32) (xDifferences, yDifferences [plasmaDifferenceCount]float32) {
	matrix := memmap.PtrT[[plasmaDifferenceCount]plasmaForwardDifferenceRow](0x587000, plasmaForwardDifferenceMatrixOffset_5B30EC)
	step := 1.0 / float64(steps)
	squaredStep, cubedStep := float32(step*step), float32(step*step*step)
	sixCubedStep := float32(6 * float64(cubedStep))
	// 004BEBA1 through 004BEBE2 write these six entries in the PE32 matrix.
	matrix[plasmaFirstDifference].linear = float32(step) // 005B3104
	legacyWords.plasmaSquaredStepBits_5B3100 = legacyUint32(math.Float32bits(squaredStep))
	matrix[plasmaFirstDifference].quadratic = squaredStep // 005B3100
	legacyWords.plasmaCubicStepBits_5B30FC = legacyUint32(math.Float32bits(cubedStep))
	matrix[plasmaFirstDifference].cubic = cubedStep                      // 005B30FC
	matrix[plasmaSecondDifference].quadratic = squaredStep + squaredStep // 005B3110
	matrix[plasmaSecondDifference].cubic = sixCubedStep                  // 005B310C
	matrix[plasmaThirdDifference].cubic = sixCubedStep                   // 005B311C

	for i, row := range matrix {
		xDifferences[i] = float32(float64(xCoefficients[plasmaCubicTerm])*float64(row.cubic) +
			float64(xCoefficients[plasmaQuadraticTerm])*float64(row.quadratic) +
			float64(xCoefficients[plasmaLinearTerm])*float64(row.linear) +
			float64(xCoefficients[plasmaConstantTerm])*float64(row.constant))
		// 004BEC04 and 004BEC0C round the first two Y coefficients before use.
		yDifferences[i] = float32(float64(float32(yCoefficients[plasmaCubicTerm]))*float64(row.cubic) +
			float64(float32(yCoefficients[plasmaQuadraticTerm]))*float64(row.quadratic) +
			float64(yCoefficients[plasmaLinearTerm])*float64(row.linear) +
			float64(yCoefficients[plasmaConstantTerm])*float64(row.constant))
	}
	return xDifferences, yDifferences
}

func plasmaCurveFloatToInt(value float32) int32 {
	if !(value >= -2147483648 && value < 2147483648) {
		return -2147483648
	}
	return int32(value)
}

// drawPlasmaCurve_4BEAD0 advances the curve by finite differences. GAME.EXE PE32 offset 0x0BEAD0.
func drawPlasmaCurve_4BEAD0(start, end, startTangent, endTangent *rayPoint, steps, wideLine int32) {
	xCoefficients, yCoefficients := plasmaCurveCoefficients(*start, *end, *startTangent, *endTangent)
	xDifferences, yDifferences := plasmaCurveForwardDeltas(steps, xCoefficients, yCoefficients)
	from := *start
	for i := int32(0); i < steps; i++ {
		for order := plasmaCurveValue; order < plasmaThirdDifference; order++ {
			xDifferences[order] += xDifferences[order+1]
			yDifferences[order] += yDifferences[order+1]
		}
		to := rayPoint{x: plasmaCurveFloatToInt(xDifferences[plasmaCurveValue]), y: plasmaCurveFloatToInt(yDifferences[plasmaCurveValue])}
		addDrawLinePoints(from, to)
		setLineColor_434460(memmap.Uint32(0x5D4594, plasmaLineColorOffset_715E08))
		drawPackedLineFromPoints_49E4B0()
		if wideLine != 0 {
			// 004BED3D compares the same absolute difference twice.
			for _, side := range [...]int32{-1, 1} {
				addDrawLinePoints(rayPoint{x: to.x + side, y: to.y},
					rayPoint{x: from.x + side, y: from.y})
				drawPackedLineFromPoints_49E4B0()
			}
		}
		if memmap.Uint32(0x5D4594, plasmaHaloEnabledOffset_715E10) != 0 {
			addDrawLinePoints(from, to)
			setRayHaloColor_434040(memmap.Uint32(0x5D4594, plasmaHaloColorOffset_715E0C))
			setRayParticleRadius_434080(memmap.Int32(0x5D4594, plasmaHaloRadiusOffset_715E14))
			drawRayHalo_49E4F0(int32(memmap.Uint8(0x5D4594, plasmaHaloBrightnessOffset_715E18)))
		}
		from = to
	}
}

// samplePlasmaSpline_4BEDE0 evaluates each phase of the ray. GAME.EXE PE32 offset 0x0BEDE0.
func samplePlasmaSpline_4BEDE0(start, end, startTangent, endTangent plasmaCurvePoint, steps int32, phase float32, emit func(*plasmaCurvePoint, *plasmaCurvePoint)) {
	xCoefficients, yCoefficients := plasmaCurveCoefficients(start, end, startTangent, endTangent)
	var x, y [plasmaTermCount]float32
	for i := range x {
		x[i], y[i] = float32(xCoefficients[i]), float32(yCoefficients[i])
	}
	step := 1.0 / float64(steps)
	offset := step * float64(phase)
	increment := float32(step + offset)
	lanePhase := float32(offset)
	var parameter float32
	from := start
	for i := int32(0); i < steps; i++ {
		sampleParameter := min(1.0, float64(increment)+float64(parameter))
		sample := float32(sampleParameter)
		sampleSquared := float64(sample) * float64(sample)
		square, cube := float32(sampleSquared), float32(sampleSquared*float64(sample))
		coordinate := func(coefficients [plasmaTermCount]float32) int32 {
			result := float64(coefficients[plasmaQuadraticTerm])*float64(square) +
				float64(coefficients[plasmaCubicTerm])*float64(cube) +
				float64(coefficients[plasmaLinearTerm])*float64(sample) +
				float64(coefficients[plasmaConstantTerm])
			return plasmaCurveFloatToInt(float32(result))
		}
		to := rayPoint{x: coordinate(x), y: coordinate(y)}
		parameter = sample - lanePhase
		emit(&from, &to)
		from = to
	}
}

func preparePlasmaPaths_4BA670(directionIndex, startX, startY, endX, endY int32) {
	dx, dy := endX-startX, endY-startY
	distance := int32(blobdata.ApproxDistance32_48C6B0(dx, dy))
	segmentCount := distance/40 + 1
	if distance/40+2 >= 30 {
		segmentCount = 28
	}
	legacyWords.plasmaSegmentCount_715BCC = legacyUint32(segmentCount)

	sinCos := memmap.PtrT[[2]float32](0x587000, uintptr(effectDirectionVectorsOffset_5B6658+8*directionIndex))
	unitX, unitY := float64(sinCos[0]), float64(sinCos[1])
	verticalDelta := float32(dy)
	legacyWords.plasmaDirectionYScratchBits_7151EC = legacyUint32(math.Float32bits(verticalDelta))
	*memmap.PtrFloat32(0x5D4594, plasmaDirectionYScratchOffset_7151EC) = verticalDelta
	magnitude := float32(math.Sqrt(float64(dy)*float64(verticalDelta)+float64(dx)*float64(dx)) + 0.0099999998)
	dirX := float32(float64(dx) / float64(magnitude))
	dirY := float64(verticalDelta) / float64(magnitude)
	*memmap.PtrFloat32(0x5D4594, plasmaDirectionXOffset_7151E8) = dirX
	legacyWords.plasmaDirectionYScratchBits_7151EC = legacyUint32(math.Float32bits(float32(dirY)))
	*memmap.PtrFloat32(0x5D4594, plasmaDirectionYScratchOffset_7151EC) = float32(dirY)
	dot := dirY*unitY + float64(dirX)*unitX
	if dot < 0 {
		dot *= 0.2
	}
	length := (1 - dot) * float64(distance) * 2.3
	tangentX, tangentY := float32(unitX*length), float32(unitY*length)
	*memmap.PtrFloat32(0x5D4594, plasmaStartTangentXOffset_7151E0) = tangentX
	*memmap.PtrFloat32(0x5D4594, plasmaStartTangentYOffset_7151E4) = tangentY

	start, end := rayPoint{x: startX, y: startY}, rayPoint{x: endX, y: endY}
	startTangent := rayPoint{x: plasmaCurveFloatToInt(tangentX), y: plasmaCurveFloatToInt(tangentY)}
	endTangent := rayPoint{x: dx, y: dy}
	paths := plasmaPaths()
	for lane := range paths {
		progress := memmap.PtrFloat32(0x5D4594, plasmaLanePhaseOffset_7151D4+4*uintptr(lane))
		phaseStep := 0.25
		if lane == 0 {
			phaseStep = 0.2
		}
		*progress = float32(float64(*progress) + phaseStep)
		segments := int32(legacyWords.plasmaSegmentCount_715BCC)
		if *progress >= 1 {
			points := &paths[lane]
			for i := int(segments) + 1; i > 0; i-- {
				points[i].motion = points[i-1].motion
			}
			*progress = 0
			points[0].motion.ticksUntilReset = 0
		}
		legacyWords.plasmaSegmentWriteIndex_715BD0 = 0
		samplePlasmaSpline_4BEDE0(start, end, startTangent, endTangent, segments, *progress, func(from, to *plasmaCurvePoint) {
			storePlasmaSegment_4BA8B0(from, to, lane)
		})
	}
}
