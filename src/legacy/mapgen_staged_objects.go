package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func firstMapgenStagedObject() *server.Object {
	loaded := mapStaging.loadedIndex
	ready := loaded == mapArchive.selectedArchiveIndex && int32(loaded) != -1 && mapStaging.tilesPlaced != 1
	if !ready && loadMapgenAreaRecord(int32(mapArchive.selectedArchiveIndex)) == 0 {
		return nil
	}
	if node := mapStaging.objectHead; node != nil {
		return node.object
	}
	return nil
}

func nextMapgenStagedObject(object *server.Object) *server.Object {
	if object == nil {
		return nil
	}
	return object.ObjNext
}

func positionMapgenStagedObject(object *server.Object, out *mapgenWorldPoint) bool {
	if mapStaging.loadedIndex != mapArchive.selectedArchiveIndex || int32(mapStaging.loadedIndex) == -1 || mapStaging.tilesPlaced == 1 {
		return false
	}
	origin := mapgenWorldPoint{
		x: float32(memmap.Int32(0x5D4594, 1599508)),
		y: float32(memmap.Int32(0x5D4594, 1599512)),
	}
	var fixedOrigin, fixedPosition mapgenWorldPoint
	mapgenInvertWorldCoords(&origin, &fixedOrigin)
	mapgenInvertWorldCoords((*mapgenWorldPoint)(unsafe.Pointer(&object.PosVec)), &fixedPosition)
	out.x = fixedPosition.x - fixedOrigin.x
	out.y = fixedPosition.y - fixedOrigin.y
	return true
}
