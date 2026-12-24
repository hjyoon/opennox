package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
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

func game4TilesDefaultServices(world *server.Server) game4TilesServices {
	return game4TilesServices{
		snapshot:  snapshotMapgenTileState_4D3C70,
		restore:   restoreMapgenTileState_4D3C50,
		image:     func(value int32) { selectMapgenTile_51D540(value) },
		variation: func(value int32) { selectMapgenTileVariantInWorld_51D570(world, value) },
		mode:      func(value int32) { setMapgenVariantMode_51D5C0(value) },
		base: func(at *mapgenWaypointPoint) {
			paintMapgenTileInWorld(world, (*mapgenWorldPoint)(unsafe.Pointer(at)))
		},
		byte3: func(value int32) { selectMapgenFloorEdge_544070(value, world) },
		byte4: func(value int32) { selectMapgenFloorEdgeVariant_5440A0(value, world) },
		subtile: func(at *mapgenWaypointPoint) {
			paintMapgenSubtile_544310(at, func(x, y, dx, dy int32, brush *mapgenFloorBrush) int32 {
				return mapgenPlaceTileQuarterInWorld(world, x, y, dx, dy, brush)
			})
		},
	}
}

// Test-only overrides replace actual external service boundaries, without
// replacing list traversal, cached/live reads, transparent lookup or arithmetic.
var game4TilesServiceFactory = game4TilesDefaultServices

func placeMapgenStagedTiles(x, y int32, world *server.Server) int32 {
	services := game4TilesServiceFactory(world)
	var transparent *int32
	if world == nil {
		transparent = memmap.PtrInt32(0x587000, 229704)
	} else {
		transparent = world.FloorTiles.TransparentTileIndex()
	}
	if *transparent == -1 {
		// GAME.EXE 0050417E compares all 17 bytes, including the final NUL.
		const name = "TransparentFloor\x00"
		tiles := floorTileDefinitionsInWorld(world).Active()
		for i := range tiles {
			if string(tiles[i].NameBuf[:len(name)]) == name {
				*transparent = int32(i)
				break
			}
		}
	}
	state := services.snapshot()
	entry := *stagedFloorTileHeadInWorld(world)
	if entry != nil {
		delta := mapgenStagedTranslation(x, y)
		var at mapgenWaypointPoint
		for entry != nil {
			at.x = mapgenDecorFloat(addX87Float32MemoryAndStore(delta.X, entry.X))
			at.y = mapgenDecorFloat(addX87Float32MemoryAndStore(delta.Y, entry.Y))
			services.image(entry.Layer.Fields.TileIndex)
			services.variation(entry.Layer.Fields.TileVariant)
			services.mode(1)
			if entry.Layer.Fields.TileIndex != *transparent {
				services.base(&at)
			}
			for node := entry.Layer.Subtiles; node != nil; node = node.Next {
				services.byte3(int32(node.EdgeIndex))
				services.byte4(int32(node.EdgeVariant))
				services.image(int32(node.TileIndex))
				services.variation(int32(node.TileVariant))
				services.subtile(&at)
			}
			entry = entry.Previous
		}
	}
	services.restore(&state)
	return 1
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
