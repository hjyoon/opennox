package server

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/common/ntype"
)

// DoorTilePoint is the fixed-width tile coordinate passed to GAME.EXE
// 004E8340. It deliberately does not use image.Point, whose fields follow the
// host integer width.
type DoorTilePoint struct {
	X int32
	Y int32
}

var _ = [1]struct{}{}[8-unsafe.Sizeof(DoorTilePoint{})]
var _ = [1]struct{}{}[4-unsafe.Offsetof(DoorTilePoint{}.Y)]

// Signed X/Y pairs at GAME.EXE 005B6E58 (PE32 file offset 0x1B6E58).
var doorDirectionVectors_5B6E58 = [...]ntype.Point32{
	{X: -23, Y: -23}, {X: -18, Y: -27}, {X: -12, Y: -30}, {X: -6, Y: -31},
	{X: 0, Y: -32}, {X: 6, Y: -31}, {X: 12, Y: -30}, {X: 18, Y: -27},
	{X: 23, Y: -23}, {X: 27, Y: -18}, {X: 30, Y: -12}, {X: 31, Y: -6},
	{X: 32, Y: 0}, {X: 31, Y: 6}, {X: 30, Y: 12}, {X: 27, Y: 18},
	{X: 23, Y: 23}, {X: 18, Y: 27}, {X: 12, Y: 30}, {X: 6, Y: 31},
	{X: 0, Y: 32}, {X: -6, Y: 31}, {X: -12, Y: 30}, {X: -18, Y: 27},
	{X: -23, Y: 23}, {X: -27, Y: 18}, {X: -30, Y: 12}, {X: -31, Y: 6},
	{X: -32, Y: 0}, {X: -31, Y: -6}, {X: -30, Y: -12}, {X: -27, Y: -18},
}

// DoorSize returns the offset of the door's tip from its hinge.
func DoorSize(dir byte) image.Point {
	return doorDirectionVectors_5B6E58[dir].Point()
}
