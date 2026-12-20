package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

type mapgenRoomLinks struct {
	links  [4][8]uint32
	counts [4]uint8
}

type mapgenRoomLinkRecord struct {
	kind          uint32
	_             [80]byte
	expansionNext uint32
	mapgenRoomLinks
}

var (
	_ [84]byte  = [unsafe.Offsetof(mapgenRoomLinkRecord{}.expansionNext)]byte{}
	_ [88]byte  = [unsafe.Offsetof(mapgenRoomLinkRecord{}.links)]byte{}
	_ [216]byte = [unsafe.Offsetof(mapgenRoomLinkRecord{}.counts)]byte{}
)

func mapgenRoomHasTypeOneNeighbor(room *mapgenRoomLinkRecord, direction int, resolve func(uint32) *mapgenRoomLinkRecord) bool {
	if room == nil || direction < 0 || direction >= len(room.links) {
		return false
	}
	links := &room.links[direction]
	count := min(int(room.counts[direction]), len(links))
	for _, token := range links[:count] {
		if token == 0 {
			continue
		}
		if neighbor := resolve(token); neighbor != nil && neighbor.kind == 1 {
			return true
		}
	}
	return false
}

func mapgenAddRoomLink(room, neighbor *mapgenRoomLinkRecord, direction int, register func(*mapgenRoomLinkRecord) uint32) bool {
	if room == nil || direction < 0 || direction >= len(room.links) {
		return false
	}
	links := &room.links[direction]
	count := room.counts[direction]
	if int(count) >= len(links) {
		return false
	}
	var token uint32
	if neighbor != nil {
		token = register(neighbor)
		if token == 0 {
			return false
		}
	}
	links[count] = token
	room.counts[direction]++
	return true
}

func mapgenLinkRoomsBoth(room, neighbor *mapgenRoomLinkRecord, direction int, register func(*mapgenRoomLinkRecord) uint32, opposite func(int) int) bool {
	if room == nil || neighbor == nil || direction < 0 || direction >= len(room.links) {
		return false
	}
	mapgenAddRoomLink(room, neighbor, direction, register)
	return mapgenAddRoomLink(neighbor, room, opposite(direction), register)
}

func mapgenRegisterRoomLinkRecord(room *mapgenRoomLinkRecord) uint32 {
	return registerMapgenPointer(unsafe.Pointer(room))
}

func mapgenResolveRoomLinkRecord(token uint32) *mapgenRoomLinkRecord {
	return (*mapgenRoomLinkRecord)(resolveMapgenPointer(uintptr(token)))
}

const mapgenOppositeRoomDirectionOffset_5C53E8 = 0x5C53E8 - 0x587000

func mapgenOppositeRoomDirection(direction int) int {
	return int(int32(memmap.Uint32(0x587000, uintptr(mapgenOppositeRoomDirectionOffset_5C53E8+4*direction))))
}

type mapgenRankedRoom struct {
	mapgenRoomGeometry
	flags                  uint32
	_                      [2]uint32
	sortedNext, sortedPrev uint32
	prefabNext             uint32
	_                      [12]byte
	mapgenRoomLinks
	visit                uint8
	_                    [3]byte
	points               [16]mapgenWaypointPoint
	pointCount           uint8
	_                    [3]byte
	distance, normalized float32
	bucket               uint32
	occupiedRects        uint32
	decor                legacyUint32
}

var (
	_ [52]byte  = [unsafe.Offsetof(mapgenRankedRoom{}.flags)]byte{}
	_ [64]byte  = [unsafe.Offsetof(mapgenRankedRoom{}.sortedNext)]byte{}
	_ [68]byte  = [unsafe.Offsetof(mapgenRankedRoom{}.sortedPrev)]byte{}
	_ [72]byte  = [unsafe.Offsetof(mapgenRankedRoom{}.prefabNext)]byte{}
	_ [88]byte  = [unsafe.Offsetof(mapgenRankedRoom{}.links)]byte{}
	_ [216]byte = [unsafe.Offsetof(mapgenRankedRoom{}.counts)]byte{}
	_ [220]byte = [unsafe.Offsetof(mapgenRankedRoom{}.visit)]byte{}
	_ [224]byte = [unsafe.Offsetof(mapgenRankedRoom{}.points)]byte{}
	_ [352]byte = [unsafe.Offsetof(mapgenRankedRoom{}.pointCount)]byte{}
	_ [356]byte = [unsafe.Offsetof(mapgenRankedRoom{}.distance)]byte{}
	_ [360]byte = [unsafe.Offsetof(mapgenRankedRoom{}.normalized)]byte{}
	_ [364]byte = [unsafe.Offsetof(mapgenRankedRoom{}.bucket)]byte{}
	_ [368]byte = [unsafe.Offsetof(mapgenRankedRoom{}.occupiedRects)]byte{}
	_ [372]byte = [unsafe.Offsetof(mapgenRankedRoom{}.decor)]byte{}
	_ [376]byte = [unsafe.Sizeof(mapgenRankedRoom{})]byte{}
)

