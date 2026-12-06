package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type mapStagingState struct {
	loadedArchiveIndex uint32              // GAME.EXE 0075AD8C. The loaded archive record index, reset at 005028E7.
	placementFlag      uint32              // GAME.EXE 0075AD88. 00503DFD sets this after the placement pipeline.
	archiveHandle      unsafe.Pointer      // GAME.EXE 0075ADF4. The open file handle stored at 00502DC6.
	archivePath        unsafe.Pointer      // GAME.EXE 0075ADF8. Archive path buffer allocated at 0050296E.
	stagingPath        unsafe.Pointer      // GAME.EXE 0075ADFC. Staging path buffer allocated at 0050298B.
	objectHead         *mapStagedObject    // GAME.EXE 0075ADC8. Head of staged objects, published at 005048D2.
	wallHead           *mapStagedWall      // GAME.EXE 0075ADC0. Head of staged walls, published at 005042C2.
	waypointHead       *mapStagedWaypoint  // GAME.EXE 0075ADD0. Head of staged waypoints, read during cleanup at 00503F73.
	tileHead           *mapStagedFloorTile // GAME.EXE 0075ADD8. Head of staged floor tiles, published at 005040F5.
}

type mapStagedObject struct {
	object         *server.Object
	next, previous *mapStagedObject
}

type mapStagedWall struct {
	wall           *server.Wall
	next, previous *mapStagedWall
}

type mapStagedWaypoint struct {
	waypoint       *server.Waypoint
	next, previous *mapStagedWaypoint
}

// Archive and list pointers are shared with the C ABI on cgo builds.
var mapStaging, _ = alloc.New(mapStagingState{})

func mapObjectListAdd5048A0(object *server.Object) unsafe.Pointer {
	node := (*mapStagedObject)(game4SupportAllocate(1, unsafe.Sizeof(mapStagedObject{})))
	if node == nil {
		return nil
	}
	node.previous, node.object, node.next = nil, object, mapStaging.objectHead
	if node.next != nil {
		node.next.previous = node
	}
	mapStaging.objectHead = node
	object.ObjPrev = nil
	if node.next != nil {
		object.ObjNext = node.next.object
		node.next.object.ObjPrev = object
	} else {
		object.ObjNext = nil
	}
	return unsafe.Pointer(node)
}

func MapObjectListNodeObject5048A0(node unsafe.Pointer) *server.Object {
	return (*mapStagedObject)(node).object
}

func MapObjectListNodeNext5048A0(node unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer((*mapStagedObject)(node).next)
}

func FreeMapObjectListNode5048A0(node unsafe.Pointer) {
	game4SupportFree(node)
}

func mapStageWall(x, y int8) *mapStagedWall {
	node := (*mapStagedWall)(game4SupportAllocate(1, unsafe.Sizeof(mapStagedWall{})))
	if node == nil {
		return nil
	}
	node.wall = (*server.Wall)(game4SupportAllocate(1, unsafe.Sizeof(server.Wall{})))
	if node.wall == nil {
		game4SupportFree(unsafe.Pointer(node))
		return nil
	}
	node.wall.GridX, node.wall.GridY = byte(x), byte(y)
	node.next = mapStaging.wallHead
	if node.next != nil {
		node.next.previous = node
	}
	mapStaging.wallHead = node
	return node
}

func mapStagedWallAt(x, y int32) *mapStagedWall {
	for node := mapStaging.wallHead; node != nil; node = node.next {
		if int32(node.wall.GridX) == x && int32(node.wall.GridY) == y {
			return node
		}
	}
	return nil
}

func mapStageWaypoint(index int32, pos types.Pointf) *mapStagedWaypoint {
	node := (*mapStagedWaypoint)(game4SupportAllocate(1, unsafe.Sizeof(mapStagedWaypoint{})))
	if node == nil {
		return nil
	}
	node.waypoint = allocateMapgenWaypoint()
	if node.waypoint == nil {
		game4SupportFree(unsafe.Pointer(node))
		return nil
	}
	node.next = mapStaging.waypointHead
	if node.next != nil {
		node.next.previous = node
	}
	mapStaging.waypointHead = node
	node.waypoint.Index = uint32(index)
	node.waypoint.WorldPosition = pos
	node.waypoint.WpPrev = nil
	if node.next != nil {
		node.waypoint.WpNext = node.next.waypoint
		node.next.waypoint.WpPrev = node.waypoint
	} else {
		node.waypoint.WpNext = nil
	}
	return node
}

