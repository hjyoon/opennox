package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/libs/wall"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type mapStagingState struct {
	loadedIndex  uint32
	tilesPlaced  uint32
	archive      unsafe.Pointer
	archivePath  unsafe.Pointer
	stagingPath  unsafe.Pointer
	objectHead   *mapStagedObject
	wallHead     *mapStagedWall
	waypointHead *mapStagedWaypoint
	tileHead     *mapStagedFloorTile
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
	node.waypoint.PosVec = pos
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

func mapAdjustStagedWaypoint(bounds *[8]int32, pos types.Pointf) types.Pointf {
	xSize := memmap.Int32(0x5D4594, mapWallOffsetX)
	ySize := memmap.Int32(0x5D4594, mapWallOffsetY)
	origin := mapWallRegionBounds(bounds)
	x := pos.X - float32(23*xSize)
	x = x + float32(origin[0])
	x = x - 11
	y := pos.Y - float32(23*ySize)
	y = y + float32(origin[1])
	y = y - 11
	return types.Ptf(x, y)
}

func Get_dword_5d4594_1599480() uint32 {
	return mapStaging.loadedIndex
}

func Set_dword_5d4594_1599480(v uint32) {
	mapStaging.loadedIndex = v
}

func Get_dword_5d4594_1599476() int {
	return int(mapStaging.tilesPlaced)
}

func Set_dword_5d4594_1599476(v int) {
	mapStaging.tilesPlaced = uint32(v)
}

func Get_dword_5d4594_1599588() unsafe.Pointer {
	return mapStaging.archivePath
}

func Set_dword_5d4594_1599588(v unsafe.Pointer) {
	mapStaging.archivePath = v
}

func Get_dword_5d4594_1599592() unsafe.Pointer {
	return mapStaging.stagingPath
}

func Set_dword_5d4594_1599592(v unsafe.Pointer) {
	mapStaging.stagingPath = v
}

func Get_dword_5d4594_1599540() unsafe.Pointer {
	return unsafe.Pointer(mapStaging.objectHead)
}

func Set_dword_5d4594_1599540(v unsafe.Pointer) {
	mapStaging.objectHead = (*mapStagedObject)(v)
}

func Get_dword_5d4594_1599532() unsafe.Pointer {
	return unsafe.Pointer(mapStaging.wallHead)
}

func Set_dword_5d4594_1599532(v unsafe.Pointer) {
	mapStaging.wallHead = (*mapStagedWall)(v)
}

func Get_dword_5d4594_1599548() unsafe.Pointer {
	return unsafe.Pointer(mapStaging.waypointHead)
}

func Set_dword_5d4594_1599548(v unsafe.Pointer) {
	mapStaging.waypointHead = (*mapStagedWaypoint)(v)
}

func Get_dword_5d4594_1599556() unsafe.Pointer {
	return unsafe.Pointer(mapStaging.tileHead)
}

func Set_dword_5d4594_1599556(v unsafe.Pointer) {
	mapStaging.tileHead = (*mapStagedFloorTile)(v)
}
