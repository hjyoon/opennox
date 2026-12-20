package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	mapgenPrefabConnectorCountOffset_834A6C = 0x834A6C - 0x5D4594
	mapgenPrefabConnectorListOffset_834A70  = 0x834A70 - 0x5D4594
	mapgenPrefabConnectorHallLimit          = 3
)

func game5ConnectorCount() *uint32 {
	return memmap.PtrUint32(0x5D4594, mapgenPrefabConnectorCountOffset_834A6C)
}

func game5ConnectorToken(index uint32) *uint32 {
	return memmap.PtrUint32(0x5D4594, mapgenPrefabConnectorListOffset_834A70+4*uintptr(index))
}
func game5ConnectorRoom(i uint32) *mapgenDecorByte {
	return (*mapgenDecorByte)(resolveMapgenPointer(uintptr(*game5ConnectorToken(i))))
}
func game5ConnectorNew(kind, width, length int32) unsafe.Pointer {
	room := unsafe.Pointer(allocateMapgenHall(legacyInt32(kind), legacyInt32(width), legacyInt32(length)))
	*game5ConnectorToken(*game5ConnectorCount()) = registerMapgenPointer(room)
	return room
}
func game5ConnectorPosition(room unsafe.Pointer, x, y int32) {
	// The hall builders use the binary32 cell length at 00583B94 and x87
	// stores, for example at 0054B86B and 0054B872.
	setMapgenRoomPosition_521880((*mapgenRoomGeometry)(room), &mapgenWaypointPoint{
		x: mapgenDecorFloat(mapgenCellToWorld(x)),
		y: mapgenDecorFloat(mapgenCellToWorld(y)),
	})
}
func game5ConnectorLink(first, second uint32, direction int32) {
	mapgenLinkRoomBoth(game5ConnectorRoom(first), game5ConnectorRoom(second), legacyInt32(direction))
}

func placeMapgenConnectorTurn(allocated unsafe.Pointer, x, y, direction int32, link func(uint32, uint32, int32)) {
	link(0, 1, direction)
	// 0054B9BA, 0054BCE2, 0054BEE2 and 0054C07C read the active slot here.
	// Keep the allocated hall if the current builder slot has no room.
	if slot := *game5ConnectorCount(); slot < mapgenPrefabConnectorHallLimit {
		if room := game5ConnectorRoom(slot); room != nil {
			allocated = unsafe.Pointer(room)
		}
	}
	game5ConnectorPosition(allocated, x, y)
}

type mapgenPrefabConnectorCommitAccess struct {
	findOccupant func(*mapgenDecorByte) unsafe.Pointer
	publish      func(*legacyUint32)
	release      func(unsafe.Pointer)
	link         func(*mapgenDecorByte, *mapgenDecorByte, legacyInt32)
}

func game5ConnectorCommit(first, second uintptr, d1, d2 int32) legacyInt32 {
	return commitMapgenPrefabConnectors_54BA60(first, second, d1, d2, mapgenPrefabConnectorCommitAccess{
		findOccupant: func(raw *mapgenDecorByte) unsafe.Pointer {
			room := (*mapgenRoomGeometry)(unsafe.Pointer(raw))
			return unsafe.Pointer(findMapgenRoomAt_521200(room))
		},
		publish: mapgenListRoom,
		release: freeMapgenRoom,
		link:    mapgenLinkRoomBoth,
	})
}

func commitMapgenPrefabConnectors_54BA60(first, second uintptr, firstDirection, secondDirection int32,
	access mapgenPrefabConnectorCommitAccess,
) legacyInt32 {
	countWord := game5ConnectorCount()
	count := int32(*countWord)
	releaseLimit := count
	for slot := int32(0); slot < count; slot++ {
		room := game5ConnectorRoom(uint32(slot))
		occupied := room != nil && access.findOccupant(room) != nil
		// 0054BA81 and 0054BAEF reload the count after the occupancy check.
		count = int32(*countWord)
		releaseLimit = max(releaseLimit, count)
		if occupied {
			// Keep the whole extent owned by this attempt in the cleanup.
			for releasedSlot := int32(0); releasedSlot < releaseLimit; releasedSlot++ {
				index := uint32(releasedSlot)
				if allocated := game5ConnectorRoom(index); allocated != nil {
					access.release(unsafe.Pointer(allocated))
				}
				*game5ConnectorToken(index) = 0
				releaseLimit = max(releaseLimit, int32(*countWord))
			}
			*countWord = 0
			return 0
		}
	}
	for slot := int32(0); slot < count; slot++ {
		if room := game5ConnectorRoom(uint32(slot)); room != nil {
			access.publish((*legacyUint32)(unsafe.Pointer(room)))
		}
		count = int32(*countWord) // 0054BAA1
	}
	if count <= 0 {
		return 0
	}
	access.link((*mapgenDecorByte)(resolveMapgenPointer(first)), game5ConnectorRoom(0), legacyInt32(firstDirection))
	// 0054BAC7 reloads the count before selecting the trailing hall. Keep
	// the previous valid index if the callback empties the list.
	if linkedCount := int32(*countWord); linkedCount > 0 {
		count = linkedCount
	}
	access.link((*mapgenDecorByte)(resolveMapgenPointer(second)), game5ConnectorRoom(uint32(count-1)), legacyInt32(secondDirection))
	return 1
}

