package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	mapgenPrefabStartOrderOffset_833AB8   = 2487588 // GAME.EXE 0x525E3E initializes the shuffled start order.
	mapgenPrefabStartCursorOffset_833ACC  = 2487608 // GAME.EXE 0x52628A advances the next start index.
	mapgenFirstPrefabStartXOffset_833AD0  = 2487612 // GAME.EXE 0x525EB0 stores the first start's X coordinate.
	mapgenFirstPrefabStartYOffset_833AD4  = 2487616 // GAME.EXE 0x525EBD stores the first start's Y coordinate.
	mapgenFourthPrefabStartXOffset_833AE8 = 2487636 // GAME.EXE 0x5260CF stores the fourth start's X coordinate.
	mapgenFourthPrefabStartYOffset_833AEC = 2487640 // GAME.EXE 0x5260D4 stores the fourth start's Y coordinate.
	mapgenFifthPrefabStartXOffset_833AF0  = 2487644 // GAME.EXE 0x52609B clears the fifth start's X coordinate.
	mapgenFifthPrefabStartYOffset_833AF4  = 2487648 // GAME.EXE 0x5260DA clears the fifth start's Y coordinate.
)

func mapgenDisplacedPosition(room, blocker *mapgenRoomGeometry) (mapgenWaypointPoint, bool) {
	x, y := int32(room.grid[0]), int32(room.grid[1])
	bx, by := int32(blocker.grid[0]), int32(blocker.grid[1])
	margins := [4]int32{
		by + int32(blocker.cellDimensions[1]) - y,
		y + int32(room.cellDimensions[1]) - by,
		bx + int32(blocker.cellDimensions[0]) - x,
		x + int32(room.cellDimensions[0]) - bx,
	}
	direction, distance := -1, int32(99999)
	// The original tie order is Y+, Y-, X+, X-.
	for candidate, size := range margins {
		if size < distance {
			direction, distance = candidate, size
		}
	}
	if direction < 0 {
		return mapgenWaypointPoint{}, false
	}

	axis := 1 - direction/2
	position := mapgenWaypointPoint{x: mapgenRoomFloat(room.position[0]), y: mapgenRoomFloat(room.position[1])}
	coordinate := [...]*mapgenDecorFloat{&position.x, &position.y}[axis]
	delta := mulFloat64TowardZero(float64(distance), mapgenCellSize)
	if direction%2 != 0 {
		delta = -delta
	}
	*coordinate = mapgenDecorFloat(storeFloat32TowardZero(addFloat64TowardZero(float64(*coordinate), delta)))
	return position, true
}

func mapgenDisplaceRoom_5212B0(room, blocker *mapgenRoomGeometry, move func(*mapgenRoomGeometry, mapgenWaypointPoint) *mapgenRoomGeometry) bool {
	var position mapgenWaypointPoint
	for attempt := 0; attempt < 25; attempt++ {
		// GAME.EXE 0052138C reuses the last computed position when all
		// four distances are at or above the cutoff on a later attempt.
		if next, ok := mapgenDisplacedPosition(room, blocker); ok {
			position = next
		} else if attempt == 0 {
			return false
		}
		blocker = move(room, position)
		if blocker == nil {
			return true
		}
	}
	return false
}

func (layout *mapgenLayout) shiftPrefabRoom(room, blocker *mapgenRoomGeometry) bool {
	return mapgenDisplaceRoom_5212B0(room, blocker, func(room *mapgenRoomGeometry, position mapgenWaypointPoint) *mapgenRoomGeometry {
		setMapgenRoomPosition_521880(room, &position)
		blocker := layout.findRoomAt_521200(room)
		if blocker == nil {
			return nil
		}
		return &blocker.mapgenRoomGeometry
	})
}

type mapgenPrefabStartsWorkspace struct {
	count  legacyUint32
	cursor uint32
	order  [5]uint32
	cells  [10]uint32
}

type mapgenPrefabStartStores struct {
	count  *legacyUint32
	cursor *uint32
	order  *[5]uint32
	cells  [10]*uint32
}

func (layout *mapgenLayout) prefabStartStores() mapgenPrefabStartStores {
	if layout == &legacyMapgenLayout {
		return mapgenPrefabStartStores{
			count:  &legacyWords.mapgenPrefabStartCount_833AF8,
			cursor: memmap.PtrUint32(0x5D4594, mapgenPrefabStartCursorOffset_833ACC),
			order:  memmap.PtrT[[5]uint32](0x5D4594, mapgenPrefabStartOrderOffset_833AB8),
			cells:  mapgenPrefabStartCells(),
		}
	}
	starts := &layout.prefabStarts
	stores := mapgenPrefabStartStores{count: &starts.count, cursor: &starts.cursor, order: &starts.order}
	for i := range stores.cells {
		stores.cells[i] = &starts.cells[i]
	}
	return stores
}

