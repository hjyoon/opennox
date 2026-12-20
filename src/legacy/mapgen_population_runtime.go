package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type mapgenPopulateTheme struct {
	mapgenThemeAlgorithm
	_            [0x218 - unsafe.Sizeof(mapgenThemeAlgorithm{})]byte
	ambientColor [3]uint32 // +0x218
}

type mapgenPopulateRoom struct {
	mapgenRoomGeometry
	flags         uint32
	_             [mapGenOccupiedRectHeadOffset - unsafe.Sizeof(mapgenRoomGeometry{}) - 4]byte
	occupiedRects uint32
	decor         uint32
}

var (
	_ [0x218]byte = [unsafe.Offsetof(mapgenPopulateTheme{}.ambientColor)]byte{}
	_ [0x224]byte = [unsafe.Sizeof(mapgenPopulateTheme{})]byte{}
	_ [52]byte    = [unsafe.Offsetof(mapgenPopulateRoom{}.flags)]byte{}
	_ [368]byte   = [unsafe.Offsetof(mapgenPopulateRoom{}.occupiedRects)]byte{}
	_ [372]byte   = [unsafe.Offsetof(mapgenPopulateRoom{}.decor)]byte{}
)

type mapgenFinishPopulateAccess struct {
	setFlags        func()
	makeExit        func(*mapgenPopulateTheme) bool
	printNoExit     func(int32)
	maxRoomDistance func()
	firstRoom       func() *mapgenPopulateRoom
	nextRoom        func(*mapgenPopulateRoom) *mapgenPopulateRoom
	decorate        func(*mapgenPopulateTheme, *mapgenPopulateRoom)
	resolveRect     func(uint32) *mapGenOccupiedRect5227B0
	selectCrystal   func(blue bool)
	fillCrystal     func(*mapGenOccupiedRect5227B0, int32, int32)
	playerStart     func(mapgenWorldPoint)
	setAmbientColor func(*[3]uint32)
	cleanup         func()
}

func mapgenFinishPopulate(theme *mapgenPopulateTheme, access mapgenFinishPopulateAccess) {
	if theme == nil {
		return
	}
	access.setFlags()
	if !access.makeExit(theme) {
		for line := int32(848); line <= 850; line++ {
			access.printNoExit(line)
		}
	}
	access.maxRoomDistance()
	for room := access.firstRoom(); room != nil; room = access.nextRoom(room) {
		access.setFlags()
		if room.decor != 0 && room.flags&2 == 0 {
			access.decorate(theme, room)
		}
		// 0052296E reads DEBUG after decorating the room.
		if theme.debug == 0 {
			continue
		}
		for token := room.occupiedRects; token != 0; {
			rect := access.resolveRect(token)
			if rect == nil {
				break
			}
			access.selectCrystal(rect.transient != 0)
			cols := mapgenCrystalTileCount(rect.bounds.min.x, rect.bounds.max.x)
			rows := mapgenCrystalTileCount(rect.bounds.min.y, rect.bounds.max.y)
			access.fillCrystal(rect, cols, rows)
			token = rect.next
		}
	}
	// The original reads the root again after decor and crystal placement.
	if root := access.firstRoom(); root != nil {
		access.playerStart(mapgenWorldPoint{
			x: mapgenPlayerStartCoordinate_5229ED(root.bounds[0], root.bounds[2]),
			y: mapgenPlayerStartCoordinate_5229ED(root.bounds[1], root.bounds[3]),
		})
	}
	access.setAmbientColor(&theme.ambientColor)
	access.cleanup()
}

func mapgenPlayerStartCoordinate_5229ED(minimum, maximum legacyUint32) float32 {
	// GAME.EXE loads the maximum, then adds the minimum as a memory operand.
	upper := loadX87Float32(math.Float32frombits(uint32(maximum)))
	sum := addX87Float32Memory(upper, math.Float32frombits(uint32(minimum)))
	return storeFloat32TowardZero(mulX87Float32Memory(sum, 0.5))
}

func mapgenCrystalTileCount(minimum, maximum float32) int32 {
	extent := addFloat64TowardZero(float64(maximum), -float64(minimum))
	biased := addFloat64TowardZero(extent, 0.5)
	return x87TruncQwordLow(mulFloat64TowardZero(biased, mapgenWorldToCellScale))
}

func finishMapgenPopulation(theme *mapgenPopulateTheme) {
	mapgenFinishPopulate(theme, mapgenFinishPopulateAccess{
		setFlags: func() { setMapgenProgress(0x9d) },
		makeExit: func(theme *mapgenPopulateTheme) bool {
			return makeMapgenExit((*mapgenExitTheme)(unsafe.Pointer(theme)))
		},
		printNoExit: func(_ int32) {
			text := loadLocalizedString("NoExit", `C:\NoxPost\src\Server\MapGen\Generate\populate.c`)
			broadcastFormattedPlayerText(0, text, formatArguments{})
		},
		maxRoomDistance: func() { _ = mapgenRoomRanking.maxDistance },
		firstRoom: func() *mapgenPopulateRoom {
			return (*mapgenPopulateRoom)(resolveMapgenPointer(uintptr(mapArchive.startingRoomToken_74EFD8)))
		},
		nextRoom: func(room *mapgenPopulateRoom) *mapgenPopulateRoom {
			return (*mapgenPopulateRoom)(unsafe.Pointer(mapgenNextSortedRoom((*mapgenRankedRoom)(unsafe.Pointer(room)))))
		},
		decorate: func(theme *mapgenPopulateTheme, room *mapgenPopulateRoom) {
			populateMapgenRoomDecor((*mapgenDecorByte)(unsafe.Pointer(theme)), (*mapgenDecorByte)(unsafe.Pointer(room)))
		},
		resolveRect: mapGenResolveOccupiedRect,
		selectCrystal: func(blue bool) {
			name := "CrystalRed"
			if blue {
				name = "CrystalBlue"
			}
			selectMapgenTileByName_51D4D0(alloc.InternCString(name))
		},
		fillCrystal: func(rect *mapGenOccupiedRect5227B0, cols, rows int32) {
			fillMapgenTileRectangle_5245A0(&rect.bounds.min, cols, rows, mapgenPlaceFillTile)
		},
		playerStart: func(position mapgenWorldPoint) {
			selectMapgenObjectType("PlayerStart")
			spawnMapgenObject(&position)
		},
		setAmbientColor: func(source *[3]uint32) {
			color := ambientMapColor()
			for i := range color {
				color[i] = source[i]
			}
		},
		cleanup: freeMapgenAreaRecords,
	})
}
