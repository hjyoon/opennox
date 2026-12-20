package legacy

import (
	"cmp"
	"slices"
	"unsafe"
)

type mapgenPrefabCandidate struct {
	room            *mapgenRankedRoom
	squaredDistance int32
}

func mapgenRoomOnPrefabSide(deltaX, deltaY int32, direction legacyInt32) bool {
	switch direction {
	case mapgenPrefabNorth5262F0:
		return deltaY < 0
	case mapgenPrefabSouth5262F0:
		return deltaY > 0
	case mapgenPrefabEast5262F0:
		return deltaX > 0
	case mapgenPrefabWest5262F0:
		return deltaX < 0
	default:
		return false
	}
}

func mapgenClosestPrefabRooms(marker mapgenPrefabExit5262F0, direction legacyInt32) *mapgenRankedRoom {
	var closest [6]mapgenPrefabCandidate
	count := 0
	for node := mapgenRooms.head; node != nil; node = mapgenNextListedRoom(node, mapgenResolveListedRoom) {
		room := (*mapgenRankedRoom)(unsafe.Pointer(node))
		if mapgenIsHall(uint32(room.kind)) {
			continue
		}
		// 005265A2 through 005265F8 compute the center offsets and squared distance in 32 bits.
		deltaX := int32(room.grid[0]) + int32(room.cellDimensions[0])/2 - marker.x
		deltaY := int32(room.grid[1]) + int32(room.cellDimensions[1])/2 - marker.y
		if !mapgenRoomOnPrefabSide(deltaX, deltaY, direction) {
			continue
		}
		candidate := mapgenPrefabCandidate{room: room, squaredDistance: deltaX*deltaX + deltaY*deltaY}
		if count < len(closest) {
			closest[count] = candidate
			count++
			continue
		}
		farthest := 0
		for i := 1; i < count; i++ {
			if closest[i].squaredDistance > closest[farthest].squaredDistance {
				farthest = i
			}
		}
		if candidate.squaredDistance < closest[farthest].squaredDistance {
			closest[farthest] = candidate
		}
	}
	slices.SortStableFunc(closest[:count], func(a, b mapgenPrefabCandidate) int {
		return cmp.Compare(a.squaredDistance, b.squaredDistance)
	})
	for i, candidate := range closest[:count] {
		var next uint32
		if i+1 < count {
			next = mapgenRankedRoomToken(closest[i+1].room)
		}
		candidate.room.prefabNext = next
	}
	return closest[0].room
}

type mapgenPrefabReplacementAccess struct {
	remove   func(*mapgenRoomListNode) int32
	release  func(*mapgenRoomListNode)
	allocate func(int32, int32) *mapgenRankedRoom
	position func(*legacyUint32, *mapgenWaypointPoint)
	list     func(*legacyUint32)
}

func mapgenReplacePrefabRoom(prefab *mapgenThemePrefabRecord, access mapgenPrefabReplacementAccess) bool {
	old := mapgenRankedRoomByToken(prefab.room)
	if old == nil {
		return false
	}
	// 00526725 and 00526739 multiply a signed count by the binary32 distance at 00583D18.
	inset := mulFloat64TowardZero(float64(int32(prefab.maxMarkerCount)), 2*mapgenCellSize)
	x := float32(mapgenRoomFloat(old.position[0]))
	y := float32(mapgenRoomFloat(old.position[1]))
	position := mapgenWaypointPoint{
		x: mapgenDecorFloat(storeFloat32TowardZero(addX87Float32Memory(inset, x))),
		y: mapgenDecorFloat(storeFloat32TowardZero(addX87Float32Memory(inset, y))),
	}
	node := (*mapgenRoomListNode)(unsafe.Pointer(old))
	access.remove(node)
	// 00526759 rereads the room after removal.
	released := mapgenResolveListedRoom(prefab.room)
	if released == nil {
		// A cleared reference keeps the detached room as the release target.
		released = node
	}
	access.release(released)

	// 0052679A publishes the replacement after allocation.
	room := access.allocate(int32(mapgenPrefabRoomCells(prefab.width, 0)), int32(mapgenPrefabRoomCells(prefab.height, 0)))
	prefab.room = mapgenRankedRoomToken(room)
	if room == nil {
		return false
	}
	access.position((*legacyUint32)(unsafe.Pointer(room)), &position)

	// 005267A7 and 005267B3 reread the room after positioning and listing.
	// A cleared reference falls back to the room just allocated.
	listed := mapgenRankedRoomByToken(prefab.room)
	if listed == nil {
		listed = room
	}
	access.list((*legacyUint32)(unsafe.Pointer(listed)))
	flagged := mapgenRankedRoomByToken(prefab.room)
	if flagged == nil {
		flagged = room
	}
	flagged.flags |= 2
	return true
}

func mapgenConnectPrefabs(theme *mapgenDecorByte, connect func(*mapgenThemePrefabRecord, legacyInt32, *mapgenRankedRoom) bool) bool {
	return mapgenConnectPlacedPrefabs(theme, mapgenPrefabReplacementAccess{
		remove:   removeMapgenListedRoom,
		release:  mapgenReleaseListedRoom,
		allocate: allocateMapgenRoom,
		position: setMapgenRoomPosBits,
		list:     mapgenListRoom,
	}, connect)
}

func mapgenConnectPlacedPrefabs(theme *mapgenDecorByte, replacement mapgenPrefabReplacementAccess,
	connect func(*mapgenThemePrefabRecord, legacyInt32, *mapgenRankedRoom) bool) bool {
	words := (*[mapgenThemeWordCount]legacyUint32)(unsafe.Pointer(theme))
	for prefab := mapgenResolveThemePrefab(words[20]); prefab != nil; prefab = mapgenResolveThemePrefab(legacyUint32(prefab.next)) {
		if prefab.placed == 0 {
			continue
		}
		if !mapgenReplacePrefabRoom(prefab, replacement) {
			return false
		}
		for direction := range prefab.markers {
			marker := prefab.markers[direction]
			if marker.present == 0 {
				continue
			}
			side := legacyInt32(direction)
			candidate := mapgenClosestPrefabRooms(marker, side)
			for candidate != nil && !connect(prefab, side, candidate) {
				candidate = mapgenRankedRoomByToken(candidate.prefabNext)
			}
			if candidate == nil {
				return false
			}
		}
	}
	return true
}

func connectMapgenPrefabs(theme *mapgenDecorByte) bool {
	if theme == nil {
		return false
	}
	return mapgenConnectPrefabs(theme, func(prefab *mapgenThemePrefabRecord, side legacyInt32, candidate *mapgenRankedRoom) bool {
		return connectMapgenPrefabToRoom_54B2D0(prefab, side, candidate) != 0
	})
}