func mapgenPrefabStartCells() [10]*uint32 {
	// The second and third pairs share addressable storage with native callers.
	return [10]*uint32{
		memmap.PtrUint32(0x5D4594, mapgenFirstPrefabStartXOffset_833AD0), memmap.PtrUint32(0x5D4594, mapgenFirstPrefabStartYOffset_833AD4),
		(*uint32)(unsafe.Pointer(&legacyAddressableWords.mapgenSecondPrefabStartXBits_833AD8)), (*uint32)(unsafe.Pointer(&legacyAddressableWords.mapgenSecondPrefabStartYBits_833ADC)),
		(*uint32)(unsafe.Pointer(&legacyAddressableWords.mapgenThirdPrefabStartXBits_833AE0)), (*uint32)(unsafe.Pointer(&legacyAddressableWords.mapgenThirdPrefabStartYBits_833AE4)),
		memmap.PtrUint32(0x5D4594, mapgenFourthPrefabStartXOffset_833AE8), memmap.PtrUint32(0x5D4594, mapgenFourthPrefabStartYOffset_833AEC),
		memmap.PtrUint32(0x5D4594, mapgenFifthPrefabStartXOffset_833AF0), memmap.PtrUint32(0x5D4594, mapgenFifthPrefabStartYOffset_833AF4),
	}
}

func mapgenWritePrefabStarts(count int32, size float32, roll func() int32, coordinate func() float32, write func(int, float32)) {
	switch count {
	case 1:
		write(0, coordinate())
		write(1, coordinate())
	case 2:
		if roll() >= 50 {
			write(0, -size)
			write(1, coordinate())
			write(2, size)
			write(3, coordinate())
		} else {
			write(0, coordinate())
			write(1, -size)
			write(2, coordinate())
			write(3, size)
		}
	case 3:
		var positions [6]float32
		switch roll := roll(); {
		case roll < 25:
			positions = [6]float32{-size, -size, size, -size, 0, size}
		case roll < 50:
			positions = [6]float32{-size, size, size, size, 0, -size}
		case roll < 75:
			positions = [6]float32{size, -size, size, size, -size, 0}
		default:
			positions = [6]float32{-size, -size, -size, size, size, 0}
		}
		for index, value := range positions {
			write(index, value)
		}
	case 4, 5:
		for index, value := range [...]float32{-size, -size, size, -size, -size, size, size, size, 0, 0} {
			write(index, value)
		}
	}
}

func mapgenShufflePrefabStarts(order *[5]uint32, liveCount *legacyUint32, random func(int32, int32) int32) {
	count := int32(*liveCount)
	switch {
	case count <= 0 || count > int32(len(order)):
		return
	case count == 1:
		order[0] = 0
	case count == 2:
		// 00525ED6 draws before either entry is written.
		if random(0, 100) >= 50 {
			order[0], order[1] = 1, 0
		} else {
			order[0], order[1] = 0, 1
		}
	default:
		for i := range order[:count] {
			order[i] = uint32(i)
		}
		for i := int32(0); i < count && count <= int32(len(order)); i++ {
			index := random(0, count-2)
			order[index], order[index+1] = order[index+1], order[index]
			// 00525E7C rereads the count before the next draw.
			count = int32(*liveCount)
		}
	}
}

func (layout *mapgenLayout) preparePrefabStarts(theme *mapgenPrefabTheme) {
	layout.preparePrefabStarts_525DF0(theme, mapgenRandomRange, mapgenRandomFloat)
}

func (layout *mapgenLayout) preparePrefabStarts_525DF0(theme *mapgenPrefabTheme, rangeDraw func(int32, int32) int32, coordDraw func(float32, float32) float64) {
	count := min(theme.prefabCount, 5)
	// GAME.EXE 00525DF9 stores the halved radius before selecting starts.
	size := storeFloat32TowardZero(loadX87Float32(theme.radius) * 0.5)
	stores := layout.prefabStartStores()
	*stores.cursor = 0
	liveCount := stores.count
	*liveCount = legacyUint32(count)
	if count <= 0 {
		return
	}
	mapgenShufflePrefabStarts(stores.order, liveCount, rangeDraw)
	mapgenWritePrefabStarts(int32(*liveCount), size,
		func() int32 { return rangeDraw(0, 100) },
		func() float32 { return storeFloat32TowardZero(coordDraw(-size, size)) },
		func(index int, value float32) { *stores.cells[index] = math.Float32bits(value) })
}

// positionPrefabRoom_526260 copies and snaps the next shuffled start.
func (layout *mapgenLayout) positionPrefabRoom_526260(room *mapgenRoomGeometry, destination *mapgenWaypointPoint) int64 {
	stores := layout.prefabStartStores()
	var index uint32
	if layout == &legacyMapgenLayout {
		index = memmap.Uint32(0x5D4594, mapgenPrefabStartOrderOffset_833AB8+4*uintptr(*stores.cursor))
	} else {
		index = stores.order[*stores.cursor]
	}
	// The output can share storage with a start coordinate or the room dimensions.
	destination.x = mapgenRoomFloat(legacyUint32(*stores.cells[2*index]))
	destination.y = mapgenRoomFloat(legacyUint32(*stores.cells[2*index+1]))
	*stores.cursor++
	destination.x = mapgenCenterPrefabCoordinate(destination.x, mapgenRoomFloat(room.dimensions[0]))
	destination.y = mapgenCenterPrefabCoordinate(destination.y, mapgenRoomFloat(room.dimensions[1]))
	destination.x, _ = mapgenSnapPrefabCoordinate(destination.x)
	var yCell int64
	destination.y, yCell = mapgenSnapPrefabCoordinate(destination.y)
	return yCell
}

