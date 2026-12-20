package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type mapArchiveState struct {
	archiveRecords            unsafe.Pointer // GAME.EXE 0075ADEC. 00502B69 stores the 76-byte record table pointer.
	archiveRecordCount        uint32         // GAME.EXE 0075AE00. 00502B20 resets it before indexing the archive.
	compiledScriptSize_75AE30 uint32
	selectedArchiveIndex      uint32 // GAME.EXE 0097CB98. 004D3A73 resets it to the missing-index sentinel.
	mergeWalls                uint32 // GAME.EXE 0097CB7C.
	repeatWalls               uint32 // GAME.EXE 0097CB80.
	itemSetTemplate           uint32
	hallTrackingHead          uint32
	startingRoomToken_74EFD8  uint32 // GAME.EXE 004D45D1 reads the room used to begin distance traversal.
	farthestRoom              uint32
	roomRankWord              uint32
	objectRecordHead          uint32
	objectRecordCursor        uint32
	northPrefab               uint32 // GAME.EXE 00833AFC. ExitNorthMarker type index.
}

var mapArchive, _ = alloc.New(mapArchiveState{})

// SetMapCompiledScriptSize_75AE30 records the ScriptObject payload length.
// GAME.EXE writes it at 00505B7C and tests it before prefab script merging at 00503DF8.
func SetMapCompiledScriptSize_75AE30(size int) {
	mapArchive.compiledScriptSize_75AE30 = uint32(size)
}