var mapgenRoomRanking struct {
	farthest, head *mapgenRankedRoom
	maxDistance    float32
}

func mapgenRankedRoomToken(room *mapgenRankedRoom) uint32 {
	return mapgenRegisterListedRoom((*mapgenRoomListNode)(unsafe.Pointer(room)))
}

func mapgenRankedRoomByToken(token uint32) *mapgenRankedRoom {
	return (*mapgenRankedRoom)(unsafe.Pointer(mapgenResolveListedRoom(token)))
}

func mapgenSetMaximumRoomDistance(distance float32) {
	mapgenRoomRanking.maxDistance = distance
	legacyWords.mapgenMaximumRoomDistanceBits_833AB0 = legacyUint32(math.Float32bits(distance))
}

func mapgenSetFarthestRoom(room *mapgenRankedRoom) {
	mapgenRoomRanking.farthest = room
	mapArchive.farthestRoom = mapgenRankedRoomToken(room)
}

func mapgenSetSortedRoomHead(room *mapgenRankedRoom) {
	mapgenRoomRanking.head = room
	mapArchive.roomRankWord = mapgenRankedRoomToken(room)
}

func resetMapgenRoomRanking() {
	mapgenSetFarthestRoom(nil)
	mapgenSetSortedRoomHead(nil)
	mapgenSetMaximumRoomDistance(0)
}

func mapgenNextSortedRoom(room *mapgenRankedRoom) *mapgenRankedRoom {
	if room == nil {
		return nil
	}
	return mapgenRankedRoomByToken(room.sortedNext)
}

func mapgenPreviousSortedRoom(room *mapgenRankedRoom) *mapgenRankedRoom {
	if room == nil {
		return nil
	}
	return mapgenRankedRoomByToken(room.sortedPrev)
}

func (room *mapgenRankedRoom) eachNeighbor(visit func(*mapgenRankedRoom)) {
	for direction := range room.links {
		row := &room.links[direction]
		// 00525AB6 and 00525C65 reload the current count after visiting a neighbor.
		for slot := 0; slot < min(int(room.counts[direction]), len(row)); slot++ {
			if neighbor := mapgenRankedRoomByToken(row[slot]); neighbor != nil {
				visit(neighbor)
			}
		}
	}
}

// 00525A26 widens both dimensions before squaring and taking the square root.
func mapgenRoomDiagonal_525A26(width, height float32) float64 {
	w, h := loadX87Float32(width), loadX87Float32(height)
	if math.IsNaN(w) || math.IsNaN(h) {
		// Both operands have already been quieted by the native FLD operations.
		value, _ := x87Float32MemoryNaN(w, float32(h))
		return value
	}
	return sqrtFloat64TowardZero(addFloat64TowardZero(w*w, h*h))
}

func mapgenRoomEdgeDistance(parent *mapgenRankedRoom, accumulated float32) float64 {
	if parent == nil {
		return 0
	}
	switch parent.kind {
	case 1:
		width := math.Float32frombits(uint32(parent.dimensions[0]))
		height := math.Float32frombits(uint32(parent.dimensions[1]))
		return mapgenRoomDiagonal_525A26(width, height)
	case 2, 3:
		return loadX87Float32(math.Float32frombits(uint32(parent.dimensions[1])))
	case 4, 5:
		return loadX87Float32(math.Float32frombits(uint32(parent.dimensions[0])))
	default:
		return loadX87Float32(accumulated)
	}
}

func mapgenComputeRoomDistances(room, parent *mapgenRankedRoom, distance float32) {
	walkMapgenRoomDistances_5259F0(room, parent, distance, nil)
}