func mapgenCenterPrefabCoordinate(start, extent mapgenDecorFloat) mapgenDecorFloat {
	half := mulFloat64TowardZero(loadX87Float32(float32(extent)), 0.5)
	// FSUBR computes start minus half of the extent and preserves a NaN's sign.
	if !math.IsNaN(half) {
		half = -half
	}
	return mapgenDecorFloat(storeFloat32TowardZero(addX87Float32Memory(half, float32(start))))
}

func mapgenSnapPrefabCoordinate(center mapgenDecorFloat) (mapgenDecorFloat, int64) {
	scaled := mulFloat64TowardZero(loadX87Float32(float32(center)), mapgenWorldToCellScale)
	cell := x87TruncQword(scaled)
	// 005262C0 and 005262DE load only the signed low 32 bits for the world coordinate.
	world := mulFloat64TowardZero(float64(int32(cell)), mapgenCellSize)
	return mapgenDecorFloat(storeFloat32TowardZero(world)), cell
}

func mapgenPrefabRoomCells(size float32, maxMarkerCount uint32) legacyInt32 {
	scaled := mulFloat64TowardZero(loadX87Float32(size), mapgenWorldToCellScale)
	grid := x87TruncQwordLow(addX87Float32Memory(scaled, 0.5))
	return legacyInt32(4*maxMarkerCount + uint32(grid))
}

func (layout *mapgenLayout) makePrefabRoom_526100(theme *mapgenThemeAlgorithm, prefab *mapgenThemePrefabRecord, world *server.Server) legacyInt32 {
	if theme == nil || prefab == nil || !mapgenPrefabAnalyzeEntry5262F0(theme, prefab, world) {
		return 0
	}
	width := mapgenPrefabRoomCells(prefab.width, prefab.maxMarkerCount)
	height := mapgenPrefabRoomCells(prefab.height, prefab.maxMarkerCount)
	room := allocateMapgenRoom(int32(width), int32(height))
	// GAME.EXE 00526166 publishes the allocation result, including zero.
	prefab.room = mapgenRoomToken(room)
	if room == nil {
		return 0
	}
	geometry := &room.mapgenRoomGeometry
	var position mapgenWaypointPoint
	layout.positionPrefabRoom_526260(geometry, &position)
	setMapgenRoomPosition_521880(geometry, &position)

	blocker := layout.findRoomAt_521200(geometry)
	canPlace := blocker == nil || layout.shiftPrefabRoom(geometry, &blocker.mapgenRoomGeometry)
	if !mapgenRoomWithinTheme(geometry, theme.radius) || !canPlace {
		mapgenReleaseListedRoom(room)
		prefab.room = 0
		return 0
	}

	layout.addRoom(room)
	room.flags |= 2
	relative := 2 * prefab.maxMarkerCount
	for i := range prefab.markers {
		marker := &prefab.markers[i]
		if marker.present != 0 {
			marker.x += int32(relative + uint32(geometry.grid[0]))
			marker.y += int32(relative + uint32(geometry.grid[1]))
		}
	}
	return 1
}

func mapgenInitializePrefabExitTypes() {
	if mapArchive.northPrefab != 0 {
		return
	}
	mapArchive.northPrefab = uint32(GetServer().S().Types.IndByID("ExitNorthMarker"))
	for i, name := range [...]string{"ExitSouthMarker", "ExitEastMarker", "ExitWestMarker"} {
		*memmap.PtrUint32(0x5D4594, uintptr(mapgenPrefabSouthMarkerTypeOffset_833B00+4*i)) = uint32(GetServer().S().Types.IndByID(name))
	}
}

func (layout *mapgenLayout) initialPrefabs(theme *mapgenPrefabTheme, place func(*mapgenThemePrefabRecord) bool) bool {
	mapgenInitializePrefabExitTypes()
	layout.preparePrefabStarts(theme)
	const maxInitialPrefabs = 5
	placed := 0
	for _, required := range [...]bool{true, false} {
		// 00525D78 and 00525DAF each read the current list head.
		for record := mapgenResolveThemePrefab(theme.prefabHead); record != nil; record = mapgenResolveThemePrefab(record.next) {
			if (record.required != 0) != required {
				continue
			}
			if placed == maxInitialPrefabs {
				return !required
			}
			if !place(record) {
				return false
			}
			record.placed = 1
			placed++
		}
	}
	return true
}

func (layout *mapgenLayout) placeInitialPrefabs(theme *mapgenPrefabTheme, world *server.Server) bool {
	if theme == nil {
		return false
	}
	return layout.initialPrefabs(theme, func(prefab *mapgenThemePrefabRecord) bool {
		return layout.makePrefabRoom_526100(&theme.mapgenThemeAlgorithm, prefab, world) != 0
	})
}
