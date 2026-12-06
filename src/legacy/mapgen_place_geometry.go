package legacy

import (
	"encoding/binary"
	"math"
	"unsafe"
)

type mapgenPlaceCorner struct {
	x, y uint32
}

func orderMapgenPlaceCorners(corners *[4]mapgenPlaceCorner) {
	a, b, c, d := corners[0], corners[1], corners[2], corners[3]

	// The C entry mixes signed temporaries and unsigned array comparisons.
	top, left, right, bottom := a, b, c, d
	if int32(b.y) < int32(top.y) {
		top = b
	}
	if c.y < top.y {
		top = c
	}
	if d.y < top.y {
		top = d
	}

	if a.x < left.x {
		left = a
	}
	if c.x < left.x {
		left = c
	}
	if int32(d.x) < int32(left.x) {
		left = d
	}

	if a.x > right.x {
		right = a
	}
	if b.x > right.x {
		right = b
	}
	if int32(d.x) > int32(right.x) {
		right = d
	}

	if a.y > bottom.y {
		bottom = a
	}
	if int32(b.y) > int32(bottom.y) {
		bottom = b
	}
	if c.y > bottom.y {
		bottom = c
	}
	*corners = [4]mapgenPlaceCorner{top, left, right, bottom}
}

func buildMapgenPlaceBounds(at, fixedAt *mapgenWorldPoint, recordRaw unsafe.Pointer, cornerBuffer *[8]int32, bounds *[4]int32) {
	record := unsafe.Slice((*byte)(recordRaw), game4MapRecordBytes)
	width := math.Float32frombits(binary.LittleEndian.Uint32(record[64:]))
	height := math.Float32frombits(binary.LittleEndian.Uint32(record[68:]))
	corners := cornerBuffer
	var corner, fixed mapgenWorldPoint

	corners[2] = x87TruncQwordLow(float64(fixedAt.x))
	corners[3] = x87TruncQwordLow(float64(fixedAt.y))
	corner.x = width + at.x
	corner.y = height + at.y
	mapgenFixWorldCoords(&corner, &fixed)
	corners[4] = x87TruncQwordLow(float64(fixed.x))
	corners[5] = x87TruncQwordLow(float64(fixed.y))
	corner.y = at.y
	mapgenFixWorldCoords(&corner, &fixed)
	corners[0] = x87TruncQwordLow(float64(fixed.x))
	corners[1] = x87TruncQwordLow(float64(fixed.y))
	corner.x = at.x
	corner.y = height + at.y
	mapgenFixWorldCoords(&corner, &fixed)
	corners[6] = x87TruncQwordLow(float64(fixed.x))
	corners[7] = x87TruncQwordLow(float64(fixed.y))
	// Order the corners before reading them into the rectangle. They may alias.
	orderMapgenPlaceCorners((*[4]mapgenPlaceCorner)(unsafe.Pointer(cornerBuffer)))
	*bounds = mapWallRegionBounds_428170(cornerBuffer)
}

func mapgenPlaceOffset(coordinate float32, origin int32) int32 {
	return x87TruncQwordLow(float64(coordinate) - float64(origin))
}

func mapgenWallSpan(count uint32) float32 {
	return float32(int32(count * 23))
}
