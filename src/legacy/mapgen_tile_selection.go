package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	mapgenTileStateBase             = 0x973F18
	mapgenSelectedTileOffset_97CB60 = 35912
	mapgenVariantModeOffset_97CB64  = 35916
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
	selected := memmap.PtrUint32(mapgenTileStateBase, mapgenSelectedTileOffset_97CB60)
	if name == nil {
		*selected = 0
		return 0
	}
	text := alloc.GoString(name)
	matched := false
	for i := range floorTileStorage.definitions {
		def := &floorTileStorage.definitions[i]
		if equalMapgenResourceNames_407B00(def.Name(), text) {
			*selected = uint32(i)
			matched = true
		}
	}
	if equalMapgenResourceNames_407B00(text, "NONE") {
		*selected = 255
		return 1
	}
	if matched {
		return 1
	}
	*selected = 0
	return 0
}

func selectMapgenTile_51D540(index int32) int32 {
	selected := memmap.PtrUint32(mapgenTileStateBase, mapgenSelectedTileOffset_97CB60)
	if index < 0 || index >= int32(len(floorTileStorage.definitions)) {
		*selected = 0
		return 0
	}
	*selected = uint32(index)
	return 1
}

func selectMapgenTileVariant_51D570(variation int32) int32 {
	index := memmap.Uint32(mapgenTileStateBase, mapgenSelectedTileOffset_97CB60)
	// The name selector can leave the NONE sentinel in this slot.
	if index < uint32(len(floorTileStorage.definitions)) {
		def := &floorTileStorage.definitions[index]
		if variation < int32(def.VariantColumns)*int32(def.VariantRows) {
			legacyWords.mapgenSelectedVariant_97CB68 = legacyUint32(variation)
			return 1
		}
	}
	legacyWords.mapgenSelectedVariant_97CB68 = 0
	return 0
}

func setMapgenVariantMode_51D5C0(mode int32) int32 {
	if mode != 0 && mode != 1 {
		return 0
	}
	*memmap.PtrUint32(mapgenTileStateBase, mapgenVariantModeOffset_97CB64) = uint32(mode)
	return 1
}

func findMapgenFloorEdge_543FB0(name *byte) int32 {
	count := int32(*thingEdgeCountCell411850())
	if name == nil || count <= 0 {
		return -1
	}
	text := alloc.GoString(name)
	for i := int32(0); i < count; i++ {
		record := thingEdgeBytes411850(uint32(i), floorEdgeDefinitionsOffset_8623E0, 1)
		if alloc.GoString(&record[0]) == text {
			return i
		}
	}
	return -1
}

func selectMapgenFloorEdgeByName_544020(name *byte) int32 {
	floorEditorState.selectedEdge = 0
	if compareLegacyStringBytes(unsafe.Pointer(alloc.InternCString("NONE")), unsafe.Pointer(name), -1) == 0 {
		floorEditorState.edgeTile = 255
		return 1
	}
	return selectMapgenFloorEdge_544070(findMapgenFloorEdge_543FB0(name))
}

func selectMapgenFloorEdge_544070(index int32) int32 {
	if index < 0 || index >= int32(*thingEdgeCountCell411850()) {
		return 0
	}
	floorEditorState.edgeTile = uint32(index)
	floorEditorState.selectedEdge = 1
	return 1
}

func selectMapgenFloorEdgeVariant_5440A0(variation int32) int32 {
	if floorEditorState.selectedEdge == 0 {
		return 1
	}
	if int32(floorEditorState.edgeTile) == -1 || variation < 0 {
		return 0
	}
	// The original indexes the variation limit with the incoming value.
	count := binary.LittleEndian.Uint16(thingEdgeBytes411850(uint32(variation), floorEdgeVariantCountOffset_86240C, 2))
	if variation >= int32(count) {
		return 0
	}
	floorEditorState.edgeVariation = uint32(variation)
	return 1
}
