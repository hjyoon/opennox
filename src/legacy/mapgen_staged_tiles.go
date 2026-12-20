package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

type game4TilesServices struct {
	snapshot  func() [72]byte
	restore   func(*[72]byte)
	image     func(int32)
	variation func(int32)
	mode      func(int32)
	base      func(*mapgenWaypointPoint)
	byte3     func(int32)
	byte4     func(int32)
	subtile   func(*mapgenWaypointPoint)
}

func game4TilesDefaultServices() game4TilesServices {
	return game4TilesServices{
		snapshot: func() [72]byte {
			return *mapgenTileInitState()
		},
		restore:   func(state *[72]byte) { *mapgenTileInitState() = *state },
		image:     func(value int32) { selectMapgenTile_51D540(value) },
		variation: func(value int32) { selectMapgenTileVariant_51D570(value) },
		mode:      func(value int32) { setMapgenVariantMode_51D5C0(value) },
		base:      func(at *mapgenWaypointPoint) { paintMapgenTile((*mapgenWorldPoint)(unsafe.Pointer(at))) },
		byte3:     func(value int32) { selectMapgenFloorEdge_544070(value) },
		byte4:     func(value int32) { selectMapgenFloorEdgeVariant_5440A0(value) },
		subtile:   func(at *mapgenWaypointPoint) { paintMapgenSubtile_544310(at, mapgenPlaceTileQuarter) },
	}
}

// Test-only overrides replace actual external service boundaries, without
// replacing list traversal, cached/live reads, transparent lookup or arithmetic.
var game4TilesServiceFactory = game4TilesDefaultServices

func placeMapgenStagedTiles(x, y int32) int32 {
	services := game4TilesServiceFactory()
	transparent := memmap.PtrInt32(0x587000, 229704)
	if *transparent == -1 {
		// GAME.EXE 0050417E compares all 17 bytes, including the final NUL.
		const name = "TransparentFloor\x00"
		for i := int32(0); i < int32(floorTileStorage.count); i++ {
			if string(floorTileStorage.definitions[i].NameBuf[:len(name)]) == name {
				*transparent = i
				break
			}
		}
	}
	state := services.snapshot()
	entry := mapStaging.tileHead
	if entry != nil {
		delta := mapgenStagedTranslation(x, y)
		var at mapgenWaypointPoint
		for entry != nil {
			at.x = mapgenDecorFloat(addX87Float32MemoryAndStore(delta.X, entry.x))
			at.y = mapgenDecorFloat(addX87Float32MemoryAndStore(delta.Y, entry.y))
			services.image(int32(entry.layer.fields[0]))
			services.variation(int32(entry.layer.fields[1]))
			services.mode(1)
			if uint32(entry.layer.fields[0]) != uint32(*transparent) {
				services.base(&at)
			}
			for node := entry.layer.subtiles; node != nil; node = node.Next {
				services.byte3(int32(node.EdgeIndex))
				services.byte4(int32(node.EdgeVariant))
				services.image(int32(node.TileIndex))
				services.variation(int32(node.TileVariant))
				services.subtile(&at)
			}
			entry = entry.prev
		}
	}
	services.restore(&state)
	return 1
}

func mapgenTileInitState() *[72]byte {
	return memmap.PtrT[[72]byte](mapgenTileStateBase, mapgenSelectedTileOffset_97CB60)
}

func equalCStrings(first, second unsafe.Pointer) bool {
	for offset := uintptr(0); ; offset++ {
		a := *(*byte)(unsafe.Add(first, offset))
		b := *(*byte)(unsafe.Add(second, offset))
		if a != b {
			return false
		}
		if a == 0 {
			return true
		}
	}
}
