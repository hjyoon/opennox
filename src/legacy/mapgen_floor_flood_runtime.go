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

type mapgenFloorFloodWorklist struct {
	entries         *[floorFloodWorklistLimit]floorFloodEntry
	count, overflow *uint32
}

func legacyFloorFloodWorklist() mapgenFloorFloodWorklist {
	return mapgenFloorFloodWorklist{
		entries:  memmap.PtrT[[floorFloodWorklistLimit]floorFloodEntry](mapgenTileStateBase, floorFloodWorklistOffset),
		count:    &floorEditorState.floodCount,
		overflow: floorFloodOverflow(),
	}
}

func floorFloodWithinGrid(x, y int32) bool {
	return x > 0 && x < 127 && y > 0 && y < 127
}

func floorFloodValidLayer(x, y, layer int32) bool {
	return (layer&1 == 0 || y != 1) && (layer&2 == 0 || x != 1)
}

func queueMapgenFloodTile_51DD50(x, y, layer, tile int32) {
	legacyFloorFloodWorklist().queue(x, y, layer, tile, mapgenFloorCellState)
}

func (worklist mapgenFloorFloodWorklist) queue(x, y, layer, tile int32, cellAt func(int32, int32) *worldTileCell411160) {
	if !floorFloodWithinGrid(x, y) || layer&3 == 0 {
		return
	}
	cell := cellAt(x, y)
	if !(layer&2 != 0 && tile == cell.Lower.TileIndex || layer&1 != 0 && tile == cell.Upper.TileIndex) || !floorFloodValidLayer(x, y, layer) {
		return
	}
	entry := floorFloodEntry{uint32(x), uint32(y), uint32(layer)}
	count := *worklist.count
	for i := int32(0); i < int32(count); i++ {
		if worklist.entries[i] == entry {
			return
		}
	}
	if count >= floorFloodWorklistLimit {
		*worklist.overflow = 1
		return
	}
	*worklist.count++
	worklist.entries[count] = entry
}

func popMapgenFloodTile_51DE30(x, y, layer *uint32) int32 {
	return legacyFloorFloodWorklist().pop(x, y, layer)
}

func (worklist mapgenFloorFloodWorklist) pop(x, y, layer *uint32) int32 {
	count := int32(*worklist.count)
	if count <= 0 {
		return 0
	}
	*worklist.count--
	*x = worklist.entries[count-1].x
	*y = worklist.entries[int32(*worklist.count)].y
	*layer = worklist.entries[int32(*worklist.count)].layer
	return 1
}

func (editor mapgenFloorEditor) selectedEdgeBrush() mapgenFloorBrush {
	state := editor.brush
	return mapgenFloorBrush{
		tileID:      state.SelectedTile,
		tileVariant: state.SelectedVariant,
		edgeID:      state.EdgeTile,
		edgeVariant: state.EdgeVariation,
	}
}

func paintMapgenFloorEdge_543680(position *mapgenWorldPoint) int32 {
	return legacyMapgenFloorEditor(nil).paintEdge(position, func(point [2]int32, brush *mapgenFloorBrush, step int32) int32 {
		return floodMapgenFloorEdge_5437E0(point, brush, step, paintMapgenFloodTile_543BC0)
	})
}

func (editor mapgenFloorEditor) paintWorldEdge(position *mapgenWorldPoint) int32 {
	return editor.paintEdge(position, func(point [2]int32, brush *mapgenFloorBrush, step int32) int32 {
		var entries [floorFloodWorklistLimit]floorFloodEntry
		var count, overflow uint32
		worklist := mapgenFloorFloodWorklist{&entries, &count, &overflow}
		return floodMapgenFloorEdge(point, brush, step, worklist, editor.cell, editor.paintFloodTile)
	})
}

