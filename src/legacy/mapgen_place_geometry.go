package legacy

import "github.com/opennox/opennox/v1/common/ntype"

// x87 stores the offset coordinates to binary32 before 004D3D90 reads them.
func mapgenAddCornerExtent_503BB8(coordinate, extent float32) float32 {
	return storeFloat32TowardZero(addFloat64TowardZero(float64(extent), float64(coordinate)))
}

// buildMapgenPlaceBounds_503B8A follows GAME.EXE 00503B8A–00503C9C.
func buildMapgenPlaceBounds_503B8A(at, fixedAt *mapgenWorldPoint, record *mapgenArchiveRecord, corners *ntype.MapRegionCorners) ntype.MapRegionBounds {
	width, height := record.width(), record.height()
	bounds, _ := buildMapgenPlaceBoundsWithExtents_503B8A(
		at, fixedAt, corners, func() (float32, float32, bool) { return width, height, true }, fixMapgenPlaceCoords503B30,
	)
	return bounds
}

func buildMapgenPlaceBoundsWithExtents_503B8A(
	at, fixedAt *mapgenWorldPoint,
	corners *ntype.MapRegionCorners,
	extents func() (width, height float32, ok bool),
	fixCoords mapgenPlaceTransform503B30,
) (ntype.MapRegionBounds, bool) {
	var corner mapgenWorldPoint

	corners.West.X = x87TruncQwordLow(float64(fixedAt.x))
	corners.West.Y = x87TruncQwordLow(float64(fixedAt.y))
	width, height, ok := extents()
	if !ok {
		return ntype.MapRegionBounds{}, false
	}
	corner.x = mapgenAddCornerExtent_503BB8(at.x, width)
	corner.y = mapgenAddCornerExtent_503BB8(at.y, height)
	fixed, _ := fixCoords(corner)
	corners.East = ntype.Point32{X: x87TruncQwordLow(float64(fixed.x)), Y: x87TruncQwordLow(float64(fixed.y))}

	// GAME.EXE 00503BEF and 00503C3B reread the selected record here.
	width, _, ok = extents()
	if !ok {
		return ntype.MapRegionBounds{}, false
	}
	corner.x = mapgenAddCornerExtent_503BB8(at.x, width)
	corner.y = at.y
	fixed, _ = fixCoords(corner)
	corners.North = ntype.Point32{X: x87TruncQwordLow(float64(fixed.x)), Y: x87TruncQwordLow(float64(fixed.y))}

	_, height, ok = extents()
	if !ok {
		return ntype.MapRegionBounds{}, false
	}
	corner.x = at.x
	corner.y = mapgenAddCornerExtent_503BB8(at.y, height)
	fixed, _ = fixCoords(corner)
	corners.South = ntype.Point32{X: x87TruncQwordLow(float64(fixed.x)), Y: x87TruncQwordLow(float64(fixed.y))}

	orderMapRegionCorners_4D3C80(corners)
	return MapRegionBoundsForCorners_428170(corners), true
}

func mapgenPlaceOffset_503CEC(coordinate float32, origin int32) int32 {
	return x87TruncQwordLow(addFloat64TowardZero(float64(coordinate), -float64(origin)))
}

func mapgenWallSpan_503CB4(count uint32) float32 {
	return storeFloat32TowardZero(float64(int32(count * 23)))
}