func connectMapgenVerticalHall_54B810(first, second uintptr, start, end *mapgenPrefabIntPoint5262F0, width int32) legacyInt32 {
	dx := end.x - start.x
	distance := dx
	if distance < 0 {
		distance = -distance
	}
	*game5ConnectorCount() = 0
	if distance != 0 {
		if distance < 3 {
			return 0
		}
		middle := start.y - (start.y-end.y)/2 - 1
		room := game5ConnectorNew(2, width, start.y-middle)
		game5ConnectorPosition(room, start.x, middle)
		*game5ConnectorCount()++
		if dx <= 0 {
			room = game5ConnectorNew(5, width, start.x-end.x)
			placeMapgenConnectorTurn(room, end.x, middle, 3, game5ConnectorLink)
		} else {
			room = game5ConnectorNew(4, width, end.x-start.x)
			placeMapgenConnectorTurn(room, width+start.x, middle, 2, game5ConnectorLink)
		}
		*game5ConnectorCount()++
		room = game5ConnectorNew(2, width, middle-end.y-1)
		game5ConnectorPosition(room, end.x, end.y+1)
		game5ConnectorLink(1, 2, 0)
	} else {
		room := game5ConnectorNew(2, width, start.y-end.y-1)
		game5ConnectorPosition(room, end.x, end.y+1)
	}
	*game5ConnectorCount()++
	return game5ConnectorCommit(first, second, 0, 1)
}

func connectMapgenHorizontalHall_54BB20(first, second uintptr, start, end *mapgenPrefabIntPoint5262F0, width int32) legacyInt32 {
	dy := end.y - start.y
	distance := dy
	if distance < 0 {
		distance = -distance
	}
	*game5ConnectorCount() = 0
	if distance != 0 {
		if distance < 3 {
			return 0
		}
		middle := start.x + (end.x-start.x)/2
		room := game5ConnectorNew(4, width, middle-start.x+width-1)
		game5ConnectorPosition(room, start.x+1, start.y)
		*game5ConnectorCount()++
		if dy <= 0 {
			room = game5ConnectorNew(2, width, start.y-end.y)
			placeMapgenConnectorTurn(room, middle, end.y, 0, game5ConnectorLink)
		} else {
			room = game5ConnectorNew(3, width, end.y-start.y)
			placeMapgenConnectorTurn(room, middle, start.y+width, 1, game5ConnectorLink)
		}
		*game5ConnectorCount()++
		room = game5ConnectorNew(4, width, end.x-middle-width)
		game5ConnectorPosition(room, width+middle, end.y)
		game5ConnectorLink(1, 2, 2)
	} else {
		room := game5ConnectorNew(4, width, end.x-start.x-1)
		game5ConnectorPosition(room, start.x+1, start.y)
	}
	*game5ConnectorCount()++
	return game5ConnectorCommit(first, second, 2, 3)
}

// The north and south elbows share the layout from GAME.EXE 0054BD90 and 0054BF20.
func connectMapgenElbowHall(first, second uintptr, start, end *mapgenPrefabIntPoint5262F0, width int32, south bool) legacyInt32 {
	if south {
		if end.y <= start.y {
			return 0
		}
	} else if end.y > start.y-width {
		return 0
	}
	// 0054BDC9 and 0054BF55 save the turn direction before the first allocation.
	dx := end.x - start.x
	*game5ConnectorCount() = 0
	var room unsafe.Pointer
	if south {
		room = game5ConnectorNew(3, width, end.y-start.y+width-1)
		game5ConnectorPosition(room, start.x, start.y+1)
	} else {
		room = game5ConnectorNew(2, width, start.y-end.y)
		game5ConnectorPosition(room, start.x, end.y)
	}
	*game5ConnectorCount()++
	direction := int32(2)
	if dx <= 0 {
		room = game5ConnectorNew(5, width, start.x-end.x-1)
		placeMapgenConnectorTurn(room, end.x+1, end.y, 3, game5ConnectorLink)
	} else {
		room = game5ConnectorNew(4, width, end.x-start.x-width)
		placeMapgenConnectorTurn(room, width+start.x, end.y, 2, game5ConnectorLink)
		direction = 3
	}
	*game5ConnectorCount()++
	if south {
		return game5ConnectorCommit(first, second, 1, direction)
	}
	return game5ConnectorCommit(first, second, 0, direction)
}

