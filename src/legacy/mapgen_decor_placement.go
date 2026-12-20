package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/types"
)

type mapGenDecorObjectPlacement struct {
	allocate func() (*mapGenOccupiedRect5227B0, uint32)
	release  func(*mapGenOccupiedRect5227B0)
	width    func(int32) float64
	height   func(int32) float64
	record   func(int32) *mapgenDecorAreaRecord
	roll     func(int32, int32) int32
	inside   func(*mapGenOccupiedRect5227B0) bool
	overlaps func(*mapGenOccupiedRect5227B0) bool
	loadArea func(int32)
	foreach  func(uint32)
	moveArea func(*types.Pointf)
}

func mapGenDecorGridPosition(cells int32, roomEdge float32) float32 {
	delta := mulFloat64TowardZero(float64(cells), mapgenCellSize)
	return storeFloat32TowardZero(addFloat64TowardZero(delta, float64(roomEdge)))
}

func mapGenDecorOppositeEdge(edge, extent float32) float32 {
	// An x87 subtraction propagates the NaN operand with its original sign.
	if !math.IsNaN(float64(extent)) {
		extent = -extent
	}
	return storeFloat32TowardZero(addFloat64TowardZero(float64(edge), float64(extent)))
}

func mapGenPlaceDecorObject521CB0(room *mapgenRoomGeometry, head *uint32, foreach *legacyUint32,
	index int32, rt mapGenDecorObjectPlacement) (placed bool) {
	rect, token := rt.allocate()
	if rect == nil {
		return false
	}
	defer func() {
		if !placed {
			rt.release(rect)
		}
	}()
	width := storeFloat32TowardZero(rt.width(index))
	height := storeFloat32TowardZero(rt.height(index))
	widthCells := x87TruncQwordLow(float64(width) * mapgenWorldToCellScale)
	heightCells := x87TruncQwordLow(float64(height) * mapgenWorldToCellScale)
	horizontal := int32(room.cellDimensions[0]) - widthCells
	vertical := int32(room.cellDimensions[1]) - heightCells
	if horizontal < 0 || vertical < 0 {
		return false
	}
	record := rt.record(index)
	if record == nil {
		return false
	}
	edge := func(index int) float32 { return math.Float32frombits(uint32(room.bounds[index])) }
	x := rt.roll(0, horizontal)
	point := types.Pointf{X: mapGenDecorGridPosition(x, edge(0))}
	y := rt.roll(0, vertical)
	point.Y = mapGenDecorGridPosition(y, edge(1))
	flags := record.attachmentFlags()
	if flags&mapgenAttachNorth != 0 {
		point.Y = edge(1)
	} else if flags&mapgenAttachSouth != 0 {
		point.Y = mapGenDecorOppositeEdge(edge(3), height)
	}
	if flags&mapgenAttachEast != 0 {
		point.X = mapGenDecorOppositeEdge(edge(2), width)
	} else if flags&mapgenAttachWest != 0 {
		point.X = edge(0)
	}
	if flags&mapgenAttachCenter != 0 {
		// Centering rereads the room dimensions after the two RNG calls.
		point.X = mapGenDecorGridPosition((int32(room.cellDimensions[0])-widthCells)/2, edge(0))
		point.Y = mapGenDecorGridPosition((int32(room.cellDimensions[1])-heightCells)/2, edge(1))
	}
	rect.transient = 1
	rect.bounds = mapgenRectBounds{
		min: mapgenWorldPoint{x: point.X, y: point.Y},
		max: mapgenWorldPoint{
			x: addX87Float32MemoryAndStore(point.X, width),
			y: addX87Float32MemoryAndStore(point.Y, height),
		},
	}
	rect.objectIndex = index
	if !rt.inside(rect) || rt.overlaps(rect) {
		return false
	}
	rt.loadArea(index)
	rt.foreach(uint32(*foreach))
	rt.moveArea(&point)
	rect.next = *head
	*head = token
	return true
}

func placeMapgenDecorArchiveObject(theme, room *mapgenDecorByte, entry *mapgenDecorEntry, index int32) bool {
	if theme == nil || room == nil || entry == nil {
		return false
	}
	head := mapgenRoomRectList(unsafe.Pointer(room))
	return mapGenPlaceDecorObject521CB0((*mapgenRoomGeometry)(unsafe.Pointer(room)), head, &entry.foreach_token, index,
		mapGenDecorObjectPlacement{
			allocate: mapGenAllocateOccupiedRect,
			release:  mapGenReleaseOccupiedRect,
			width:    mapgenArchiveWidth_502E70,
			height:   mapgenArchiveHeight_502EA0,
			record:   mapgenAreaRecordAt,
			roll:     mapgenRandomRange,
			inside: func(rect *mapGenOccupiedRect5227B0) bool {
				return mapGenOccupiedRectInside521EB0(mapGenRoomBounds5226D0(room), rect.bounds)
			},
			overlaps: func(rect *mapGenOccupiedRect5227B0) bool {
				return mapGenOccupiedRectsIntersect521F10(*head, rect, mapGenResolveOccupiedRect) != nil
			},
			loadArea: func(index int32) { selectMapgenArchiveRecord_502D70(index) },
			foreach:  func(token uint32) { applyMapgenPrefabChoices(unsafe.Pointer(theme), uintptr(token)) },
			moveArea: func(point *types.Pointf) { mapgenPlaceEntry503B30(point.X, point.Y) },
		})
}
