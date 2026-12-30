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

func mapgenRoomHasTypeOneNeighbor(room *mapgenRoomRecord, direction int, resolve func(uint32) *mapgenRoomRecord) bool {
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

func mapgenAddRoomLink(room, neighbor *mapgenRoomRecord, direction int, register func(*mapgenRoomRecord) uint32) bool {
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

func mapgenLinkRoomsBoth(room, neighbor *mapgenRoomRecord, direction int, register func(*mapgenRoomRecord) uint32, opposite func(int) int) bool {
	if room == nil || neighbor == nil || direction < 0 || direction >= len(room.links) {
		return false
	}
	mapgenAddRoomLink(room, neighbor, direction, register)
	return mapgenAddRoomLink(neighbor, room, opposite(direction), register)
}

const mapgenOppositeRoomDirectionOffset_5C53E8 = 0x5C53E8 - 0x587000

func mapgenOppositeRoomDirection_523960(direction int) int {
	return int(int32(memmap.Uint32(0x587000, uintptr(mapgenOppositeRoomDirectionOffset_5C53E8+4*direction))))
}

type mapgenRoomRecord struct {
	mapgenRoomGeometry
	flags                  uint32
	listNext, listPrev     uint32
	sortedNext, sortedPrev uint32
	prefabNext             uint32
	_                      [2]uint32
	expansionNext          uint32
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
	_ [52]byte                   = [unsafe.Offsetof(mapgenRoomRecord{}.flags)]byte{}
	_ [56]byte                   = [unsafe.Offsetof(mapgenRoomRecord{}.listNext)]byte{}
	_ [60]byte                   = [unsafe.Offsetof(mapgenRoomRecord{}.listPrev)]byte{}
	_ [64]byte                   = [unsafe.Offsetof(mapgenRoomRecord{}.sortedNext)]byte{}
	_ [68]byte                   = [unsafe.Offsetof(mapgenRoomRecord{}.sortedPrev)]byte{}
	_ [72]byte                   = [unsafe.Offsetof(mapgenRoomRecord{}.prefabNext)]byte{}
	_ [84]byte                   = [unsafe.Offsetof(mapgenRoomRecord{}.expansionNext)]byte{}
	_ [88]byte                   = [unsafe.Offsetof(mapgenRoomRecord{}.links)]byte{}
	_ [216]byte                  = [unsafe.Offsetof(mapgenRoomRecord{}.counts)]byte{}
	_ [220]byte                  = [unsafe.Offsetof(mapgenRoomRecord{}.visit)]byte{}
	_ [224]byte                  = [unsafe.Offsetof(mapgenRoomRecord{}.points)]byte{}
	_ [352]byte                  = [unsafe.Offsetof(mapgenRoomRecord{}.pointCount)]byte{}
	_ [356]byte                  = [unsafe.Offsetof(mapgenRoomRecord{}.distance)]byte{}
	_ [360]byte                  = [unsafe.Offsetof(mapgenRoomRecord{}.normalized)]byte{}
	_ [364]byte                  = [unsafe.Offsetof(mapgenRoomRecord{}.bucket)]byte{}
	_ [368]byte                  = [unsafe.Offsetof(mapgenRoomRecord{}.occupiedRects)]byte{}
	_ [372]byte                  = [unsafe.Offsetof(mapgenRoomRecord{}.decor)]byte{}
	_ [mapgenRoomRecordSize]byte = [unsafe.Sizeof(mapgenRoomRecord{})]byte{}
)

type mapgenRoomRanks struct {
	farthest, head *mapgenRoomRecord
	maxDistance    float32
}

func mapgenRoomToken(room *mapgenRoomRecord) uint32 {
	return registerMapgenPointer(unsafe.Pointer(room))
}

func mapgenRoomByToken(token uint32) *mapgenRoomRecord {
	return (*mapgenRoomRecord)(resolveMapgenPointer(uintptr(token)))
}

func (layout *mapgenLayout) setMaximumRoomDistance(distance float32) {
	layout.ranking.maxDistance = distance
	if layout == &legacyMapgenLayout {
		legacyWords.mapgenMaximumRoomDistanceBits_833AB0 = legacyUint32(math.Float32bits(distance))
	}
}

func (layout *mapgenLayout) setFarthestRoom(room *mapgenRoomRecord) {
	layout.ranking.farthest = room
	if layout == &legacyMapgenLayout {
		mapArchive.farthestRoom = mapgenRoomToken(room)
	}
}

func (layout *mapgenLayout) setSortedRoomHead(room *mapgenRoomRecord) {
	layout.ranking.head = room
	if layout == &legacyMapgenLayout {
		mapArchive.roomRankWord = mapgenRoomToken(room)
	}
}

func (layout *mapgenLayout) resetRanking() {
	layout.setFarthestRoom(nil)
	layout.setSortedRoomHead(nil)
	layout.setMaximumRoomDistance(0)
}

func mapgenNextSortedRoom(room *mapgenRoomRecord) *mapgenRoomRecord {
	if room == nil {
		return nil
	}
	return mapgenRoomByToken(room.sortedNext)
}

func mapgenPreviousSortedRoom(room *mapgenRoomRecord) *mapgenRoomRecord {
	if room == nil {
		return nil
	}
	return mapgenRoomByToken(room.sortedPrev)
}

func (room *mapgenRoomRecord) eachNeighbor(visit func(*mapgenRoomRecord)) {
	for direction := range room.links {
		row := &room.links[direction]
		// 00525AB6 and 00525C65 reload the current count after visiting a neighbor.
		for slot := 0; slot < min(int(room.counts[direction]), len(row)); slot++ {
			if neighbor := mapgenRoomByToken(row[slot]); neighbor != nil {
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

func mapgenRoomEdgeDistance(parent *mapgenRoomRecord, accumulated float32) float64 {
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

func mapgenComputeRoomDistances(room, parent *mapgenRoomRecord, distance float32) {
	walkMapgenRoomDistances_5259F0(room, parent, distance, nil)
}

type mapgenNaNDistanceVisit struct {
	room     *mapgenRoomRecord
	previous *mapgenNaNDistanceVisit
}

func walkMapgenRoomDistances_5259F0(room, parent *mapgenRoomRecord, distance float32, nanPath *mapgenNaNDistanceVisit) {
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
	room.eachNeighbor(func(neighbor *mapgenRoomRecord) {
		walkMapgenRoomDistances_5259F0(neighbor, room, candidate, nanPath)
	})
}

func (layout *mapgenLayout) findFarthestRoom(room *mapgenRoomRecord) {
	if room == nil || room.visit == 2 {
		return
	}
	// 00525C13 tests x87 C0, which is also set by an unordered comparison.
	if room.kind == 1 && !(layout.ranking.maxDistance >= room.distance) {
		layout.setFarthestRoom(room)
		layout.setMaximumRoomDistance(room.distance)
	}
	room.visit = 2
	room.eachNeighbor(layout.findFarthestRoom)
}

func (layout *mapgenLayout) sortRooms() *mapgenRoomRecord {
	layout.setSortedRoomHead(nil)
	for room := layout.rooms.head; room != nil; room = mapgenNextListedRoom(room) {
		var previous *mapgenRoomRecord
		current := layout.ranking.head
		// 00525CD0 inserts before the current room for less or unordered.
		for current != nil && room.distance >= current.distance {
			previous = current
			current = mapgenNextSortedRoom(current)
		}
		token := mapgenRoomToken(room)
		if previous == nil {
			layout.setSortedRoomHead(room)
		} else {
			previous.sortedNext = token
		}
		room.sortedPrev = mapgenRoomToken(previous)
		room.sortedNext = mapgenRoomToken(current)
		if current != nil {
			current.sortedPrev = token
		}
	}
	return layout.ranking.head
}

func (layout *mapgenLayout) classifyRooms(root *mapgenRoomRecord) *mapgenRoomRecord {
	if root == nil {
		layout.resetRanking()
		return nil
	}
	layout.setMaximumRoomDistance(0)
	layout.setFarthestRoom(root)
	layout.findFarthestRoom(root)
	farthest := layout.ranking.farthest
	farthest.flags |= 1

	count := int32(0)
	for room := layout.rooms.head; room != nil; room = mapgenNextListedRoom(room) {
		count++
		// 00525B22 divides by a binary32 operand before the x87 store.
		distance := loadX87Float32(room.distance)
		room.normalized = storeFloat32TowardZero(divX87Float32Memory(distance, layout.ranking.maxDistance))
	}
	layout.sortRooms()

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
