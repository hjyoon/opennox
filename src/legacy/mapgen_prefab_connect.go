package legacy

import (
	"cmp"
	"slices"
)

type mapgenPrefabCandidate struct {
	room            *mapgenRoomRecord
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

func (layout *mapgenLayout) closestPrefabRooms(marker mapgenPrefabExit5262F0, direction legacyInt32) *mapgenRoomRecord {
	var closest [6]mapgenPrefabCandidate
	count := 0
	for room := layout.rooms.head; room != nil; room = mapgenNextListedRoom(room) {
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
			next = mapgenRoomToken(closest[i+1].room)
		}
		candidate.room.prefabNext = next
	}
	return closest[0].room
}

type mapgenPrefabReplacementAccess struct {
	remove   func(*mapgenRoomRecord) int32
	release  func(*mapgenRoomRecord)
	allocate func(int32, int32) *mapgenRoomRecord
	position func(*mapgenRoomRecord, *mapgenWaypointPoint)
	list     func(*mapgenRoomRecord)
}

func mapgenReplacePrefabRoom(prefab *mapgenThemePrefabRecord, access mapgenPrefabReplacementAccess) bool {
	old := mapgenRoomByToken(prefab.room)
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
	access.remove(old)
	// 00526759 rereads the room after removal.
	released := mapgenRoomByToken(prefab.room)
	if released == nil {
		// A cleared reference keeps the detached room as the release target.
		released = old
	}
	access.release(released)

	// 0052679A publishes the replacement after allocation.
	room := access.allocate(int32(mapgenPrefabRoomCells(prefab.width, 0)), int32(mapgenPrefabRoomCells(prefab.height, 0)))
	prefab.room = mapgenRoomToken(room)
	if room == nil {
		return false
	}
	access.position(room, &position)

	// 005267A7 and 005267B3 reread the room after positioning and listing.
	// A cleared reference falls back to the room just allocated.
	listed := mapgenRoomByToken(prefab.room)
	if listed == nil {
		listed = room
	}
	access.list(listed)
	flagged := mapgenRoomByToken(prefab.room)
	if flagged == nil {
		flagged = room
	}
	flagged.flags |= 2
	return true
}

func (layout *mapgenLayout) connectPrefabsWith(theme *mapgenPrefabTheme, connect func(*mapgenThemePrefabRecord, legacyInt32, *mapgenRoomRecord) bool) bool {
	return layout.connectPlacedPrefabs(theme, mapgenPrefabReplacementAccess{
		remove:   layout.removeRoom,
		release:  freeMapgenRoomRecord_521A10,
		allocate: allocateMapgenRoom,
		position: func(room *mapgenRoomRecord, point *mapgenWaypointPoint) {
			setMapgenRoomPosition_521880(&room.mapgenRoomGeometry, point)
		},
		list: func(room *mapgenRoomRecord) { layout.addRoom(room) },
	}, connect)
}

func (layout *mapgenLayout) connectPlacedPrefabs(theme *mapgenPrefabTheme, replacement mapgenPrefabReplacementAccess,
	connect func(*mapgenThemePrefabRecord, legacyInt32, *mapgenRoomRecord) bool) bool {
	for prefab := mapgenResolveThemePrefab(theme.prefabHead); prefab != nil; prefab = mapgenResolveThemePrefab(prefab.next) {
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
			candidate := layout.closestPrefabRooms(marker, side)
			for candidate != nil && !connect(prefab, side, candidate) {
				candidate = mapgenRoomByToken(candidate.prefabNext)
			}
			if candidate == nil {
				return false
			}
		}
	}
	return true
}

func (layout *mapgenLayout) connectPrefabs(theme *mapgenPrefabTheme) bool {
	if theme == nil {
		return false
	}
	return layout.connectPrefabsWith(theme, func(prefab *mapgenThemePrefabRecord, side legacyInt32, candidate *mapgenRoomRecord) bool {
		return layout.connectPrefabToRoom_54B2D0(prefab, side, candidate) != 0
	})
}
