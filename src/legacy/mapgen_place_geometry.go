package legacy

import (
	"encoding/binary"
	"math"

	"github.com/opennox/opennox/v1/common/ntype"
)

const (
	mapgenPrefabWidthOffset  = 0x40
	mapgenPrefabHeightOffset = 0x44
)

// x87 stores the offset coordinates to binary32 before 004D3D90 reads them.
func mapgenAddCornerExtent_503BB8(coordinate, extent float32) float32 {
	return storeFloat32TowardZero(addFloat64TowardZero(float64(extent), float64(coordinate)))
}

// buildMapgenPlaceBounds_503B8A follows GAME.EXE 00503B8A–00503C9C.
func buildMapgenPlaceBounds_503B8A(at, fixedAt *mapgenWorldPoint, record *[game4MapRecordBytes]byte, corners *ntype.MapRegionCorners) ntype.MapRegionBounds {
	width := math.Float32frombits(binary.LittleEndian.Uint32(record[mapgenPrefabWidthOffset:]))
	height := math.Float32frombits(binary.LittleEndian.Uint32(record[mapgenPrefabHeightOffset:]))
	var corner, fixed mapgenWorldPoint

	corners.West.X = x87TruncQwordLow(float64(fixedAt.x))
	corners.West.Y = x87TruncQwordLow(float64(fixedAt.y))
	corner.x = mapgenAddCornerExtent_503BB8(at.x, width)
	corner.y = mapgenAddCornerExtent_503BB8(at.y, height)
	mapgenFixWorldCoords(&corner, &fixed)
	corners.East = ntype.Point32{X: x87TruncQwordLow(float64(fixed.x)), Y: x87TruncQwordLow(float64(fixed.y))}

	corner.y = at.y
	mapgenFixWorldCoords(&corner, &fixed)
	corners.North = ntype.Point32{X: x87TruncQwordLow(float64(fixed.x)), Y: x87TruncQwordLow(float64(fixed.y))}

	corner.x = at.x
	corner.y = mapgenAddCornerExtent_503BB8(at.y, height)
	mapgenFixWorldCoords(&corner, &fixed)
	corners.South = ntype.Point32{X: x87TruncQwordLow(float64(fixed.x)), Y: x87TruncQwordLow(float64(fixed.y))}

	orderMapRegionCorners_4D3C80(corners)
	return MapRegionBoundsForCorners_428170(corners)
}

func mapgenPlaceOffset(coordinate float32, origin int32) int32 {
	return x87TruncQwordLow(addFloat64TowardZero(float64(coordinate), -float64(origin)))
}

func mapgenWallSpan(count uint32) float32 {
	return storeFloat32TowardZero(float64(int32(count * 23)))
}
