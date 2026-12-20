package legacy

import "github.com/opennox/opennox/v1/common/memmap"

const (
	floorFloodWorklistOffset = 16200
	floorFloodWorklistLimit  = 500
	floorFloodOverflowOffset = 22200
)

type floorFloodEntry struct {
	x, y, layer uint32
}

type floorFloodOffset struct {
	dx, dy        int32
	edgeVariation int32
}

type floorFloodBoundary struct {
	layer, oppositeLayer int32
	adjacent             [4]floorFloodOffset
}

// GAME.EXE 00543939 and 00543A0A visit the opposite layer in this order.
// Painting then visits the offsets on the entry's own layer.
var (
	floorFloodFromUpper = floorFloodBoundary{layer: 1, oppositeLayer: 2, adjacent: [4]floorFloodOffset{
		{1, 0, 4}, {1, -1, 1}, {0, 0, 6}, {0, -1, 3},
	}}
	floorFloodFromLower = floorFloodBoundary{layer: 2, oppositeLayer: 1, adjacent: [4]floorFloodOffset{
		{0, 0, 1}, {0, 1, 4}, {-1, 0, 3}, {-1, 1, 6},
	}}
	floorFloodSameLayer = [4]floorFloodOffset{{0, -1, 0}, {1, 0, 2}, {-1, 0, 5}, {0, 1, 7}}
)

func floorFloodBoundaryFor(layer uint32) *floorFloodBoundary {
	switch {
	case layer&2 != 0:
		return &floorFloodFromLower
	case layer&1 != 0:
		return &floorFloodFromUpper
	default:
		return nil
	}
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
	result := floodMapgenFloorEdge_5437E0(point, &brush, 46, paintMapgenFloodTile)
	floorEditorState.brushMode = 0
	return result
}

func floodMapgenFloorEdge_5437E0(position [2]int32, brush *mapgenFloorBrush, step int32,
	paint func(int32, int32, int32, int32, *mapgenFloorBrush, int32)) int32 {
	x, y, dx, dy := mapgenTileGridPosition(float64(position[0]), float64(position[1]))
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
		boundary := floorFloodBoundaryFor(entry.layer)
		if boundary == nil {
			continue
		}
		x, y := int32(entry.x), int32(entry.y)
		for _, offset := range boundary.adjacent {
			queueMapgenFloodTile(x+offset.dx, y+offset.dy, boundary.oppositeLayer, tile)
		}
	}
	var queueX, queueY, layer uint32
	for popMapgenFloodTile(&queueX, &queueY, &layer) != 0 {
		boundary := floorFloodBoundaryFor(layer)
		if boundary == nil {
			continue
		}
		x, y := int32(queueX), int32(queueY)
		for _, offset := range boundary.adjacent {
			paint(x+offset.dx, y+offset.dy, boundary.oppositeLayer, tile, brush, offset.edgeVariation)
		}
		for _, offset := range floorFloodSameLayer {
			paint(x+offset.dx, y+offset.dy, boundary.layer, tile, brush, offset.edgeVariation)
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
		applyMapgenFloorBrush_51DA70(x, y, brush, layer, 1)
	}
}

func paintMapgenSubtile_544310(position *mapgenWaypointPoint,
	place func(int32, int32, int32, int32, *mapgenFloorBrush) int32) int32 {
	floorEditorState.brushMode = 1
	brush := selectedFloorEdgeBrush()
	brush.anchorX, brush.anchorY = -1, -1
	x, y, dx, dy := mapgenTileGridPosition(loadX87Float32(float32(position.x)), loadX87Float32(float32(position.y)))
	var selected *mapgenFloorBrush
	if brush.tileID != 255 {
		selected = &brush
	}
	result := place(x, y, dx, dy, selected)
	floorEditorState.brushMode = 0
	return result
}
