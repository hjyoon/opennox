package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func mapgenFloorCellState(x, y int32) *worldTileCell411160 {
	row := worldTileRow411160(*(*unsafe.Pointer)(worldTileHeadCell411160()), x)
	return (*worldTileCell411160)(unsafe.Add(row, uintptr(y)*unsafe.Sizeof(worldTileCell411160{})))
}

func mapgenBrushVariation(brush *mapgenFloorBrush, x, y, layer int32) int32 {
	if brush.pattern != 0 && brush.kind == 0 {
		brush.anchorX, brush.anchorY, brush.kind = x, y, uint8(layer)
		return 0
	}
	parity := int32(bool2int(layer != 1))
	if brush.pattern != 0 {
		x -= brush.anchorX
		y -= brush.anchorY
		switch {
		case int32(brush.kind) == layer:
			parity = 0
		case brush.kind == 1:
			parity = 1
		default:
			parity = -1
		}
	}
	def := &floorTileStorage.definitions[brush.tileID]
	width, height := int32(def.VariantColumns), int32(def.VariantRows)
	column, row := (y+x)%width, (parity+y-x)%height
	if column < 0 {
		column += width
	}
	if row < 0 {
		row += height
	}
	if memmap.Uint32(mapgenTileStateBase, mapgenVariantModeOffset_97CB64) == 1 {
		return int32(legacyWords.mapgenSelectedVariant_97CB68)
	}
	return int32(column + row*width)
}

func applyMapgenFloorBrush(x, y int32, brush *mapgenFloorBrush, layer, merge int32) int32 {
	tile, variation := int32(255), int32(0)
	if brush != nil {
		tile = int32(brush.tileID)
		variation = mapgenBrushVariation(brush, x, y, layer)
	}
	if layer != 1 && layer != 2 {
		return 0
	}
	cell := mapgenFloorCellState(x, y)
	baseTile, baseVariation, head := &cell.UpperTileIndex, &cell.UpperVariantIndex, &cell.UpperEdges
	if layer == 2 {
		baseTile, baseVariation, head = &cell.LowerTileIndex, &cell.LowerVariantIndex, &cell.LowerEdges
	}
	if floorEditorState.brushMode == 1 {
		edge, edgeVariation := int32(255), int32(0)
		if brush != nil {
			edge, edgeVariation = int32(brush.edgeID), int32(brush.edgeVariation)
		}
		changed := applyMapgenSubtile(uint32(*baseTile), head, tile, variation, edge, edgeVariation, merge)
		if changed != 0 {
			floorCache.valid = false
		}
		return changed
	}
	if *baseTile == tile && *baseVariation == variation {
		return 0
	}
	floorCache.valid = false
	*baseTile, *baseVariation = tile, variation
	if tile == 255 {
		freeFloorSubtiles(head)
	}
	bit := uint8(layer)
	if brush != nil {
		cell.LayerFlags |= bit
	} else {
		cell.LayerFlags &^= bit
	}
	return 1
}

func sameFloorSubtile(node *tileListNativeNode411350, tile, variation, edge int32) bool {
	return node.TileIndex == tile && node.TileVariant == variation && node.EdgeIndex == edge
}

func applyMapgenSubtile(baseTile uint32, head **tileListNativeNode411350, tile, variation, edge, edgeVariation, merge int32) int32 {
	link := head
	if tile == 255 || edge == 255 {
		for *link != nil && (*link).Next != nil {
			link = &(*link).Next
		}
		if *link != nil {
			freeFloorSubtile(*link)
			*link = nil
		}
		return 1
	}
	if baseTile == 255 {
		return 1
	}
	if merge == 0 {
		for node := *link; node != nil; node = *link {
			if sameFloorSubtile(node, tile, variation, edge) && node.EdgeVariant == edgeVariation {
				return 0
			}
			link = &node.Next
		}
		*link = newFloorSubtile(tile, variation, edge, edgeVariation)
		return 1
	}

	matched := false
	for node := *link; node != nil; node = *link {
		if sameFloorSubtile(node, tile, variation, edge) && mergeMapgenSubtileVariation(node, edgeVariation) != 0 {
			matched = true
		}
		link = &node.Next
	}
	if !matched {
		mapped := mapgenEdgeVariation(edge, edgeVariation)
		*link = newFloorSubtile(tile, variation, edge, mapped)
		return 1
	}
	for removed := true; removed; {
		removed = false
		for node := *head; node != nil; node = node.Next {
			if !sameFloorSubtile(node, tile, variation, edge) {
				continue
			}
			link = &node.Next
			for other := *link; other != nil; other = *link {
				if sameFloorSubtile(other, tile, variation, edge) && mergeMapgenSubtileVariation(node, floorEdgeSelector_411490(other.EdgeIndex, other.EdgeVariant)) != 0 {
					removed = true
					*link = other.Next
					freeFloorSubtile(other)
				} else {
					link = &other.Next
				}
			}
		}
	}
	return 1
}

func mergeMapgenSubtileVariation(node *tileListNativeNode411350, edgeVariation int32) int32 {
	index := edgeVariation + 12*floorEdgeSelector_411490(node.EdgeIndex, node.EdgeVariant)
	variation := memmap.Uint32(0x587000, uintptr(282736+4*index))
	if variation == 255 {
		return 0
	}
	if mapped := mapgenEdgeVariation(node.EdgeIndex, int32(variation)); mapped != node.EdgeVariant {
		node.EdgeVariant = mapped
	}
	return 1
}

func mapgenEdgeVariation(edge, variation int32) int32 {
	size := memmap.Slice(0x85B3FC, uintptr(floorEdgeVariantExtentOffset_862414+floorEdgeDefinitionSizePE32*edge))[:2]
	x, y := int32(size[0]), int32(size[1])
	if x == 3 && y == 3 || variation == 0 {
		return variation
	}
	switch variation {
	case 1:
		return int32(commonRandomInt(1, x-2))
	case 2:
		return int32(x - 1)
	case 3:
		return int32(x + 2*commonRandomInt(0, y-3))
	case 4:
		return int32(x + 2*commonRandomInt(0, y-3) + 1)
	case 5:
		return int32(x + 2*y - 4)
	case 6:
		return int32(commonRandomInt(1, x-2) + x + 2*y - 4)
	case 7:
		return int32(2*(x+y) - 5)
	default:
		return variation + int32(2*(x+y)-12)
	}
}
