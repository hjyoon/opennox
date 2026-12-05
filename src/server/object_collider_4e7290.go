package server

import "math"

// colliderShapeAndBounds provides the shape fields and bounds stores shared by
// the two position updates. Raw words preserve signed zero and NaN payloads
// when the center shape copies its coordinates directly.
type colliderShapeAndBounds interface {
	colliderKind4E7290() uint32
	colliderRadiusBits4E7290() uint32
	colliderBoxMinXBits4E7290() uint32
	colliderBoxMinYBits4E7290() uint32
	colliderBoxMaxXBits4E7290() uint32
	colliderBoxMaxYBits4E7290() uint32
	colliderStoreMinXBits4E7290(uint32)
	colliderStoreMinYBits4E7290(uint32)
	colliderStoreMaxXBits4E7290(uint32)
	colliderStoreMaxYBits4E7290(uint32)
}

type colliderAtCurrentPosition interface {
	colliderShapeAndBounds
	colliderCurrentXBits_4E7290() uint32
	colliderCurrentYBits_4E7290() uint32
}

type colliderAtNextPosition interface {
	colliderShapeAndBounds
	colliderNextXBits_4E7350() uint32
	colliderNextYBits_4E7350() uint32
}

func colliderAddBits4E7290(leftBits, rightBits uint32) uint32 {
	// FLD quiets a signaling NaN on load. FADD reads the other word from memory.
	return math.Float32bits(shapeBoxSpill428270(objectForceAdd53_52DF80(
		float64(math.Float32frombits(leftBits)), objectForceMemory32_52DF80(math.Float32frombits(rightBits)),
	)))
}

func colliderSubBits4E7290(positionBits, radiusBits uint32) uint32 {
	// FLD loads the position before FSUB reads the radius from memory.
	return math.Float32bits(shapeBoxSpill428270(objectForceSub53_52DF80(
		float64(math.Float32frombits(positionBits)), objectForceMemory32_52DF80(math.Float32frombits(radiusBits)),
	)))
}

func updateColliderAtPosition[T colliderShapeAndBounds](
	obj T, readXBits, readYBits func() uint32,
) T {
	switch obj.colliderKind4E7290() {
	case uint32(ShapeKindCenter):
		xBits := readXBits()
		obj.colliderStoreMinXBits4E7290(xBits)
		yBits := readYBits()
		obj.colliderStoreMaxXBits4E7290(xBits)
		obj.colliderStoreMinYBits4E7290(yBits)
		obj.colliderStoreMaxYBits4E7290(yBits)
	case uint32(ShapeKindCircle):
		obj.colliderStoreMinXBits4E7290(colliderSubBits4E7290(
			readXBits(), obj.colliderRadiusBits4E7290(),
		))
		obj.colliderStoreMinYBits4E7290(colliderSubBits4E7290(
			readYBits(), obj.colliderRadiusBits4E7290(),
		))
		obj.colliderStoreMaxXBits4E7290(colliderAddBits4E7290(
			obj.colliderRadiusBits4E7290(), readXBits(),
		))
		obj.colliderStoreMaxYBits4E7290(colliderAddBits4E7290(
			obj.colliderRadiusBits4E7290(), readYBits(),
		))
	case uint32(ShapeKindBox):
		obj.colliderStoreMinXBits4E7290(colliderAddBits4E7290(
			obj.colliderBoxMinXBits4E7290(), readXBits(),
		))
		obj.colliderStoreMinYBits4E7290(colliderAddBits4E7290(
			obj.colliderBoxMinYBits4E7290(), readYBits(),
		))
		obj.colliderStoreMaxXBits4E7290(colliderAddBits4E7290(
			obj.colliderBoxMaxXBits4E7290(), readXBits(),
		))
		obj.colliderStoreMaxYBits4E7290(colliderAddBits4E7290(
			obj.colliderBoxMaxYBits4E7290(), readYBits(),
		))
	}
	return obj
}

// updateColliderAtCurrentPosition_4E7290 follows PE32 file offset 0x0E7290. The
// original returns the input pointer in EAX on every path, including unknown
// shape kinds that do not touch the four output words.
func updateColliderAtCurrentPosition_4E7290[T colliderAtCurrentPosition](obj T) T {
	return updateColliderAtPosition(obj, obj.colliderCurrentXBits_4E7290, obj.colliderCurrentYBits_4E7290)
}

// updateColliderAtNextPosition_4E7350 follows PE32 file offset 0x0E7350 and
// reads the proposed position at Object+0x40.
func updateColliderAtNextPosition_4E7350[T colliderAtNextPosition](obj T) T {
	return updateColliderAtPosition(obj, obj.colliderNextXBits_4E7350, obj.colliderNextYBits_4E7350)
}
