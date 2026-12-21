package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

func mapgenStagedArchiveReady() bool {
	loaded := mapStaging.loadedArchiveIndex
	return loaded == mapgenTileState_97CB60().selectedArchiveIndex && int32(loaded) != -1 && mapStaging.placementFlag != 1
}

func firstMapgenStagedObject() *server.Object {
	if !mapgenStagedArchiveReady() && loadMapgenAreaRecord(int32(mapgenTileState_97CB60().selectedArchiveIndex)) == 0 {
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

func positionMapgenStagedObject503EC0(unit *server.Object, out *mapgenWorldPoint) bool {
	if !mapgenStagedArchiveReady() {
		return false
	}
	west := stagedMapBounds_75ADA0().West
	originOffset := mapgenStagedTranslation(west.X, west.Y)
	origin := mapgenWorldPoint{x: originOffset.X, y: originOffset.Y}
	position := mapgenWorldPoint{x: unit.WorldPosition.X, y: unit.WorldPosition.Y}
	var fixedOrigin, fixedPosition mapgenWorldPoint
	mapgenInvertWorldCoords_4D3E30(&origin, &fixedOrigin)
	mapgenInvertWorldCoords_4D3E30(&position, &fixedPosition)
	// The inverse transform also clamps the staged object's world position.
	unit.WorldPosition = types.Pointf{X: position.x, Y: position.y}
	out.x = subX87Float32MemoryAndStore(fixedPosition.x, fixedOrigin.x)
	out.y = subX87Float32MemoryAndStore(fixedPosition.y, fixedOrigin.y)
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
	return mapgenRemoveStagedObject504A10(object, func(unit *server.Object) {
		GetServer().S().Objs.FreeObject(unit)
	})
}

func mapgenRemoveStagedObject504A10(object *server.Object, releaseObject func(*server.Object)) bool {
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
	if next := node.next; next != nil {
		next.previous = node.previous
	}
	if previous := node.previous; previous != nil {
		previous.next = node.next
	}
	if node == mapStaging.objectHead {
		mapStaging.objectHead = node.next
	}
	// The object links and the staged node links can differ.
	if next := object.ObjNext; next != nil {
		next.ObjPrev = object.ObjPrev
	}
	if previous := object.ObjPrev; previous != nil {
		previous.ObjNext = object.ObjNext
	}
	releaseObject(object)
	game4SupportFree(unsafe.Pointer(node))
	return true
}
