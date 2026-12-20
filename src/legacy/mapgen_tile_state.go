package legacy

import (
	"encoding/binary"
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

// mapgenTileStatePE32 holds the 18 DWORDs at 0097CB60 that 004D3C50 restores.
type mapgenTileStatePE32 struct {
	selectedTile         uint32          // +0x00
	variantMode          uint32          // +0x04
	selectedVariant      uint32          // +0x08
	brushMode            uint32          // +0x0C
	edgeTile             uint32          // +0x10
	edgeVariation        uint32          // +0x14
	wallRebuildMode      uint32          // +0x18
	mergeWalls           uint32          // +0x1C
	repeatWalls          uint32          // +0x20
	wallBrush            mapgenWallBrush // +0x24 through +0x2F
	selectedObjectType   uint32          // +0x30. Set by 00527957.
	nextObjectExtent     uint32          // +0x34. Set by 00503DA4.
	selectedArchiveIndex uint32          // +0x38
	waypointKind         byte            // +0x3C
	waypointKindHigh     [3]byte         // +0x3D through +0x3F
	waypointAutoLink     uint32          // +0x40
	word_97CBA4          uint32          // +0x44
}

var (
	_ [72]byte   = [unsafe.Sizeof(mapgenTileStatePE32{})]byte{}
	_ [0x04]byte = [unsafe.Offsetof(mapgenTileStatePE32{}.variantMode)]byte{}
	_ [0x18]byte = [unsafe.Offsetof(mapgenTileStatePE32{}.wallRebuildMode)]byte{}
	_ [0x24]byte = [unsafe.Offsetof(mapgenTileStatePE32{}.wallBrush)]byte{}
	_ [0x30]byte = [unsafe.Offsetof(mapgenTileStatePE32{}.selectedObjectType)]byte{}
	_ [0x3C]byte = [unsafe.Offsetof(mapgenTileStatePE32{}.waypointKind)]byte{}
	_ [0x40]byte = [unsafe.Offsetof(mapgenTileStatePE32{}.waypointAutoLink)]byte{}
)

func mapgenTileState_97CB60() *mapgenTileStatePE32 {
	return memmap.PtrT[mapgenTileStatePE32](mapgenTileStateBase, mapgenSelectedTileOffset_97CB60)
}

func (s *mapgenTileStatePE32) bytes() *[72]byte { return (*[72]byte)(unsafe.Pointer(s)) }

func mapgenTileInitState() *[72]byte { return mapgenTileState_97CB60().bytes() }

type mapgenTileStateMirror struct {
	packed *uint32
	live   *uint32
}

// The floor edit and archive C ABI storage share these words with the editor.
func mapgenTileStateMirrors(s *mapgenTileStatePE32) [6]mapgenTileStateMirror {
	return [6]mapgenTileStateMirror{
		{&s.brushMode, &floorEditorState.brushMode},
		{&s.edgeTile, &floorEditorState.edgeTile},
		{&s.edgeVariation, &floorEditorState.edgeVariation},
		{&s.mergeWalls, &mapArchive.mergeWalls},
		{&s.repeatWalls, &mapArchive.repeatWalls},
		{&s.selectedArchiveIndex, &mapArchive.selectedArchiveIndex},
	}
}

func snapshotMapgenTileState_4D3C70() [72]byte {
	state := *mapgenTileState_97CB60()
	for _, word := range mapgenTileStateMirrors(&state) {
		*word.packed = *word.live
	}
	return *state.bytes()
}

func restoreMapgenTileState_4D3C50(state *[72]byte) {
	live := mapgenTileState_97CB60()
	current := live.bytes()
	// GAME.EXE uses forward REP MOVSD. If the source overlaps the packed
	// block, each read sees the words already written by earlier iterations.
	for offset := 0; offset < len(current); offset += 4 {
		value := binary.LittleEndian.Uint32(state[offset:])
		binary.LittleEndian.PutUint32(current[offset:], value)
	}
	for _, word := range mapgenTileStateMirrors(live) {
		*word.live = *word.packed
	}
}

func resetMapgenTileState_4D3A04() {
	// GAME.EXE clears the 18 words, then writes the nonzero editor defaults.
	state := mapgenTileStatePE32{
		edgeTile:             emptyFloorPaintIndex,
		wallRebuildMode:      1,
		mergeWalls:           1,
		repeatWalls:          1,
		nextObjectExtent:     1,
		selectedArchiveIndex: math.MaxUint32,
		waypointKind:         2,
	}
	restoreMapgenTileState_4D3C50(state.bytes())
}
