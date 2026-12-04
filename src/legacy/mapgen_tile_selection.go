package legacy

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	mapgenTileStateBase  = 0x973F18
	mapgenTileIDOffset   = 35912
	mapgenTileModeOffset = 35916
	floorEdgeNameOffset  = 28644
	floorEdgeVariations  = 28688
)

func mapgenTileNamesEqual(a, b string) bool {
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

func selectMapgenTileByName(name *byte) int32 {
	selected := memmap.PtrUint32(mapgenTileStateBase, mapgenTileIDOffset)
	if name == nil {
		*selected = 0
		return 0
	}
	text := alloc.GoString(name)
	matched := false
	for i := range floorTileStorage.definitions {
		def := &floorTileStorage.definitions[i]
		if mapgenTileNamesEqual(def.Name(), text) {
			*selected = uint32(i)
			matched = true
		}
	}
	if mapgenTileNamesEqual(text, "NONE") {
		*selected = 255
		return 1
	}
	if matched {
		return 1
	}
	*selected = 0
	return 0
}

func selectMapgenTile(index int32) int32 {
	selected := memmap.PtrUint32(mapgenTileStateBase, mapgenTileIDOffset)
	if index < 0 || index >= int32(len(floorTileStorage.definitions)) {
		*selected = 0
		return 0
	}
	*selected = uint32(index)
	return 1
}

func selectMapgenTileVariation(variation int32) int32 {
	index := memmap.Uint32(mapgenTileStateBase, mapgenTileIDOffset)
	// The name selector can leave the NONE sentinel in this slot.
	if index < uint32(len(floorTileStorage.definitions)) {
		def := &floorTileStorage.definitions[index]
		if variation < int32(def.VariantColumns)*int32(def.VariantRows) {
			legacyWords.dword_5d4594_3835348 = legacyUint32(variation)
			return 1
		}
	}
	legacyWords.dword_5d4594_3835348 = 0
	return 0
}

func setMapgenTileMode(mode int32) int32 {
	if mode != 0 && mode != 1 {
		return 0
	}
	*memmap.PtrUint32(mapgenTileStateBase, mapgenTileModeOffset) = uint32(mode)
	return 1
}

func findMapgenFloorEdge(name *byte) int32 {
	count := int32(*thingEdgeCountCell411850())
	if name == nil || count <= 0 {
		return -1
	}
	text := alloc.GoString(name)
	for i := int32(0); i < count; i++ {
		record := thingEdgeBytes411850(uint32(i), floorEdgeNameOffset, 1)
		if alloc.GoString(&record[0]) == text {
			return i
		}
	}
	return -1
}

func selectMapgenFloorEdgeByName(name *byte) int32 {
	floorEditorState.selectedEdge = 0
	if compareLegacyStringBytes(unsafe.Pointer(alloc.InternCString("NONE")), unsafe.Pointer(name), -1) == 0 {
		floorEditorState.edgeTile = 255
		return 1
	}
	return selectMapgenFloorEdge(findMapgenFloorEdge(name))
}

func selectMapgenFloorEdge(index int32) int32 {
	if index < 0 || index >= int32(*thingEdgeCountCell411850()) {
		return 0
	}
	floorEditorState.edgeTile = uint32(index)
	floorEditorState.selectedEdge = 1
	return 1
}

func selectMapgenFloorEdgeVariation(variation int32) int32 {
	if floorEditorState.selectedEdge == 0 {
		return 1
	}
	if int32(floorEditorState.edgeTile) == -1 || variation < 0 {
		return 0
	}
	// The original indexes the variation limit with the incoming value.
	count := binary.LittleEndian.Uint16(thingEdgeBytes411850(uint32(variation), floorEdgeVariations, 2))
	if variation >= int32(count) {
		return 0
	}
	floorEditorState.edgeVariation = uint32(variation)
	return 1
}
