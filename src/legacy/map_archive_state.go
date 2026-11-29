package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type mapArchiveState struct {
	archiveRecords       unsafe.Pointer
	archiveRecordCount   uint32
	objectsPlaced        uint32
	selectedArchiveIndex uint32
	mergeWalls           uint32
	repeatWalls          uint32
	itemSetTemplate      uint32
	hallTrackingHead     uint32
	roomHead             uint32
	farthestRoom         uint32
	roomRankWord         uint32
	objectRecordHead     uint32
	objectRecordCursor   uint32
	northPrefab          uint32
}

var mapArchive, _ = alloc.New(mapArchiveState{})

func Set_dword_5d4594_1599644(v int) {
	mapArchive.objectsPlaced = uint32(v)
}
