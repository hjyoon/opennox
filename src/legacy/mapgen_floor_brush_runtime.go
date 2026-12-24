package legacy

import (
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func mapgenFloorCellState(column, row int32) *worldTileCell411160 {
	return mapgenFloorCellForWorld(activeFloorWorld(), column, row)
}

func (editor mapgenFloorEditor) cell(column, row int32) *worldTileCell411160 {
	return mapgenFloorCellForWorld(editor.world, column, row)
}

func mapgenFloorCellForWorld(world *server.Server, column, row int32) *worldTileCell411160 {
	if world != nil {
		return &world.Floor.Columns()[column][row]
	}
	return worldTileCellInRow(worldTileRow411160(worldOwnerStorage.floorTileRows_85B7C0, column), row)
}

type mapgenFloorPaintLayer struct {
	fields   *floorTileFields
	subtiles **tileListNativeNode411350
}

func mapgenFloorLayerForPaint(cell *worldTileCell411160, layer int32) mapgenFloorPaintLayer {
	if layer == floorMapLowerLayer {
		return mapgenFloorPaintLayer{fields: &cell.Lower, subtiles: &cell.LowerEdges}
	}
	return mapgenFloorPaintLayer{fields: &cell.Upper, subtiles: &cell.UpperEdges}
}

func (editor mapgenFloorEditor) brushVariant_51DA97(brush *mapgenFloorBrush, column, row, layer int32) int32 {
	if brush.anchorMode != 0 && brush.anchorLayer == 0 {
		brush.anchorX, brush.anchorY, brush.anchorLayer = column, row, uint8(layer)
		return 0
	}
	parity := int32(bool2int(layer != floorMapUpperLayer))
	if brush.anchorMode != 0 {
		column -= brush.anchorX
		row -= brush.anchorY
		switch {
		case int32(brush.anchorLayer) == layer:
			parity = 0
		case brush.anchorLayer == floorMapUpperLayer:
			parity = 1
		default:
			parity = -1
		}
	}
	def := &floorTileDefinitionsInWorld(editor.world).Definitions[brush.tileID]
	width, height := int32(def.VariantColumns), int32(def.VariantRows)
	variantColumn, variantRow := (row+column)%width, (parity+row-column)%height
	if variantColumn < 0 {
		variantColumn += width
	}
	if variantRow < 0 {
		variantRow += height
	}
	if editor.brush.VariantMode == 1 {
		return int32(editor.brush.SelectedVariant)
	}
	return variantColumn + variantRow*width
}

func applyMapgenFloorBrush_51DA70(x, y int32, brush *mapgenFloorBrush, layer, merge int32) int32 {
	return legacyMapgenFloorEditor(activeFloorWorld()).applyBrush_51DA70(x, y, brush, layer, merge)
}

func (editor mapgenFloorEditor) applyBrush_51DA70(x, y int32, brush *mapgenFloorBrush, layer, merge int32) int32 {
	world := editor.world
	tileIndex, tileVariant := int32(emptyFloorPaintIndex), int32(0)
	if brush != nil {
		tileIndex = int32(brush.tileID)
		tileVariant = editor.brushVariant_51DA97(brush, x, y, layer)
	}
	if layer != floorMapUpperLayer && layer != floorMapLowerLayer {
		return 0
	}
	cell := mapgenFloorCellForWorld(world, x, y)
	paintLayer := mapgenFloorLayerForPaint(cell, layer)
	if editor.brush.BrushMode == 1 {
		paint := mapgenFloorSubtilePaint{tileIndex: tileIndex, tileVariant: tileVariant, edgeIndex: emptyFloorPaintIndex}
		if brush != nil {
			paint.edgeIndex, paint.edgeVariant = int32(brush.edgeID), int32(brush.edgeVariant)
		}
		changed := editMapgenFloorSubtiles_543C50(paintLayer.fields.TileIndex, paintLayer.subtiles, paint, merge != 0, world)
		if changed != 0 {
			floorCache.valid = false
		}
		return changed
	}
	if paintLayer.fields.TileIndex == tileIndex && paintLayer.fields.TileVariant == tileVariant {
		return 0
	}
	floorCache.valid = false
	paintLayer.fields.TileIndex, paintLayer.fields.TileVariant = tileIndex, tileVariant
	if tileIndex == emptyFloorPaintIndex {
		floorSubtileFreeListInWorld(world).PutList(paintLayer.subtiles)
	}
	bit := uint8(layer)
	if brush != nil {
		cell.LayerFlags |= bit
	} else {
		cell.LayerFlags &^= bit
	}
	return 1
}

const (
	emptyFloorPaintIndex              = 255
	mapgenFloorEdgeSelectorCount      = 12
	mapgenFloorEdgeMergeOffset_5CC070 = 0x5CC070 - 0x587000
)

type mapgenFloorSubtilePaint struct {
	tileIndex, tileVariant int32
	edgeIndex, edgeVariant int32 // The incoming edge variant is a selector in merge mode.
}

func (paint mapgenFloorSubtilePaint) matches(node *tileListNativeNode411350) bool {
	return node.TileIndex == paint.tileIndex && node.TileVariant == paint.tileVariant && node.EdgeIndex == paint.edgeIndex
}

func editMapgenFloorSubtiles_543C50(baseTile int32, head **tileListNativeNode411350, paint mapgenFloorSubtilePaint, mergeEdges bool, world *server.Server) int32 {
	resolve := func(edgeIndex, selector int32) int32 {
		return resolveMapgenFloorEdgeVariant(edgeIndex, selector, commonRandomInt, world)
	}
	merge := func(node *tileListNativeNode411350, selector int32) bool {
		return mergeMapgenFloorSubtileEdge(node, selector, resolve, world)
	}
	return editMapgenFloorSubtiles(baseTile, head, paint, mergeEdges, resolve, merge, world)
}

func editMapgenFloorSubtiles(baseTile int32, head **tileListNativeNode411350, paint mapgenFloorSubtilePaint, mergeEdges bool,
	resolveVariant func(edgeIndex, selector int32) int32, mergeEdge func(node *tileListNativeNode411350, selector int32) bool, world *server.Server) int32 {
	link := head
	if paint.tileIndex == emptyFloorPaintIndex || paint.edgeIndex == emptyFloorPaintIndex {
		for *link != nil && (*link).Next != nil {
			link = &(*link).Next
		}
		if *link != nil {
			floorSubtileFreeListInWorld(world).Put(*link)
			*link = nil
		}
		return 1
	}
	if baseTile == emptyFloorPaintIndex {
		return 1
	}

	merged := false
	for node := *link; node != nil; node = *link {
		if paint.matches(node) {
			switch {
			case mergeEdges:
				if mergeEdge(node, paint.edgeVariant) {
					merged = true
				}
			case node.EdgeVariant == paint.edgeVariant:
				return 0
			}
		}
		link = &node.Next
	}
	if merged {
		coalesceMapgenFloorSubtiles(head, paint, mergeEdge, world)
		return 1
	}
	if mergeEdges {
		paint.edgeVariant = resolveVariant(paint.edgeIndex, paint.edgeVariant)
	}
	*link = newFloorSubtileInWorld(world, floorTileFields{
		TileIndex: paint.tileIndex, TileVariant: paint.tileVariant,
		EdgeIndex: paint.edgeIndex, EdgeVariant: paint.edgeVariant,
	})
	return 1
}

func coalesceMapgenFloorSubtiles(head **tileListNativeNode411350, paint mapgenFloorSubtilePaint,
	mergeEdge func(node *tileListNativeNode411350, selector int32) bool, world *server.Server) {
	for {
		removed := false
		for node := *head; node != nil; node = node.Next {
			if !paint.matches(node) {
				continue
			}
			link := &node.Next
			for other := *link; other != nil; other = *link {
				if paint.matches(other) && mergeEdge(node, floorEdgeSelectorInWorld_411490(world, other.EdgeIndex, other.EdgeVariant)) {
					removed = true
					*link = other.Next
					floorSubtileFreeListInWorld(world).Put(other)
				} else {
					link = &other.Next
				}
			}
		}
		// Retry earlier pairs with the variants produced during this pass.
		if !removed {
			return
		}
	}
}

func mergeMapgenFloorSubtileEdge_543E60(node *tileListNativeNode411350, selector int32) bool {
	return mergeMapgenFloorSubtileEdge(node, selector, resolveMapgenFloorEdgeVariant_543EB0, nil)
}

func mergeMapgenFloorSubtileEdge(node *tileListNativeNode411350, selector int32, resolveVariant func(edgeIndex, selector int32) int32, world *server.Server) bool {
	currentSelector := floorEdgeSelectorInWorld_411490(world, node.EdgeIndex, node.EdgeVariant)
	index := selector + mapgenFloorEdgeSelectorCount*currentSelector
	mergedSelector := memmap.Uint32(0x587000, uintptr(mapgenFloorEdgeMergeOffset_5CC070+4*index))
	if mergedSelector == emptyFloorPaintIndex {
		return false
	}
	if variant := resolveVariant(node.EdgeIndex, int32(mergedSelector)); variant != node.EdgeVariant {
		node.EdgeVariant = variant
	}
	return true
}

func resolveMapgenFloorEdgeVariant_543EB0(edgeIndex, selector int32) int32 {
	return resolveMapgenFloorEdgeVariant(edgeIndex, selector, commonRandomInt, nil)
}

func resolveMapgenFloorEdgeVariant(edgeIndex, selector int32, randomInt func(minimum, maximum int32) int32, world *server.Server) int32 {
	x, y, ok := floorEdgeExtentsInWorld(world, edgeIndex)
	if !ok {
		size := memmap.Slice(0x85B3FC, uintptr(floorEdgeVariantExtentOffset_862414+floorEdgeDefinitionSizePE32*edgeIndex))[:2]
		x, y = size[0], size[1]
	}
	extentX, extentY := int32(x), int32(y)
	if (extentX == 3 && extentY == 3) || selector == 0 {
		return selector
	}
	switch selector {
	case 1:
		return randomInt(1, extentX-2)
	case 2:
		return extentX - 1
	case 3:
		return extentX + 2*randomInt(0, extentY-3)
	case 4:
		return extentX + 2*randomInt(0, extentY-3) + 1
	case 5:
		return extentX + 2*extentY - 4
	case 6:
		return randomInt(1, extentX-2) + extentX + 2*extentY - 4
	case 7:
		return 2*(extentX+extentY) - 5
	default:
		return selector + (2*(extentX+extentY) - mapgenFloorEdgeSelectorCount)
	}
}