func connectMapgenPrefabToRoom_54B2D0(prefab *mapgenThemePrefabRecord, direction legacyInt32, candidate *mapgenRoomRecord) legacyInt32 {
	// Invalid side values have no native room-link operation.
	if direction < 0 || direction >= mapgenPrefabDirections5262F0 {
		return 0
	}
	marker := &prefab.markers[direction]
	markerPosition := &marker.mapgenPrefabIntPoint5262F0
	width := marker.count
	candidateAddress := uintptr(unsafe.Pointer(candidate))
	// The original reloads the prefab room before each attempt, for example
	// at 0054B32E for straight halls and 0054B3B7 for elbow halls.
	prefabRoomToken := func() uintptr { return uintptr(prefab.room) }
	if direction == mapgenPrefabNorth5262F0 || direction == mapgenPrefabSouth5262F0 {
		limit := int32(candidate.cellDimensions[0]) - width
		point := mapgenPrefabIntPoint5262F0{x: int32(candidate.grid[0]) + int32(candidate.cellDimensions[0])/2, y: int32(candidate.grid[1])}
		if direction == mapgenPrefabNorth5262F0 {
			point.y += int32(candidate.cellDimensions[1]) - 1
		}
		for i := int32(0); i <= limit; i++ {
			var ok legacyInt32
			if direction == mapgenPrefabNorth5262F0 {
				ok = connectMapgenVerticalHall_54B810(prefabRoomToken(), candidateAddress, markerPosition, &point, marker.count)
			} else {
				ok = connectMapgenVerticalHall_54B810(candidateAddress, prefabRoomToken(), &point, markerPosition, marker.count)
			}
			if ok != 0 {
				return 1
			}
			point.x++
			if point.x > int32(candidate.grid[0])+limit {
				point.x = int32(candidate.grid[0])
			}
		}
		limit = int32(candidate.cellDimensions[1]) - width
		point.y = int32(candidate.grid[1]) + int32(candidate.cellDimensions[1])/2
		south := direction == mapgenPrefabSouth5262F0
		for i := int32(0); i <= limit; i++ {
			point.x = int32(candidate.grid[0])
			if connectMapgenElbowHall(prefabRoomToken(), candidateAddress, markerPosition, &point, marker.count, south) != 0 {
				return 1
			}
			point.x += int32(candidate.cellDimensions[0]) - 1
			if connectMapgenElbowHall(prefabRoomToken(), candidateAddress, markerPosition, &point, marker.count, south) != 0 {
				return 1
			}
			point.y++
			if point.y > int32(candidate.grid[1])+limit {
				point.y = int32(candidate.grid[1])
			}
		}
		return 0
	}
	limit := int32(candidate.cellDimensions[0]) - width // Both attempts use the candidate width.
	point := mapgenPrefabIntPoint5262F0{x: int32(candidate.grid[0]), y: int32(candidate.grid[1]) + int32(candidate.cellDimensions[1])/2}
	if direction == mapgenPrefabWest5262F0 {
		point.x += int32(candidate.cellDimensions[0]) - 1
	}
	for i := int32(0); i <= limit; i++ {
		var ok legacyInt32
		if direction == mapgenPrefabEast5262F0 {
			ok = connectMapgenHorizontalHall_54BB20(prefabRoomToken(), candidateAddress, markerPosition, &point, marker.count)
		} else {
			ok = connectMapgenHorizontalHall_54BB20(candidateAddress, prefabRoomToken(), &point, markerPosition, marker.count)
		}
		if ok != 0 {
			return 1
		}
		point.y++
		if point.y > int32(candidate.grid[1])+limit {
			point.y = int32(candidate.grid[1])
		}
	}
	limit = int32(candidate.cellDimensions[0]) - width
	point.x = int32(candidate.grid[0]) + int32(candidate.cellDimensions[0])/2
	for i := int32(0); i <= limit; i++ {
		point.y = int32(candidate.grid[1])
		if connectMapgenElbowHall(candidateAddress, prefabRoomToken(), &point, markerPosition, marker.count, false) != 0 {
			return 1
		}
		point.y += int32(candidate.cellDimensions[1]) - 1
		if connectMapgenElbowHall(candidateAddress, prefabRoomToken(), &point, markerPosition, marker.count, true) != 0 {
			return 1
		}
		point.x++
		if point.x > int32(candidate.grid[0])+limit {
			point.x = int32(candidate.grid[0])
		}
	}
	return 0
}
