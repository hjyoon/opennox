package ntype

import "image"

type PlayerInd int

type Player interface {
	PlayerIndex() PlayerInd
}

// MapObjectTypeCodes maps each catalogue index to its code in a map's ObjectTOC.
type MapObjectTypeCodes []uint16

// IndexForCode returns the first matching index or zero. GAME.EXE 0042C2B0.
func (codes MapObjectTypeCodes) IndexForCode(code uint16) int {
	for index, entry := range codes {
		if entry == code {
			return index
		}
	}
	return 0
}

type Point32 struct {
	X, Y int32
}

func (p Point32) Point() image.Point {
	return image.Point{X: int(p.X), Y: int(p.Y)}
}

// MapWallGridOrigin is the pair at GAME.EXE 00689020 and 00689024.
type MapWallGridOrigin struct {
	Column uint32 // PE32 +0x00.
	Row    uint32 // PE32 +0x04.
}

// MapRegionCorners is the region passed to GAME.EXE 00428170 and 004280E0.
type MapRegionCorners struct {
	North Point32 // PE32 +0x00.
	West  Point32 // PE32 +0x08.
	East  Point32 // PE32 +0x10.
	South Point32 // PE32 +0x18.
}

// MapRegionBounds is the rectangle produced at 00428170. Object placement
// uses the first point as its origin at 00504F37.
type MapRegionBounds struct {
	Min Point32 // PE32 +0x00.
	Max Point32 // PE32 +0x08.
}

// MapRegionBoundsFromRectangle copies the endpoints in their supplied order.
func MapRegionBoundsFromRectangle(bounds image.Rectangle) MapRegionBounds {
	return MapRegionBounds{
		Min: Point32{X: int32(bounds.Min.X), Y: int32(bounds.Min.Y)},
		Max: Point32{X: int32(bounds.Max.X), Y: int32(bounds.Max.Y)},
	}
}
