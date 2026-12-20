package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/types"
)

const mapgenRoomRecordSize = 0x178

type mapgenRoomThemeDimensions struct {
	_          [32]byte
	sizeBounds [2]mapgenDimension
	_          [16]byte
	extraDraw  legacyUint32
}

func mapgenInitRoomGeometry(room *mapgenRoomGeometry, width, height int32) {
	room.kind = 1
	room.cellDimensions = [2]mapgenDimension{mapgenDimension(width), mapgenDimension(height)}
	for i, cells := range room.cellDimensions {
		size := mulFloat64TowardZero(float64(cells), mapgenCellSize)
		room.dimensions[i] = legacyUint32(math.Float32bits(storeFloat32TowardZero(size)))
	}
}

func mapgenPrepareRoomDimensions(theme *mapgenRoomThemeDimensions, between func(int32, int32) int32, draw func(int32, int32)) (int32, int32) {
	first, second := int32(theme.sizeBounds[0]), int32(theme.sizeBounds[1])
	minimumHeight := first - second
	width := max(5, between(first, second))
	heightBound := int32(mulFloat64TowardZero(float64(width), 0x1.333334p-2))
	height := max(minimumHeight, 5, between(width, heightBound))
	if theme.extraDraw != 0 {
		draw(0, 2)
	}
	return width, height
}

func allocateMapgenRoom(width, height int32) *mapgenRankedRoom {
	raw := allocateMapgenMemory(1, mapgenRoomRecordSize)
	if raw == nil {
		return nil
	}
	if registerMapgenPointer(raw) == 0 {
		game4SupportReleaseMemory(raw)
		return nil
	}
	room := (*mapgenRankedRoom)(raw)
	mapgenInitRoomGeometry(&room.mapgenRoomGeometry, width, height)
	return room
}

func prepareMapgenRoom(theme *mapgenRoomThemeDimensions) *mapgenRankedRoom {
	if theme == nil {
		return nil
	}
	width, height := mapgenPrepareRoomDimensions(theme, mapgenRandomCentered, func(low, high int32) {
		mapgenRandomRange(low, high)
	})
	return allocateMapgenRoom(width, height)
}

type mapgenRoomListNode struct {
	_          [56]byte
	next, prev uint32
}

type mapgenRoomList struct {
	head  *mapgenRoomListNode
	token uint32
}

var mapgenRooms mapgenRoomList

func mapgenNextListedRoom(room *mapgenRoomListNode, resolve func(uint32) *mapgenRoomListNode) *mapgenRoomListNode {
	if room == nil {
		return nil
	}
	return resolve(room.next)
}

func (list *mapgenRoomList) add(room *mapgenRoomListNode, register func(*mapgenRoomListNode) uint32) bool {
	token := register(room)
	oldHead := register(list.head)
	if token == 0 {
		return false
	}
	room.prev = 0
	room.next = oldHead
	if list.head != nil {
		list.head.prev = token
	}
	list.head, list.token = room, token
	return true
}

func (list *mapgenRoomList) remove(room *mapgenRoomListNode, resolve func(uint32) *mapgenRoomListNode, register func(*mapgenRoomListNode) uint32) {
	if prev := resolve(room.prev); prev != nil {
		prev.next = room.next
	} else {
		list.head = mapgenNextListedRoom(room, resolve)
		list.token = register(list.head)
	}
	if next := mapgenNextListedRoom(room, resolve); next != nil {
		next.prev = room.prev
	}
}

func (list *mapgenRoomList) releaseAll(resolve func(uint32) *mapgenRoomListNode, release func(*mapgenRoomListNode)) {
	for room := list.head; room != nil; {
		next := mapgenNextListedRoom(room, resolve)
		release(room)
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

func mapgenRegisterListedRoom(room *mapgenRoomListNode) uint32 {
	return registerMapgenPointer(unsafe.Pointer(room))
}

func mapgenResolveListedRoom(token uint32) *mapgenRoomListNode {
	return (*mapgenRoomListNode)(resolveMapgenPointer(uintptr(token)))
}

func mapgenReleaseListedRoom(room *mapgenRoomListNode) {
	raw := unsafe.Pointer(room)
	mapgenReleaseRoomRectangles(mapgenRoomRectList(raw), mapGenResolveOccupiedRect, mapGenReleaseOccupiedRect)
	forgetMapgenPointer(raw)
	game4SupportReleaseMemory(raw)
}

func addMapgenListedRoom(room *mapgenRoomListNode) int32 {
	if !mapgenRooms.add(room, mapgenRegisterListedRoom) {
		return 0
	}
	legacyWords.mapgenRoomListHeadToken_833A9C = legacyUint32(mapgenRooms.token)
	return occupyMapgenRoom((*mapgenRoomGeometry)(unsafe.Pointer(room)))
}

func removeMapgenListedRoom(room *mapgenRoomListNode) int32 {
	if room == nil {
		return 0
	}
	mapgenRooms.remove(room, mapgenResolveListedRoom, mapgenRegisterListedRoom)
	legacyWords.mapgenRoomListHeadToken_833A9C = legacyUint32(mapgenRooms.token)
	return mapgenSetRoomCells((*mapgenRoomGeometry)(unsafe.Pointer(room)), 0, mapgenCurrentGrid().at)
}

func releaseMapgenRoomList() {
	mapgenRooms.releaseAll(mapgenResolveListedRoom, mapgenReleaseListedRoom)
	legacyWords.mapgenRoomListHeadToken_833A9C = 0
	resetMapgenRoomRanking()
}

func occupyMapgenRoom(room *mapgenRoomGeometry) int32 {
	token := registerMapgenPointer(unsafe.Pointer(room))
	if token == 0 {
		return 0
	}
	return mapgenSetRoomCells(room, token, mapgenCurrentGrid().at)
}

const mapGenOccupiedRectHeadOffset = 368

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

func mapgenRoomRectList(room unsafe.Pointer) *uint32 {
	return (*uint32)(unsafe.Add(room, mapGenOccupiedRectHeadOffset))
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

func addMapgenOccupiedRect(room unsafe.Pointer, pos *types.Pointf, width, height float32) *mapGenOccupiedRect5227B0 {
	if room == nil || pos == nil {
		return nil
	}
	return mapGenAddOccupiedRect521BC0(mapgenRoomRectList(room), pos, width, height, mapGenAllocateOccupiedRect)
}