type mapgenNaNDistanceVisit struct {
	room     *mapgenRankedRoom
	previous *mapgenNaNDistanceVisit
}

func walkMapgenRoomDistances_5259F0(room, parent *mapgenRankedRoom, distance float32, nanPath *mapgenNaNDistanceVisit) {
	if room == nil {
		return
	}
	setMapgenProgress(0x9C)
	// 00525A42 adds the single-precision input before the store at 00525A53.
	candidate := storeFloat32TowardZero(addX87Float32Memory(mapgenRoomEdgeDistance(parent, distance), distance))
	// 00525A67 also updates the room on an unordered comparison.
	if room.visit == 1 && candidate >= room.distance {
		return
	}
	if math.IsNaN(float64(candidate)) {
		// A NaN propagates along the path. Stop the branch when it would
		// process the same room again with a NaN in the current traversal.
		for visit := nanPath; visit != nil; visit = visit.previous {
			if visit.room == room {
				return
			}
		}
		nanPath = &mapgenNaNDistanceVisit{room: room, previous: nanPath}
	}
	room.distance, room.visit = candidate, 1
	room.eachNeighbor(func(neighbor *mapgenRankedRoom) {
		walkMapgenRoomDistances_5259F0(neighbor, room, candidate, nanPath)
	})
}

func mapgenFindFarthestRoom(room *mapgenRankedRoom) {
	if room == nil || room.visit == 2 {
		return
	}
	// 00525C13 tests x87 C0, which is also set by an unordered comparison.
	if room.kind == 1 && !(mapgenRoomRanking.maxDistance >= room.distance) {
		mapgenSetFarthestRoom(room)
		mapgenSetMaximumRoomDistance(room.distance)
	}
	room.visit = 2
	room.eachNeighbor(mapgenFindFarthestRoom)
}

func mapgenSortRooms() *mapgenRankedRoom {
	mapgenSetSortedRoomHead(nil)
	for node := mapgenRooms.head; node != nil; node = mapgenNextListedRoom(node, mapgenResolveListedRoom) {
		room := (*mapgenRankedRoom)(unsafe.Pointer(node))
		var previous *mapgenRankedRoom
		current := mapgenRoomRanking.head
		// 00525CD0 inserts before the current room for less or unordered.
		for current != nil && room.distance >= current.distance {
			previous = current
			current = mapgenNextSortedRoom(current)
		}
		token := mapgenRankedRoomToken(room)
		if previous == nil {
			mapgenSetSortedRoomHead(room)
		} else {
			previous.sortedNext = token
		}
		room.sortedPrev = mapgenRankedRoomToken(previous)
		room.sortedNext = mapgenRankedRoomToken(current)
		if current != nil {
			current.sortedPrev = token
		}
	}
	return mapgenRoomRanking.head
}

func mapgenClassifyRooms(root *mapgenRankedRoom) *mapgenRankedRoom {
	if root == nil {
		resetMapgenRoomRanking()
		return nil
	}
	mapgenSetMaximumRoomDistance(0)
	mapgenSetFarthestRoom(root)
	mapgenFindFarthestRoom(root)
	farthest := mapgenRoomRanking.farthest
	farthest.flags |= 1

	count := int32(0)
	for node := mapgenRooms.head; node != nil; node = mapgenNextListedRoom(node, mapgenResolveListedRoom) {
		count++
		room := (*mapgenRankedRoom)(unsafe.Pointer(node))
		// 00525B22 divides by a binary32 operand before the x87 store.
		distance := loadX87Float32(room.distance)
		room.normalized = storeFloat32TowardZero(divX87Float32Memory(distance, mapgenRoomRanking.maxDistance))
	}
	mapgenSortRooms()

	rank := int32(0)
	for room := root; room != nil; room = mapgenNextSortedRoom(room) {
		percentile := int32(100)
		if count > 1 {
			percentile = rank / (count - 1)
		}
		switch {
		case room == root:
			room.bucket = 1
		case percentile >= 90:
			room.bucket = 16
		case percentile >= 60:
			room.bucket = 8
		case percentile >= 30:
			room.bucket = 4
		default:
			room.bucket = 2
		}
		rank += 100
	}
	farthest.bucket = 32
	return farthest
}
