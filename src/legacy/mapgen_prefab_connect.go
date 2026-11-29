package legacy

import (
	"cmp"
	"slices"
	"unsafe"
)

type mapgenPrefabCandidate struct {
	room     *mapgenRankedRoom
	distance uint64
}

func mapgenRoomOnPrefabSide(dx, dy int64, direction legacyInt32) bool {
	switch direction {
	case mapgenPrefabNorth5262F0:
		return dy < 0
	case mapgenPrefabSouth5262F0:
		return dy > 0
	case mapgenPrefabEast5262F0:
		return dx > 0
	case mapgenPrefabWest5262F0:
		return dx < 0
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
		dx := int64(int32(room.grid[0])) + int64(room.cellDimensions[0]/2) - int64(marker.x)
		dy := int64(int32(room.grid[1])) + int64(room.cellDimensions[1]/2) - int64(marker.y)
		if !mapgenRoomOnPrefabSide(dx, dy, direction) {
			continue
		}
		candidate := mapgenPrefabCandidate{room: room, distance: uint64(dx*dx + dy*dy)}
		if count < len(closest) {
			closest[count] = candidate
			count++
			continue
		}
		farthest := 0
		for i := 1; i < count; i++ {
			if closest[i].distance > closest[farthest].distance {
				farthest = i
			}
		}
		if candidate.distance < closest[farthest].distance {
			closest[farthest] = candidate
		}
	}
	slices.SortStableFunc(closest[:count], func(a, b mapgenPrefabCandidate) int {
		return cmp.Compare(a.distance, b.distance)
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

func mapgenReplacePrefabRoom(prefab *mapgenThemePrefabRecord) bool {
	old := mapgenRankedRoomByToken(prefab.room)
	if old == nil {
		return false
	}
	inset := float64(int32(prefab.maxMarkerCount)) * 65.053825
	position := mapgenWaypointPoint{
		field_0: mapgenDecorFloat(float64(mapgenRoomFloat(old.position[0])) + inset),
		field_4: mapgenDecorFloat(float64(mapgenRoomFloat(old.position[1])) + inset),
	}
	removeMapgenListedRoom((*mapgenRoomListNode)(unsafe.Pointer(old)))
	freeMapgenRoom(unsafe.Pointer(old))
	prefab.room = 0

	raw := unsafe.Pointer(allocateMapgenRoom(
		int32(mapgenPrefabRoomCells(prefab.width, 0)), int32(mapgenPrefabRoomCells(prefab.height, 0))))
	if raw == nil {
		return false
	}
	room := (*mapgenRankedRoom)(raw)
	prefab.room = mapgenRankedRoomToken(room)
	setMapgenRoomPosBits((*legacyUint32)(raw), &position)
	mapgenListRoom((*legacyUint32)(raw))
	room.flags |= 2
	return true
}

func mapgenConnectPrefabs(theme *mapgenDecorByte, connect func(*mapgenThemePrefabRecord, legacyInt32, *mapgenRankedRoom) bool) bool {
	words := (*[mapgenThemeWordCount]legacyUint32)(unsafe.Pointer(theme))
	for prefab := mapgenResolveThemePrefab(words[20]); prefab != nil; prefab = mapgenResolveThemePrefab(legacyUint32(prefab.next)) {
		if prefab.placed == 0 {
			continue
		}
		if !mapgenReplacePrefabRoom(prefab) {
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
		return connectMapgenPrefabToRoom((*mapgenDecorByte)(unsafe.Pointer(prefab)), side, (*mapgenDecorByte)(unsafe.Pointer(candidate))) != 0
	})
}
