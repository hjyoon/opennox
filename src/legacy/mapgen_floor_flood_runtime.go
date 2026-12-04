package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	floorFloodWorklistOffset = 16200
	floorFloodWorklistLimit  = 500
	floorFloodOverflowOffset = 22200
)

type floorFloodEntry struct {
	x, y, layer uint32
}

func floorFloodWorklistEntry(index int32) *floorFloodEntry {
	return memmap.PtrT[floorFloodEntry](mapgenTileStateBase, floorFloodWorklistOffset+12*uintptr(index))
}

func floorFloodOverflow() *uint32 {
	return memmap.PtrUint32(mapgenTileStateBase, floorFloodOverflowOffset)
}

func floorFloodWithinGrid(x, y int32) bool {
	return x > 0 && x < 127 && y > 0 && y < 127
}

func floorFloodValidLayer(x, y, layer int32) bool {
	return (layer&1 == 0 || y != 1) && (layer&2 == 0 || x != 1)
}

func queueMapgenFloodTile(x, y, layer, tile int32) {
	if !floorFloodWithinGrid(x, y) || layer&3 == 0 {
		return
	}
	cell := mapgenFloorCellState(x, y)
	if !(layer&2 != 0 && tile == cell.LowerTileIndex || layer&1 != 0 && tile == cell.UpperTileIndex) || !floorFloodValidLayer(x, y, layer) {
		return
	}
	entry := floorFloodEntry{uint32(x), uint32(y), uint32(layer)}
	count := floorEditorState.floodCount
	for i := int32(0); i < int32(count); i++ {
		if *floorFloodWorklistEntry(i) == entry {
			return
		}
	}
	if count >= floorFloodWorklistLimit {
		*floorFloodOverflow() = 1
		return
	}
	floorEditorState.floodCount++
	*floorFloodWorklistEntry(int32(count)) = entry
}

func popMapgenFloodTile(x, y, layer *uint32) int32 {
	count := int32(floorEditorState.floodCount)
	if count <= 0 {
		return 0
	}
	floorEditorState.floodCount--
	*x = uint32(floorFloodWorklistEntry(count - 1).x)
	*y = uint32(floorFloodWorklistEntry(int32(floorEditorState.floodCount)).y)
	*layer = uint32(floorFloodWorklistEntry(int32(floorEditorState.floodCount)).layer)
	return 1
}

func selectedFloorEdgeBrush() mapgenFloorBrush {
	return mapgenFloorBrush{
		tileID:        uint32(memmap.Uint32(mapgenTileStateBase, mapgenSelectedTileOffset_97CB60)),
		variation:     uint32(legacyWords.mapgenSelectedVariant_97CB68),
		edgeID:        floorEditorState.edgeTile,
		edgeVariation: floorEditorState.edgeVariation,
	}
}

func paintMapgenFloorEdge(position *mapgenWorldPoint) int32 {
	if floorEditorState.edgeTile == 255 {
		return 1
	}
	var fixed mapgenWorldPoint
	if !mapgenFixWorldCoords(position, &fixed) {
		return 0
	}
	brush := selectedFloorEdgeBrush()
	point := [2]int32{int32(x87TruncQwordLow(float64(fixed.x))), int32(x87TruncQwordLow(float64(fixed.y)))}
	floorEditorState.brushMode = 1
	result := floodMapgenFloorEdge(&point[0], &brush, 46)
	floorEditorState.brushMode = 0
	return result
}

func floorBrushGridPosition(x, y float64) (col, row, dx, dy int32) {
	const scale = mapgenWallCoordinateScale / 2
	x = float64(x + 11.5)
	y = float64(y + 11.5)
	// The legacy coordinate calculation stores Y as a float for the remainder.
	return int32(x87TruncQwordLow(x * scale)), int32(x87TruncQwordLow(y * scale)),
		int32(x87TruncQwordLow(x) % 46), int32(int64(float32(y)) % 46)
}