func FreeMapgenWaypointList503F40(freePayloads bool) {
	for node := mapStaging.waypointHead; node != nil; {
		next := node.next
		if freePayloads && node.waypoint != nil {
			game4SupportFree(unsafe.Pointer(node.waypoint))
		}
		game4SupportFree(unsafe.Pointer(node))
		node = next
	}
	mapStaging.waypointHead = nil
}

func FreeMapgenWallList503F40(freePayloads bool) {
	for node := mapStaging.wallHead; node != nil; {
		next := node.next
		if node.wall != nil {
			if freePayloads && node.wall.WallFlags&wall.FlagSecret != 0 {
				game4SupportFree(node.wall.ServerAttachment)
			}
			game4SupportFree(unsafe.Pointer(node.wall))
		}
		game4SupportFree(unsafe.Pointer(node))
		node = next
	}
	mapStaging.wallHead = nil
}

// adjustMapWaypointPosition_50651D relocates the waypoint from the saved wall
// origin. GAME.EXE PE32 file offset 0x10651D, with binary32 stores at 00506552
// and 00506577.
func adjustMapWaypointPosition_50651D(bounds *[8]int32, pos types.Pointf) types.Pointf {
	sourceColumn := memmap.Int32(0x5D4594, mapWallOriginXOffset_689020)
	sourceRow := memmap.Int32(0x5D4594, mapWallOriginYOffset_689024)
	destinationBounds := mapWallRegionBounds_428170(bounds)
	adjust := func(value float32, sourceCell, destination int32) float32 {
		const waypointOriginBias_583B8C = 11
		offset := legacycrt.Add53TowardZero(float64(value), -float64(wall.GridStep*sourceCell))
		offset = legacycrt.Add53TowardZero(offset, float64(destination))
		offset = legacycrt.Add53TowardZero(offset, -waypointOriginBias_583B8C)
		return legacycrt.Float32TowardZero(offset)
	}
	return types.Ptf(adjust(pos.X, sourceColumn, destinationBounds[0]), adjust(pos.Y, sourceRow, destinationBounds[1]))
}

func GetLoadedMapgenArchiveIndex_75AD8C() uint32 {
	return mapStaging.loadedArchiveIndex
}

func SetLoadedMapgenArchiveIndex_75AD8C(index uint32) {
	mapStaging.loadedArchiveIndex = index
}

func GetMapStagingPlacementFlag_75AD88() int {
	return int(mapStaging.placementFlag)
}

func SetMapStagingPlacementFlag_75AD88(flag int) {
	mapStaging.placementFlag = uint32(flag)
}

func GetMapgenArchivePathBuffer_75ADF8() unsafe.Pointer {
	return mapStaging.archivePath
}

func SetMapgenArchivePathBuffer_75ADF8(path unsafe.Pointer) {
	mapStaging.archivePath = path
}

func GetMapgenStagingPathBuffer_75ADFC() unsafe.Pointer {
	return mapStaging.stagingPath
}

func SetMapgenStagingPathBuffer_75ADFC(path unsafe.Pointer) {
	mapStaging.stagingPath = path
}

func GetStagedMapObjectHead_75ADC8() unsafe.Pointer {
	return unsafe.Pointer(mapStaging.objectHead)
}

func SetStagedMapObjectHead_75ADC8(head unsafe.Pointer) {
	mapStaging.objectHead = (*mapStagedObject)(head)
}

func GetStagedMapWallHead_75ADC0() unsafe.Pointer {
	return unsafe.Pointer(mapStaging.wallHead)
}

func SetStagedMapWallHead_75ADC0(head unsafe.Pointer) {
	mapStaging.wallHead = (*mapStagedWall)(head)
}

func GetStagedMapWaypointHead_75ADD0() unsafe.Pointer {
	return unsafe.Pointer(mapStaging.waypointHead)
}

func SetStagedMapWaypointHead_75ADD0(head unsafe.Pointer) {
	mapStaging.waypointHead = (*mapStagedWaypoint)(head)
}

func GetStagedMapFloorTileHead_75ADD8() unsafe.Pointer {
	return unsafe.Pointer(mapStaging.tileHead)
}

func SetStagedMapFloorTileHead_75ADD8(head unsafe.Pointer) {
	mapStaging.tileHead = (*mapStagedFloorTile)(head)
}
