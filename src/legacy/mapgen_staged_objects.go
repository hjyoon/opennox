package legacy

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

func mapgenStagedArchiveReady() bool {
	return mapgenStagedArchiveReadyInWorld(nil)
}

func mapgenStagedArchiveReadyInWorld(world *server.Server) bool {
	selected := selectedMapgenArchiveIndex(world)
	if world != nil {
		stage := &world.MapgenStaging
		return stage.Loaded && stage.ArchiveIndex == selected && stage.PlacementFlag != 1
	}
	loaded := mapStaging.loadedArchiveIndex
	return loaded == selected && int32(loaded) != -1 && mapStaging.placementFlag != 1
}

func firstMapgenStagedObject_504980() *server.Object {
	return firstMapgenStagedObjectInWorld(nil)
}

func firstMapgenStagedObjectInWorld(world *server.Server) *server.Object {
	if !mapgenStagedArchiveReadyInWorld(world) && loadMapgenAreaRecordInWorld_503830(int32(selectedMapgenArchiveIndex(world)), world) == 0 {
		return nil
	}
	if node := *stagedObjectHeadInWorld(world); node != nil {
		return node.Object
	}
	return nil
}

func nextMapgenStagedObject_5049C0(object *server.Object) *server.Object {
	if object == nil {
		return nil
	}
	return object.ObjNext
}

func nextMapgenStagedObjectNode_5049E0(node *mapStagedObject) *mapStagedObject {
	if node == nil {
		return nil
	}
	return node.Next
}

func positionMapgenStagedObject503EC0(unit *server.Object, out *mapgenWorldPoint) bool {
	return positionMapgenStagedObjectInWorld_503EC0(unit, out, nil)
}

func positionMapgenStagedObjectInWorld_503EC0(unit *server.Object, out *mapgenWorldPoint, world *server.Server) bool {
	if !mapgenStagedArchiveReadyInWorld(world) {
		return false
	}
	west := stagedMapBoundsInWorld(world).West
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
	for node := head; node != nil; node = node.Next {
		unit := node.Object
		translateMapgenStagedPosition(&unit.WorldPosition, delta)
		create(unit, unit.WorldPosition)
		node.Object.ObjFlags |= object.FlagMarked
	}
	return 1
}

func placeMapgenStagedObjects(deltaX, deltaY int32) int32 {
	return placeMapgenStagedObjectsInWorld_504910(deltaX, deltaY, nil)
}

func placeMapgenStagedObjectsInWorld_504910(deltaX, deltaY int32, world *server.Server) int32 {
	head := *stagedObjectHeadInWorld(world)
	if head == nil {
		return 1
	}
	host := serverHostInWorld(world)
	if host == nil {
		return 0
	}
	return mapgenPlaceStagedObjects504910(head, deltaX, deltaY, func(unit *server.Object, position types.Pointf) {
		host.CreateObjectAt(unit, nil, position)
	})
}

func removeMapgenStagedObject(object *server.Object) bool {
	return removeMapgenStagedObjectInWorld(object, nil)
}

func removeMapgenStagedObjectInWorld(object *server.Object, world *server.Server) bool {
	return mapgenRemoveStagedObjectInWorld_504A10(object, func(unit *server.Object) {
		mapgenServerInWorld(world).Objs.FreeObject(unit)
	}, world)
}

func mapgenRemoveStagedObject504A10(object *server.Object, releaseObject func(*server.Object)) bool {
	return mapgenRemoveStagedObjectInWorld_504A10(object, releaseObject, nil)
}

func mapgenRemoveStagedObjectInWorld_504A10(object *server.Object, releaseObject func(*server.Object), world *server.Server) bool {
	if object == nil {
		return false
	}
	head := stagedObjectHeadInWorld(world)
	node := *head
	for node != nil && node.Object != object {
		node = node.Next
	}
	if node == nil {
		return false
	}
	if next := node.Next; next != nil {
		next.Previous = node.Previous
	}
	if previous := node.Previous; previous != nil {
		previous.Next = node.Next
	}
	if node == *head {
		*head = node.Next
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