func floodMapgenFloorEdge(position *int32, brush *mapgenFloorBrush, step int32) int32 {
	point := unsafe.Slice(position, 2)
	x, y, dx, dy := floorBrushGridPosition(float64(point[0]), float64(point[1]))
	*floorFloodOverflow() = 0
	floorEditorState.floodCount = 0
	tile := step
	if floorFloodWithinGrid(x, y) {
		layer := int32(2)
		if dx <= dy {
			if step-dx > dy {
				x--
				layer = 1
			}
		} else if step-dx <= dy {
			layer = 1
		} else {
			y--
		}
		cell := mapgenFloorCellState(x, y)
		tile = cell.LowerTileIndex
		if layer == 1 {
			tile = cell.UpperTileIndex
		}
		queueMapgenFloodTile(x, y, layer, tile)
	}

	for i := int32(0); i < int32(floorEditorState.floodCount); i++ {
		entry := floorFloodWorklistEntry(i)
		x, y := int32(entry.x), int32(entry.y)
		if entry.layer&2 != 0 {
			queueMapgenFloodTile(x, y, 1, tile)
			queueMapgenFloodTile(x, y+1, 1, tile)
			queueMapgenFloodTile(x-1, y, 1, tile)
			queueMapgenFloodTile(x-1, y+1, 1, tile)
		} else if entry.layer&1 != 0 {
			queueMapgenFloodTile(x+1, y, 2, tile)
			queueMapgenFloodTile(x+1, y-1, 2, tile)
			queueMapgenFloodTile(x, y, 2, tile)
			queueMapgenFloodTile(x, y-1, 2, tile)
		}
	}
	var queueX, queueY, layer uint32
	for popMapgenFloodTile(&queueX, &queueY, &layer) != 0 {
		x, y := int32(queueX), int32(queueY)
		if layer&2 != 0 {
			paintMapgenFloodTile(x, y, 1, tile, brush, 1)
			paintMapgenFloodTile(x, y+1, 1, tile, brush, 4)
			paintMapgenFloodTile(x-1, y, 1, tile, brush, 3)
			paintMapgenFloodTile(x-1, y+1, 1, tile, brush, 6)
			paintMapgenFloodTile(x, y-1, 2, tile, brush, 0)
			paintMapgenFloodTile(x+1, y, 2, tile, brush, 2)
			paintMapgenFloodTile(x-1, y, 2, tile, brush, 5)
			paintMapgenFloodTile(x, y+1, 2, tile, brush, 7)
		} else if layer&1 != 0 {
			paintMapgenFloodTile(x+1, y, 2, tile, brush, 4)
			paintMapgenFloodTile(x+1, y-1, 2, tile, brush, 1)
			paintMapgenFloodTile(x, y, 2, tile, brush, 6)
			paintMapgenFloodTile(x, y-1, 2, tile, brush, 3)
			paintMapgenFloodTile(x, y-1, 1, tile, brush, 0)
			paintMapgenFloodTile(x+1, y, 1, tile, brush, 2)
			paintMapgenFloodTile(x-1, y, 1, tile, brush, 5)
			paintMapgenFloodTile(x, y+1, 1, tile, brush, 7)
		}
	}
	return int32(bool2int(*floorFloodOverflow() == 0))
}

func paintMapgenFloodTile(x, y, layer, tile int32, brush *mapgenFloorBrush, edgeVariation int32) {
	if !floorFloodWithinGrid(x, y) || !floorFloodValidLayer(x, y, layer) {
		return
	}
	cell := mapgenFloorCellState(x, y)
	if layer&2 != 0 && tile == cell.LowerTileIndex {
		return
	}
	if (layer&1 == 0 || tile != cell.UpperTileIndex) && brush != nil {
		brush.edgeVariation = uint32(edgeVariation)
		applyMapgenFloorBrush(x, y, brush, layer, 1)
	}
}

func paintMapgenSubtile(position *mapgenWaypointPoint) int32 {
	floorEditorState.brushMode = 1
	x, y, dx, dy := floorBrushGridPosition(float64(position.field_0), float64(position.field_4))
	brush := selectedFloorEdgeBrush()
	brush.anchorX, brush.anchorY = -1, -1
	var selected *mapgenFloorBrush
	if brush.tileID != 255 {
		selected = &brush
	}
	result := mapgenPlaceTileQuarter(x, y, dx, dy, selected)
	floorEditorState.brushMode = 0
	return result
}
