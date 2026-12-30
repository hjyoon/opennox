package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

const (
	mapgenFloorRectangle = iota
	mapgenFloorBeveled
	mapgenFloorIrregular
)

type mapgenFloorFillArea struct {
	origin        mapgenWorldPoint
	width, height int32
}

type mapgenFloorFillOps struct {
	selectTile func(*byte) int32
	rectangle  func(mapgenWorldPoint, int32, int32)
	column     func(mapgenWorldPoint, int32)
	random     func(int32, int32) int32
	selectEdge func(*byte) int32
	paintEdge  func(*mapgenWorldPoint) int32
}

func mapgenFloorFillCoordinate(origin float32, cells int32, spacing float32) float32 {
	offset := mulX87Float32Memory(float64(cells), spacing)
	return storeFloat32TowardZero(addX87Float32Memory(offset, origin))
}

func (area mapgenFloorFillArea) center() mapgenWorldPoint {
	const halfCell = mapgenCellSize / 2
	return mapgenWorldPoint{
		x: mapgenFloorFillCoordinate(area.origin.x, area.width, halfCell),
		y: mapgenFloorFillCoordinate(area.origin.y, area.height, halfCell),
	}
}

func mapgenDrawBeveledFloorRows(point mapgenWorldPoint, span, width, rows int32, left float32, stepY int32,
	rectangle func(mapgenWorldPoint, int32, int32)) {
	deltaY := float32(stepY) * mapgenCellSize
	for i := int32(0); i < rows; i++ {
		rectangle(point, span, 1)
		span = min(span+2, width)
		point.x = subX87Float32MemoryAndStore(point.x, mapgenCellSize)
		point.y = addX87Float32MemoryAndStore(point.y, deltaY)
		if span == width {
			point.x = left
		}
	}
}

func (area mapgenFloorFillArea) drawBeveled(rectangle func(mapgenWorldPoint, int32, int32)) {
	inset := area.width / 3
	offset := mulX87Float32Memory(float64(inset), mapgenCellSize)
	span := area.width - 2*inset
	halfHeight := area.height / 2
	top := mapgenWorldPoint{x: storeFloat32TowardZero(addX87Float32Memory(offset, area.origin.x)), y: area.origin.y}
	mapgenDrawBeveledFloorRows(top, span, area.width, halfHeight+1, area.origin.x, 1, rectangle)

	// GAME.EXE 00524A17 stores a copy of the inset without popping it.
	// The bottom pass reloads that binary32 value at 00524A7E.
	bottom := mapgenWorldPoint{
		x: addX87Float32MemoryAndStore(storeFloat32TowardZero(offset), area.origin.x),
		y: mapgenFloorFillCoordinate(area.origin.y, area.height-1, mapgenCellSize),
	}
	mapgenDrawBeveledFloorRows(bottom, span, area.width, halfHeight, area.origin.x, -1, rectangle)
}

func mapgenIrregularFloorSpan(length int32, random func(int32, int32) int32) (start, span int32) {
	span = random(1, length-3)
	start = random(1, length-span-2)
	return start, span
}

