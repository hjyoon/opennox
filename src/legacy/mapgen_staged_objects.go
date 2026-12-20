package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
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
	corners := stagedMapBounds_75ADA0()
	origin := mapgenWorldPoint{x: float32(corners.West.X), y: float32(corners.West.Y)}
	var fixedOrigin, fixedPosition mapgenWorldPoint
	mapgenInvertWorldCoords(&origin, &fixedOrigin)
	mapgenInvertWorldCoords((*mapgenWorldPoint)(unsafe.Pointer(&object.WorldPosition)), &fixedPosition)
	out.x = fixedPosition.x - fixedOrigin.x
	out.y = fixedPosition.y - fixedOrigin.y
	return true
}

func mapgenStagedTranslation(deltaX, deltaY int32) types.Pointf {
	// GAME.EXE 0050491B and 0050456B store the integer deltas as binary32
	// before adding them to the positions.
	return types.Pointf{
		X: storeFloat32TowardZero(float64(deltaX)),
		Y: storeFloat32TowardZero(float64(deltaY)),
	}
}

func translateMapgenStagedPosition(position *types.Pointf, delta types.Pointf) {
	position.X = addX87Float32MemoryAndStore(delta.X, position.X)
	position.Y = addX87Float32MemoryAndStore(delta.Y, position.Y)
}

func mapgenPlaceStagedObjects504910(head *mapStagedObject, deltaX, deltaY int32, create func(*server.Object, types.Pointf)) int32 {
	delta := mapgenStagedTranslation(deltaX, deltaY)
	for node := head; node != nil; node = node.next {
		unit := node.object
		translateMapgenStagedPosition(&unit.WorldPosition, delta)
		create(unit, unit.WorldPosition)
		node.object.ObjFlags |= object.FlagMarked
	}
	return 1
}

func placeMapgenStagedObjects(deltaX, deltaY int32) int32 {
	return mapgenPlaceStagedObjects504910(mapStaging.objectHead, deltaX, deltaY, func(unit *server.Object, position types.Pointf) {
		GetServer().CreateObjectAt(unit, nil, position)
	})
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
