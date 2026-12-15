package ntype

import "image"

type PlayerInd int

type Player interface {
	PlayerIndex() PlayerInd
}

type Point32 struct {
	X, Y int32
}

func (p Point32) Point() image.Point {
	return image.Point{X: int(p.X), Y: int(p.Y)}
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
