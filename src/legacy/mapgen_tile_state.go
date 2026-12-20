package legacy

import (
	"encoding/binary"

	"github.com/opennox/opennox/v1/common/memmap"
)

func mapgenTileInitState() *[72]byte {
	return memmap.PtrT[[72]byte](mapgenTileStateBase, mapgenSelectedTileOffset_97CB60)
}

type mapgenTileStateWord struct {
	offset int
	value  *uint32
}

// These words have separate Go owners. Other words are read and written in the
// packed block, which also serves as the memory returned by the C getter.
func mapgenTileStateWords() [10]mapgenTileStateWord {
	const start = 0x97CB60
	return [10]mapgenTileStateWord{
		{0x97CB68 - start, (*uint32)(&legacyWords.mapgenSelectedVariant_97CB68)},
		{0x97CB6C - start, &floorEditorState.brushMode},
		{0x97CB70 - start, &floorEditorState.edgeTile},
		{0x97CB74 - start, &floorEditorState.edgeVariation},
		{0x97CB78 - start, (*uint32)(&legacyWords.mapgenWallRebuildMode_97CB78)},
		{0x97CB7C - start, &mapArchive.mergeWalls},
		{0x97CB80 - start, &mapArchive.repeatWalls},
		{0x97CB90 - start, &legacyAddressableWords.mapgenSelectedObjectTypeIndex_97CB90},
		{0x97CB94 - start, &legacyAddressableWords.mapgenNextObjectExtent_97CB94},
		{0x97CB98 - start, &mapArchive.selectedArchiveIndex},
	}
}

func snapshotMapgenTileState_4D3C70() [72]byte {
	state := *mapgenTileInitState()
	for _, word := range mapgenTileStateWords() {
		binary.LittleEndian.PutUint32(state[word.offset:], *word.value)
	}
	return state
}

func restoreMapgenTileState_4D3C50(state *[72]byte) {
	current := mapgenTileInitState()
	// GAME.EXE uses forward REP MOVSD. If the source overlaps the packed
	// block, each read sees the words already written by earlier iterations.
	for offset := 0; offset < len(current); offset += 4 {
		value := binary.LittleEndian.Uint32(state[offset:])
		binary.LittleEndian.PutUint32(current[offset:], value)
	}
	for _, word := range mapgenTileStateWords() {
		*word.value = binary.LittleEndian.Uint32(current[word.offset:])
	}
}

func resetMapgenTileState_4D3A04() {
	const start = 0x97CB60
	// GAME.EXE clears the 18 words, then writes the nonzero editor defaults.
	state := [72]byte{
		0x97CB70 - start: emptyFloorPaintIndex,
		0x97CB78 - start: 1,
		0x97CB7C - start: 1,
		0x97CB80 - start: 1,
		0x97CB94 - start: 1,
		0x97CB9C - start: 2,
	}
	binary.LittleEndian.PutUint32(state[0x97CB98-start:], ^uint32(0))
	restoreMapgenTileState_4D3C50(&state)
}
