package legacy

import (
	"unsafe"

	"github.com/opennox/libs/types"
)

const mapgenRoomRecordSize = 0x178

func mapgenInitRoomGeometry(room *mapgenRoomGeometry, width, height int32) {
	room.kind = 1
	room.cellDimensions = [2]mapgenDimension{mapgenDimension(width), mapgenDimension(height)}
	setMapgenRoomWorldDimensions(room)
}

func mapgenPrepareRoomDimensions(theme *mapgenThemeAlgorithm, between func(int32, int32) int32, draw func(int32, int32)) (int32, int32) {
	first, second := theme.midRoomSize, theme.roomVariance
	minimumHeight := first - second
	width := max(5, between(first, second))
	heightBound := int32(mulFloat64TowardZero(float64(width), 0x1.333334p-2))
	height := max(minimumHeight, 5, between(width, heightBound))
	// 005219EB consumes a separate draw when USEDOORS is set.
	if theme.useDoors != 0 {
		draw(0, 2)
	}
	return width, height
}

func allocateMapgenRoomRecord() *mapgenRoomRecord {
	raw := allocateMapgenMemory(1, mapgenRoomRecordSize)
	if raw == nil {
		return nil
	}
	if registerMapgenPointer(raw) == 0 {
		game4SupportReleaseMemory(raw)
		return nil
	}
	return (*mapgenRoomRecord)(raw)
}

func allocateMapgenRoom(width, height int32) *mapgenRoomRecord {
	room := allocateMapgenRoomRecord()
	if room == nil {
		return nil
	}
	mapgenInitRoomGeometry(&room.mapgenRoomGeometry, width, height)
	return room
}

func prepareMapgenRoom(theme *mapgenThemeAlgorithm) *mapgenRoomRecord {
	if theme == nil {
		return nil
	}
	width, height := mapgenPrepareRoomDimensions(theme, mapgenRandomCentered_526B00, func(low, high int32) {
		mapgenRandomRange_526AC0(low, high)
	})
	return allocateMapgenRoom(width, height)
}

type mapgenRoomList struct {
	head  *mapgenRoomRecord
	token uint32
}

func mapgenNextListedRoom(room *mapgenRoomRecord) *mapgenRoomRecord {
	if room == nil {
		return nil
	}
	return mapgenRoomByToken(room.listNext)
}

func (list *mapgenRoomList) add(room *mapgenRoomRecord) bool {
	token := mapgenRoomToken(room)
	oldHead := mapgenRoomToken(list.head)
	if token == 0 {
		return false
	}
	room.listPrev = 0
	room.listNext = oldHead
	if list.head != nil {
		list.head.listPrev = token
	}
	list.head, list.token = room, token
	return true
}

func (list *mapgenRoomList) remove(room *mapgenRoomRecord) {
	if prev := mapgenRoomByToken(room.listPrev); prev != nil {
		prev.listNext = room.listNext
	} else {
		list.head = mapgenNextListedRoom(room)
		list.token = mapgenRoomToken(list.head)
	}
	if next := mapgenNextListedRoom(room); next != nil {
		next.listPrev = room.listPrev
	}
}

func (list *mapgenRoomList) releaseAll() {
	for room := list.head; room != nil; {
		next := mapgenNextListedRoom(room)
		freeMapgenRoomRecord_521A10(room)
		room = next
	}
	*list = mapgenRoomList{}
}

func mapgenReleaseRoomRectangles(head *uint32, resolve func(uint32) *mapGenOccupiedRect5227B0, release func(*mapGenOccupiedRect5227B0)) {
	for token := *head; token != 0; {
		rect := resolve(token)
		if rect == nil {
			break
		}
		token = rect.next
		release(rect)
	}
	*head = 0
}

func freeMapgenRoomRecord_521A10(room *mapgenRoomRecord) {
	raw := unsafe.Pointer(room)
	mapgenReleaseRoomRectangles(&room.occupiedRects, mapGenResolveOccupiedRect, mapGenReleaseOccupiedRect)
	forgetMapgenPointer(raw)
	game4SupportReleaseMemory(raw)
}

func addMapgenListedRoom(room *mapgenRoomRecord) int32 {
	return legacyMapgenLayout.addRoom(room)
}

func (layout *mapgenLayout) addRoom(room *mapgenRoomRecord) int32 {
	if !layout.rooms.add(room) {
		return 0
	}
	if layout == &legacyMapgenLayout {
		legacyWords.mapgenRoomListHeadToken_833A9C = legacyUint32(layout.rooms.token)
	}
	return layout.occupyRoom(&room.mapgenRoomGeometry)
}

func removeMapgenListedRoom(room *mapgenRoomRecord) int32 {
	return legacyMapgenLayout.removeRoom(room)
}

func (layout *mapgenLayout) removeRoom(room *mapgenRoomRecord) int32 {
	if room == nil {
		return 0
	}
	layout.rooms.remove(room)
	if layout == &legacyMapgenLayout {
		legacyWords.mapgenRoomListHeadToken_833A9C = legacyUint32(layout.rooms.token)
	}
	return mapgenSetRoomCells(&room.mapgenRoomGeometry, 0, layout.cellAt_520E60)
}

func releaseMapgenRoomList() {
	legacyMapgenLayout.releaseRooms()
}

func (layout *mapgenLayout) releaseRooms() {
	layout.rooms.releaseAll()
	if layout == &legacyMapgenLayout {
		legacyWords.mapgenRoomListHeadToken_833A9C = 0
	}
	layout.startingRoom, layout.expansionHead = 0, 0
	layout.connector = mapgenConnectorWorkspace{}
	layout.resetRanking()
}