func (area mapgenFloorFillArea) drawIrregular(ops mapgenFloorFillOps) {
	inside := mapgenWorldPoint{
		x: addX87Float32MemoryAndStore(area.origin.x, mapgenCellSize),
		y: addX87Float32MemoryAndStore(area.origin.y, mapgenCellSize),
	}
	ops.rectangle(inside, area.width-2, area.height-2)

	if area.width == 3 {
		top := mapgenWorldPoint{x: inside.x, y: area.origin.y}
		ops.rectangle(top, 1, 1)
		top.y = addX87Float32MemoryAndStore(top.y, 2*mapgenCellSize)
		ops.rectangle(top, 1, 1)
	} else {
		top := area.origin.y
		bottom := mapgenFloorFillCoordinate(top, area.height-1, mapgenCellSize)
		for _, y := range [...]float32{top, bottom} {
			start, span := mapgenIrregularFloorSpan(area.width, ops.random)
			point := mapgenWorldPoint{x: mapgenFloorFillCoordinate(area.origin.x, start, mapgenCellSize), y: y}
			ops.rectangle(point, span, 1)
		}
	}

	if area.height == 3 {
		left := mapgenWorldPoint{x: area.origin.x, y: inside.y}
		ops.rectangle(left, 1, 1)
		left.x = addX87Float32MemoryAndStore(left.x, 2*mapgenCellSize)
		ops.rectangle(left, 1, 1)
	} else {
		left := area.origin.x
		right := mapgenFloorFillCoordinate(left, area.width-1, mapgenCellSize)
		for _, x := range [...]float32{left, right} {
			start, span := mapgenIrregularFloorSpan(area.height, ops.random)
			point := mapgenWorldPoint{x: x, y: mapgenFloorFillCoordinate(area.origin.y, start, mapgenCellSize)}
			ops.column(point, span)
		}
	}
}

func mapgenPlaceFloorFill(fill *mapgenDecorFill, area mapgenFloorFillArea, kind uint32, world *server.Server) int32 {
	editor := mapgenRoomFloorEditor(world)
	paintEdge := editor.paintWorldEdge
	if world == nil {
		paintEdge = paintMapgenFloorEdge_543680
	}
	return placeMapgenFloorFill(fill, area, kind, mapgenFloorFillOps{
		selectTile: editor.selectTileByName_51D4D0,
		rectangle: func(point mapgenWorldPoint, width, height int32) {
			fillMapgenTileRectangle_5245A0(&point, width, height, editor.placeFillTile)
		},
		column: func(point mapgenWorldPoint, height int32) {
			fillMapgenTileColumn_524610(&point, height, editor.placeFillTile)
		},
		random:     mapgenRandomRange_526AC0,
		selectEdge: editor.selectEdgeByName_544020,
		paintEdge:  paintEdge,
	})
}

func placeMapgenFloorFill(fill *mapgenDecorFill, area mapgenFloorFillArea, kind uint32, ops mapgenFloorFillOps) int32 {
	switch kind {
	case mapgenFloorBeveled:
		return placeMapgenBeveledFloor_5249C0(fill, area, ops)
	case mapgenFloorIrregular:
		return placeMapgenIrregularFloor_524B50(fill, area, ops)
	default:
		return placeMapgenRectangularFloor_524950(fill, area, ops)
	}
}

func placeMapgenRectangularFloor_524950(fill *mapgenDecorFill, area mapgenFloorFillArea, ops mapgenFloorFillOps) int32 {
	selectMapgenFloorFillTile(fill, ops)
	ops.rectangle(area.origin, area.width, area.height)
	return placeMapgenFloorFillEdge(fill, area, ops)
}

func placeMapgenBeveledFloor_5249C0(fill *mapgenDecorFill, area mapgenFloorFillArea, ops mapgenFloorFillOps) int32 {
	selectMapgenFloorFillTile(fill, ops)
	area.drawBeveled(ops.rectangle)
	return placeMapgenFloorFillEdge(fill, area, ops)
}

func placeMapgenIrregularFloor_524B50(fill *mapgenDecorFill, area mapgenFloorFillArea, ops mapgenFloorFillOps) int32 {
	if area.width < 3 || area.height < 3 {
		return 0
	}
	selectMapgenFloorFillTile(fill, ops)
	area.drawIrregular(ops)
	return placeMapgenFloorFillEdge(fill, area, ops)
}

func selectMapgenFloorFillTile(fill *mapgenDecorFill, ops mapgenFloorFillOps) {
	ops.selectTile((*byte)(unsafe.Pointer(&fill.tile_name[0])))
}

func placeMapgenFloorFillEdge(fill *mapgenDecorFill, area mapgenFloorFillArea, ops mapgenFloorFillOps) int32 {
	ops.selectEdge((*byte)(unsafe.Pointer(&fill.object_name[0])))
	center := area.center()
	return ops.paintEdge(&center)
}