func (editor mapgenFloorEditor) paintEdge(position *mapgenWorldPoint, flood func([2]int32, *mapgenFloorBrush, int32) int32) int32 {
	state := editor.brush
	if state.EdgeTile == emptyFloorPaintIndex {
		return 1
	}
	var fixed mapgenWorldPoint
	if !mapgenFixWorldCoords_4D3D90(position, &fixed) {
		return 0
	}
	brush := editor.selectedEdgeBrush()
	point := [2]int32{int32(x87TruncQwordLow(float64(fixed.x))), int32(x87TruncQwordLow(float64(fixed.y)))}
	state.BrushMode = 1
	result := flood(point, &brush, 46)
	state.BrushMode = 0
	return result
}

func floodMapgenFloorEdge_5437E0(position [2]int32, brush *mapgenFloorBrush, step int32,
	paint func(int32, int32, int32, int32, *mapgenFloorBrush, int32)) int32 {
	return floodMapgenFloorEdge(position, brush, step, legacyFloorFloodWorklist(), mapgenFloorCellState, paint)
}

func floodMapgenFloorEdge(position [2]int32, brush *mapgenFloorBrush, step int32, worklist mapgenFloorFloodWorklist,
	cellAt func(int32, int32) *worldTileCell411160, paint func(int32, int32, int32, int32, *mapgenFloorBrush, int32)) int32 {
	x, y, dx, dy := mapgenTileGridPosition(float64(position[0]), float64(position[1]))
	*worklist.overflow = 0
	*worklist.count = 0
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
		tile = mapgenFloorLayerForPaint(cellAt(x, y), layer).fields.TileIndex
		worklist.queue(x, y, layer, tile, cellAt)
	}

	for i := int32(0); i < int32(*worklist.count); i++ {
		entry := &worklist.entries[i]
		boundary := floorFloodBoundaryFor(entry.layer)
		if boundary == nil {
			continue
		}
		x, y := int32(entry.x), int32(entry.y)
		for _, offset := range boundary.adjacent {
			worklist.queue(x+offset.dx, y+offset.dy, boundary.oppositeLayer, tile, cellAt)
		}
	}
	var queueX, queueY, layer uint32
	for worklist.pop(&queueX, &queueY, &layer) != 0 {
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
	return int32(bool2int(*worklist.overflow == 0))
}

func paintMapgenFloodTile_543BC0(x, y, layer, tile int32, brush *mapgenFloorBrush, edgeVariation int32) {
	legacyMapgenFloorEditor(activeFloorWorld()).paintFloodTile(x, y, layer, tile, brush, edgeVariation)
}

func (editor mapgenFloorEditor) paintFloodTile(x, y, layer, tile int32, brush *mapgenFloorBrush, edgeVariation int32) {
	if !floorFloodWithinGrid(x, y) || !floorFloodValidLayer(x, y, layer) {
		return
	}
	cell := editor.cell(x, y)
	if layer&2 != 0 && tile == cell.Lower.TileIndex {
		return
	}
	if (layer&1 == 0 || tile != cell.Upper.TileIndex) && brush != nil {
		brush.edgeVariant = uint32(edgeVariation)
		editor.applyBrush_51DA70(x, y, brush, layer, 1)
	}
}

func paintMapgenSubtile_544310(position *mapgenWaypointPoint,
	place func(int32, int32, int32, int32, *mapgenFloorBrush) int32) int32 {
	return legacyMapgenFloorEditor(nil).paintSubtile_544310(position, place)
}

func (editor mapgenFloorEditor) paintSubtile_544310(position *mapgenWaypointPoint,
	place func(int32, int32, int32, int32, *mapgenFloorBrush) int32) int32 {
	state := editor.brush
	state.BrushMode = 1
	brush := editor.selectedEdgeBrush()
	brush.anchorX, brush.anchorY = -1, -1
	x, y, dx, dy := mapgenTileGridPosition(loadX87Float32(float32(position.x)), loadX87Float32(float32(position.y)))
	var selected *mapgenFloorBrush
	if brush.tileID != 255 {
		selected = &brush
	}
	result := place(x, y, dx, dy, selected)
	state.BrushMode = 0
	return result
}