func occupyMapgenRoom(room *mapgenRoomGeometry) int32 {
	return legacyMapgenLayout.occupyRoom(room)
}

func (layout *mapgenLayout) occupyRoom(room *mapgenRoomGeometry) int32 {
	token := registerMapgenPointer(unsafe.Pointer(room))
	if token == 0 {
		return 0
	}
	return mapgenSetRoomCells(room, token, layout.cellAt_520E60)
}

type mapgenRectBounds struct {
	min, max mapgenWorldPoint
}

type mapGenOccupiedRect5227B0 struct {
	transient   uint32
	bounds      mapgenRectBounds
	objectIndex int32
	next        uint32
}

var (
	_ [28]byte = [unsafe.Sizeof(mapGenOccupiedRect5227B0{})]byte{}
	_ [4]byte  = [unsafe.Offsetof(mapGenOccupiedRect5227B0{}.bounds)]byte{}
	_ [8]byte  = [unsafe.Offsetof(mapgenRectBounds{}.max)]byte{}
	_ [20]byte = [unsafe.Offsetof(mapGenOccupiedRect5227B0{}.objectIndex)]byte{}
	_ [24]byte = [unsafe.Offsetof(mapGenOccupiedRect5227B0{}.next)]byte{}
)

func mapGenAddOccupiedRect521BC0(head *uint32, pos *types.Pointf, width, height float32,
	allocate func() (*mapGenOccupiedRect5227B0, uint32)) *mapGenOccupiedRect5227B0 {
	rect, token := allocate()
	if rect == nil {
		return nil
	}
	*rect = mapGenOccupiedRect5227B0{
		bounds: mapgenRectBounds{
			min: mapgenWorldPoint{x: pos.X, y: pos.Y},
			max: mapgenWorldPoint{
				x: addX87Float32MemoryAndStore(width, pos.X),
				y: addX87Float32MemoryAndStore(height, pos.Y),
			},
		},
		next: *head,
	}
	*head = token
	return rect
}

func mapGenClearTransientOccupiedRects521C10(head *uint32, resolve func(uint32) *mapGenOccupiedRect5227B0,
	release func(*mapGenOccupiedRect5227B0)) {
	link := head
	for token := *head; token != 0; {
		rect := resolve(token)
		if rect == nil {
			return
		}
		next := rect.next
		if rect.transient == 1 {
			*link = next
			release(rect)
		} else {
			link = &rect.next
		}
		token = next
	}
}

func mapGenOccupiedRectInterior(bounds mapgenRectBounds) (left, top, right, bottom float64) {
	const border = 0.5
	return addFloat64TowardZero(float64(bounds.min.x), border),
		addFloat64TowardZero(float64(bounds.min.y), border),
		addFloat64TowardZero(float64(bounds.max.x), -border),
		addFloat64TowardZero(float64(bounds.max.y), -border)
}

func mapGenOccupiedRectInside521EB0(room, rect mapgenRectBounds) bool {
	left, top, right, bottom := mapGenOccupiedRectInterior(rect)
	// The original upper-bound branches accept unordered comparisons.
	return left >= float64(room.min.x) && !(right > float64(room.max.x)) &&
		top >= float64(room.min.y) && !(bottom > float64(room.max.y))
}

func mapGenOccupiedRectsIntersect521F10(token uint32, candidate *mapGenOccupiedRect5227B0,
	resolve func(uint32) *mapGenOccupiedRect5227B0) *mapGenOccupiedRect5227B0 {
	left, top, right, bottom := mapGenOccupiedRectInterior(candidate.bounds)
	edges := mapgenRectBounds{
		min: mapgenWorldPoint{x: storeFloat32TowardZero(left), y: storeFloat32TowardZero(top)},
		max: mapgenWorldPoint{x: storeFloat32TowardZero(right), y: storeFloat32TowardZero(bottom)},
	}
	for token != 0 {
		node := resolve(token)
		if node == nil {
			return nil
		}
		if node != candidate {
			otherLeft, otherTop, otherRight, otherBottom := mapGenOccupiedRectInterior(node.bounds)
			// The original keeps the other X edges in x87 registers and
			// spills its Y edges and all candidate edges to binary32.
			if !(float64(edges.min.x) >= otherRight) && float64(edges.max.x) > otherLeft &&
				!(edges.min.y >= storeFloat32TowardZero(otherBottom)) && edges.max.y > storeFloat32TowardZero(otherTop) {
				return node
			}
		}
		token = node.next
	}
	return nil
}

func mapGenResolveOccupiedRect(token uint32) *mapGenOccupiedRect5227B0 {
	return (*mapGenOccupiedRect5227B0)(resolveMapgenPointer(uintptr(token)))
}

func mapGenAllocateOccupiedRect() (*mapGenOccupiedRect5227B0, uint32) {
	raw := allocateMapgenMemory(1, unsafe.Sizeof(mapGenOccupiedRect5227B0{}))
	if raw == nil {
		return nil, 0
	}
	token := registerMapgenPointer(raw)
	if token == 0 {
		game4SupportReleaseMemory(raw)
		return nil, 0
	}
	return (*mapGenOccupiedRect5227B0)(raw), token
}

func mapGenReleaseOccupiedRect(rect *mapGenOccupiedRect5227B0) {
	raw := unsafe.Pointer(rect)
	forgetMapgenPointer(raw)
	game4SupportReleaseMemory(raw)
}

func addMapgenOccupiedRect(room *mapgenRoomRecord, pos *types.Pointf, width, height float32) *mapGenOccupiedRect5227B0 {
	if room == nil || pos == nil {
		return nil
	}
	return mapGenAddOccupiedRect521BC0(&room.occupiedRects, pos, width, height, mapGenAllocateOccupiedRect)
}
