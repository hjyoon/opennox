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
	selected := &mapgenTileState_97CB60().selectedTile
	if name == nil {
		*selected = 0
		return 0
	}
	text := alloc.GoString(name)
	matched := false
	definitions := &floorTileDefinitionsInWorld(world).Definitions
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
	selected := &mapgenTileState_97CB60().selectedTile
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
	state := mapgenTileState_97CB60()
	if count, ok := mapgenTileVariantCount(world, state.selectedTile); ok && variation < count {
		state.selectedVariant = uint32(variation)
		return 1
	}
	state.selectedVariant = 0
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
	if mode != 0 && mode != 1 {
		return 0
	}
	mapgenTileState_97CB60().variantMode = uint32(mode)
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
	floorEditorState.edgeSelectionActive_8341F0 = 0
	if compareLegacyStringBytes(unsafe.Pointer(alloc.InternCString("NONE")), unsafe.Pointer(name), -1) == 0 {
		mapgenTileState_97CB60().edgeTile = emptyFloorPaintIndex
		return 1
	}
	return selectMapgenFloorEdge_544070(findMapgenFloorEdge_543FB0(name, world), world)
}

func selectMapgenFloorEdge_544070(index int32, world *server.Server) int32 {
	if index < 0 || index >= int32(*floorEdgeCatalogInWorld(world).count) {
		return 0
	}
	mapgenTileState_97CB60().edgeTile = uint32(index)
	floorEditorState.edgeSelectionActive_8341F0 = 1
	return 1
}

func selectMapgenFloorEdgeVariant_5440A0(variation int32, world *server.Server) int32 {
	if floorEditorState.edgeSelectionActive_8341F0 == 0 {
		return 1
	}
	if int32(mapgenTileState_97CB60().edgeTile) == -1 || variation < 0 {
		return 0
	}
	// The original uses the incoming variation, reaching FLOR at index 64.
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
	mapgenTileState_97CB60().edgeVariation = uint32(variation)
	return 1
}
