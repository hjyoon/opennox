package legacy

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"math"
)

// Offsets in the original 0x587000 region.
const (
	plasmaForwardDifferenceMatrixOffset_5B30EC   = 180460
	plasmaCubicStepOffset_5B30FC                 = 180476
	plasmaSquaredStepOffset_5B3100               = 180480
	plasmaParameterStepOffset_5B3104             = 180484
	plasmaSecondDifferenceCubicOffset_5B310C     = 180492
	plasmaSecondDifferenceQuadraticOffset_5B3110 = 180496
	plasmaThirdDifferenceCubicOffset_5B311C      = 180508
	effectDirectionVectorsOffset_5B6658          = 194136
)

// Offsets in the original 0x581450 region.
const (
	plasmaHermiteBasisOffset_583AE0 = 9872
)

type plasmaCurvePoint = rayPoint

func plasmaCurveCoefficients(start, end, startTangent, endTangent plasmaCurvePoint) (xCoefficients, yCoefficients [4]int32) {
	matrix := memmap.PtrT[[4][4]int32](0x581450, plasmaHermiteBasisOffset_583AE0)
	for i, row := range matrix {
		xCoefficients[i] = row[0]*start.x + row[1]*end.x + row[2]*startTangent.x + row[3]*endTangent.x
		yCoefficients[i] = row[0]*start.y + row[1]*end.y + row[2]*startTangent.y + row[3]*endTangent.y
	}
	return xCoefficients, yCoefficients
}

func plasmaCurveForwardDeltas(steps int32, xCoefficients, yCoefficients [4]int32) (xDifferences, yDifferences [4]float32) {
	step := 1.0 / float64(steps)
	squaredStep, cubedStep := float32(step*step), float32(step*step*step)
	sixCubedStep := float32(6 * float64(cubedStep))
	*memmap.PtrFloat32(0x587000, plasmaParameterStepOffset_5B3104) = float32(step)
	// These two coefficients are also entries in the original PE32 matrix.
	legacyWords.plasmaSquaredStepBits_5B3100 = legacyUint32(math.Float32bits(squaredStep))
	*memmap.PtrFloat32(0x587000, plasmaSquaredStepOffset_5B3100) = squaredStep
	legacyWords.plasmaCubicStepBits_5B30FC = legacyUint32(math.Float32bits(cubedStep))
	*memmap.PtrFloat32(0x587000, plasmaCubicStepOffset_5B30FC) = cubedStep
	*memmap.PtrFloat32(0x587000, plasmaSecondDifferenceQuadraticOffset_5B3110) = squaredStep + squaredStep
	*memmap.PtrFloat32(0x587000, plasmaSecondDifferenceCubicOffset_5B310C) = sixCubedStep
	*memmap.PtrFloat32(0x587000, plasmaThirdDifferenceCubicOffset_5B311C) = sixCubedStep

	matrix := memmap.PtrT[[4][4]float32](0x587000, plasmaForwardDifferenceMatrixOffset_5B30EC)
	for i, row := range matrix {
		xDifferences[i] = float32(float64(xCoefficients[0])*float64(row[0]) + float64(xCoefficients[1])*float64(row[1]) + float64(xCoefficients[2])*float64(row[2]) + float64(xCoefficients[3])*float64(row[3]))
		yDifferences[i] = float32(float64(float32(yCoefficients[0]))*float64(row[0]) + float64(float32(yCoefficients[1]))*float64(row[1]) + float64(yCoefficients[2])*float64(row[2]) + float64(yCoefficients[3])*float64(row[3]))
	}
	return xDifferences, yDifferences
}

func plasmaCurveFloatToInt(value float32) int32 {
	if !(value >= -2147483648 && value < 2147483648) {
		return -2147483648
	}
	return int32(value)
}

func drawPlasmaCurve_4BEAD0(start, end, startTangent, endTangent *rayPoint, steps, wideLine int32) {
	xCoefficients, yCoefficients := plasmaCurveCoefficients(*start, *end, *startTangent, *endTangent)
	xDifferences, yDifferences := plasmaCurveForwardDeltas(steps, xCoefficients, yCoefficients)
	from := *start
	for i := int32(0); i < steps; i++ {
		for j := 0; j < 3; j++ {
			xDifferences[j] += xDifferences[j+1]
			yDifferences[j] += yDifferences[j+1]
		}
		to := rayPoint{x: plasmaCurveFloatToInt(xDifferences[0]), y: plasmaCurveFloatToInt(yDifferences[0])}
		addDrawLinePoints(from, to)
		setRayColor(memmap.Int32(0x5D4594, plasmaLineColorOffset_715E08))
		drawRayLine()
		if wideLine != 0 {
			// 004BED3D compares the same absolute difference twice.
			for _, side := range [...]int32{-1, 1} {
				addDrawLinePoints(rayPoint{x: to.x + side, y: to.y},
					rayPoint{x: from.x + side, y: from.y})
				drawRayLine()
			}
		}
		if memmap.Uint32(0x5D4594, plasmaHaloEnabledOffset_715E10) != 0 {
			addDrawLinePoints(from, to)
			setRayHaloColor(memmap.Int32(0x5D4594, plasmaHaloColorOffset_715E0C))
			setRayParticleRadius(memmap.Int32(0x5D4594, plasmaHaloRadiusOffset_715E14))
			drawRayHalo(int32(memmap.Uint8(0x5D4594, plasmaHaloBrightnessOffset_715E18)))
		}
		from = to
	}
}

func samplePlasmaSpline_4BEDE0(start, end, startTangent, endTangent plasmaCurvePoint, steps int32, phase float32, emit func(*plasmaCurvePoint, *plasmaCurvePoint)) {
	xCoefficients, yCoefficients := plasmaCurveCoefficients(start, end, startTangent, endTangent)
	var x, y [4]float32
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
		coordinate := func(coefficients [4]float32) int32 {
			result := float64(coefficients[1])*float64(square) + float64(coefficients[0])*float64(cube) +
				float64(coefficients[2])*float64(sample) + float64(coefficients[3])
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
	distance := int32(approximateDistance32(dx, dy))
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
