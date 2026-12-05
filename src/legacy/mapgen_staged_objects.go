package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func firstMapgenStagedObject() *server.Object {
	loaded := mapStaging.loadedArchiveIndex
	ready := loaded == mapArchive.selectedArchiveIndex && int32(loaded) != -1 && mapStaging.placementFlag != 1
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
	if mapStaging.loadedArchiveIndex != mapArchive.selectedArchiveIndex || int32(mapStaging.loadedArchiveIndex) == -1 || mapStaging.placementFlag == 1 {
		return false
	}
	origin := mapgenWorldPoint{
		x: float32(memmap.Int32(0x5D4594, 1599508)),
		y: float32(memmap.Int32(0x5D4594, 1599512)),
	}
	var fixedOrigin, fixedPosition mapgenWorldPoint
	mapgenInvertWorldCoords(&origin, &fixedOrigin)
	mapgenInvertWorldCoords((*mapgenWorldPoint)(unsafe.Pointer(&object.WorldPosition)), &fixedPosition)
	out.x = fixedPosition.x - fixedOrigin.x
	out.y = fixedPosition.y - fixedOrigin.y
	return true
}

func placeMapgenStagedObjects(deltaX, deltaY int32) int32 {
	x, y := float32(deltaX), float32(deltaY)
	for node := mapStaging.objectHead; node != nil; node = node.next {
		object := node.object
		object.WorldPosition.X += x
		object = node.object
		object.WorldPosition.Y += y
		object = node.object
		GetServer().CreateObjectAt(object, nil, object.WorldPosition)
		node.object.ObjFlags |= 0x80000000
	}
	return 1
}

func removeMapgenStagedObject(object *server.Object) bool {
	if object == nil {
		return false
	}
	node := mapStaging.objectHead
	for node != nil && node.object != object {
		node = node.next
	}
	if node == nil {
		return false
	}
	if node.next != nil {
		node.next.previous = node.previous
	}
	if node.previous != nil {
		node.previous.next = node.next
	}
	if node == mapStaging.objectHead {
		mapStaging.objectHead = node.next
	}
	if object.ObjNext != nil {
		object.ObjNext.ObjPrev = object.ObjPrev
	}
	if object.ObjPrev != nil {
		object.ObjPrev.ObjNext = object.ObjNext
	}
	GetServer().S().Objs.FreeObject(object)
	game4SupportFree(unsafe.Pointer(node))
	return true
}
