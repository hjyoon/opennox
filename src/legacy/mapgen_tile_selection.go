package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	mapgenTileStateBase               = 0x973F18
	mapgenSelectedTileOffset_97CB60   = 0x97CB60 - mapgenTileStateBase
	mapgenVariantModeOffset_97CB64    = 0x97CB64 - mapgenTileStateBase
	mapgenNoneTileExtentOffset_866ED8 = 0x866ED8 - 0x85B3FC
)

// equalMapgenResourceNames_407B00 matches the original C-locale byte comparison.
func equalMapgenResourceNames_407B00(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		x, y := a[i], b[i]
		if x >= 'A' && x <= 'Z' {
			x += 'a' - 'A'
		}
		if y >= 'A' && y <= 'Z' {
			y += 'a' - 'A'
		}
		if x != y {
			return false
		}
	}
	return true
}

func selectMapgenTileByName_51D4D0(name *byte) int32 {
	return selectMapgenTileByNameInWorld_51D4D0(nil, name)
}

func selectMapgenTileByNameInWorld_51D4D0(world *server.Server, name *byte) int32 {
	return mapgenFloorEditorInWorld(world).selectTileByName_51D4D0(name)
}

func (editor mapgenFloorEditor) selectTileByName_51D4D0(name *byte) int32 {
	selected := &editor.brush.SelectedTile
	if name == nil {
		*selected = 0
		return 0
	}
	text := alloc.GoString(name)
	matched := false
	definitions := &floorTileDefinitionsInWorld(editor.world).Definitions
	for i := range definitions {
		def := &definitions[i]
		if equalMapgenResourceNames_407B00(def.Name(), text) {
			*selected = uint32(i)
			matched = true
		}
	}
	if equalMapgenResourceNames_407B00(text, "NONE") {
		*selected = emptyFloorPaintIndex
		return 1
	}
	if matched {
		return 1
	}
	*selected = 0
	return 0
}

func selectMapgenTile_51D540(index int32) int32 {
	return mapgenFloorEditorInWorld(nil).selectTile_51D540(index)
}

func (editor mapgenFloorEditor) selectTile_51D540(index int32) int32 {
	selected := &editor.brush.SelectedTile
	if index < 0 || index >= server.FloorTileDefinitionLimit {
		*selected = 0
		return 0
	}
	*selected = uint32(index)
	return 1
}

func selectMapgenTileVariant_51D570(variation int32) int32 {
	return selectMapgenTileVariantInWorld_51D570(nil, variation)
}

func selectMapgenTileVariantInWorld_51D570(world *server.Server, variation int32) int32 {
	return mapgenFloorEditorInWorld(world).selectVariant_51D570(variation)
}

func (editor mapgenFloorEditor) selectVariant_51D570(variation int32) int32 {
	state := editor.brush
	if count, ok := mapgenTileVariantCount(editor.world, state.SelectedTile); ok && variation < count {
		state.SelectedVariant = uint32(variation)
		return 1
	}
	state.SelectedVariant = 0
	return 0
}

func mapgenTileVariantCount(world *server.Server, index uint32) (int32, bool) {
	if index < server.FloorTileDefinitionLimit {
		def := &floorTileDefinitionsInWorld(world).Definitions[index]
		return int32(def.VariantColumns) * int32(def.VariantRows), true
	}
	if index != emptyFloorPaintIndex {
		return 0, false
	}
	// The NONE selector leaves 255 at 0097CB60. GAME.EXE 0051D582 and
	// 0051D588 still read the extent bytes calculated using that index.
	rows := memmap.Uint8(0x85B3FC, mapgenNoneTileExtentOffset_866ED8+1)
	columns := memmap.Uint8(0x85B3FC, mapgenNoneTileExtentOffset_866ED8)
	return int32(columns) * int32(rows), true
}

func setMapgenVariantMode_51D5C0(mode int32) int32 {
	return mapgenFloorEditorInWorld(nil).setVariantMode_51D5C0(mode)
}

func (editor mapgenFloorEditor) setVariantMode_51D5C0(mode int32) int32 {
	if mode != 0 && mode != 1 {
		return 0
	}
	editor.brush.VariantMode = uint32(mode)
	return 1
}

func findMapgenFloorEdge_543FB0(name *byte, world *server.Server) int32 {
	if name == nil {
		return -1
	}
	edges := floorEdgeCatalogInWorld(world)
	text := alloc.GoString(name)
	for i := int32(0); i < int32(*edges.count); i++ {
		var definition *server.FloorEdgeDefinition
		if world == nil {
			definition = floorEdgeDefinitionAt_8623E0(uint32(i))
		} else {
			definition = &edges.definitions[i]
		}
		if alloc.GoString(&definition.Name[0]) == text {
			return i
		}
	}
	return -1
}

func selectMapgenFloorEdgeByName_544020(name *byte, world *server.Server) int32 {
	return mapgenFloorEditorInWorld(world).selectEdgeByName_544020(name)
}

func (editor mapgenFloorEditor) selectEdgeByName_544020(name *byte) int32 {
	*editor.edgeActive = 0
	if name == nil {
		// Q23: keep the initial reset but avoid the null read at 00407B20.
		return 0
	}
	if compareLegacyStringBytes(unsafe.Pointer(alloc.InternCString("NONE")), unsafe.Pointer(name), -1) == 0 {
		editor.brush.EdgeTile = emptyFloorPaintIndex
		return 1
	}
	return editor.selectEdge_544070(findMapgenFloorEdge_543FB0(name, editor.world))
}

func selectMapgenFloorEdge_544070(index int32, world *server.Server) int32 {
	return mapgenFloorEditorInWorld(world).selectEdge_544070(index)
}

func (editor mapgenFloorEditor) selectEdge_544070(index int32) int32 {
	if index < 0 || index >= int32(*floorEdgeCatalogInWorld(editor.world).count) {
		return 0
	}
	editor.brush.EdgeTile = uint32(index)
	*editor.edgeActive = 1
	return 1
}

func selectMapgenFloorEdgeVariant_5440A0(variation int32, world *server.Server) int32 {
	return mapgenFloorEditorInWorld(world).selectEdgeVariant_5440A0(variation)
}

func (editor mapgenFloorEditor) selectEdgeVariant_5440A0(variation int32) int32 {
	if *editor.edgeActive == 0 {
		return 1
	}
	if int32(editor.brush.EdgeTile) == -1 || variation < 0 {
		return 0
	}
	// The original uses the incoming variation, reaching FLOR at index 64.
	world := editor.world
	var count uint16
	switch {
	case world == nil || variation >= server.FloorEdgeDefinitionLimit+server.FloorTileDefinitionLimit:
		count = binary.LittleEndian.Uint16(thingEdgeBytes411850(uint32(variation), floorEdgeVariantCountOffset_86240C, 2))
	case variation < server.FloorEdgeDefinitionLimit:
		count = binary.LittleEndian.Uint16(world.FloorEdges.Definitions[variation].VariantCount[:])
	default:
		count = world.FloorTiles.Definitions[variation-server.FloorEdgeDefinitionLimit].VariantCount
	}
	if variation >= int32(count) {
		return 0
	}
	editor.brush.EdgeVariation = uint32(variation)
	return 1
}
