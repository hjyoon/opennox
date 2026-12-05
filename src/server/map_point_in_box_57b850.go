package server

import (
	"math"

	"github.com/opennox/libs/types"
)

const mapPointInBoxScaleBits57B850 = uint32(0x3f350481)

// mapPointInBox_57B850 checks the four diagonal sides in the original order.
// The west corner sums retain x87 register precision. The north and east
// sums reload binary32 values. GAME.EXE PE32 file offset 0x17B850.
func mapPointInBox_57B850(boxCenter types.Pointf, shape *Shape, probe types.Pointf) bool {
	add, sub, mul := objectForceAdd53_52DF80, objectForceSub53_52DF80, objectForceMul53_52DF80
	spill, memory := experienceSpill32TowardZero, objectForceMemory32_52DF80
	diagonalScale := float64(math.Float32frombits(mapPointInBoxScaleBits57B850))
	northX := spill(add(float64(shape.Box.NorthX), memory(boxCenter.X)))
	northY := spill(add(float64(shape.Box.NorthY), memory(boxCenter.Y)))
	westX := add(float64(shape.Box.WestX), memory(boxCenter.X))
	westY := add(float64(shape.Box.WestY), memory(boxCenter.Y))
	eastX := spill(add(float64(shape.Box.EastX), memory(boxCenter.X)))
	eastY := spill(add(float64(shape.Box.EastY), memory(boxCenter.Y)))
	northEastSide := mul(sub(add(sub(float64(northY), memory(northX)), memory(probe.X)), memory(probe.Y)), diagonalScale)
	if northEastSide >= 0 {
		return false
	}
	southWestSide := mul(sub(add(sub(westY, westX), memory(probe.X)), memory(probe.Y)), diagonalScale)
	if !(southWestSide > 0) {
		return false
	}
	southEastSide := mul(sub(sub(add(float64(eastY), memory(eastX)), memory(probe.X)), memory(probe.Y)), diagonalScale)
	if !(southEastSide > 0) {
		return false
	}
	northWestSide := mul(sub(sub(add(float64(northY), memory(northX)), memory(probe.X)), memory(probe.Y)), diagonalScale)
	return !(northWestSide >= 0)
}

func MapPointInBox57B850(boxCenter *types.Pointf, shape *Shape, probe *types.Pointf) bool {
	return mapPointInBox_57B850(*boxCenter, shape, *probe)
}
