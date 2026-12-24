package legacy

import (
	"unsafe"

	"github.com/opennox/libs/wall"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type floorEditStorage struct {
	freeSubtiles_663EC8        server.FloorSubtileFreeList
	edgeSelectionActive_8341F0 uint32    // GAME.EXE 008341F0.
	_                          [3]uint32 // Reserved to retain the C storage offsets.
	floodCount                 uint32
}

var floorEditorState, _ = alloc.New(floorEditStorage{})

type mapStagedFloorLayer = server.StagedFloorLayer
type mapStagedFloorTile = server.StagedFloorTile

func mapStageFloorTile5040A0(x, y int32, kind byte) *mapStagedFloorTile {
	return mapStageFloorTileInWorld_5040A0(x, y, kind, nil)
}

func mapStageFloorTileInWorld_5040A0(x, y int32, kind byte, world *server.Server) *mapStagedFloorTile {
	entry := (*mapStagedFloorTile)(game4SupportAllocate(1, unsafe.Sizeof(mapStagedFloorTile{})))
	if entry == nil {
		return nil
	}
	entry.Layer = (*mapStagedFloorLayer)(game4SupportAllocate(1, unsafe.Sizeof(mapStagedFloorLayer{})))
	if entry.Layer == nil {
		game4SupportReleaseMemory(unsafe.Pointer(entry))
		return nil
	}
	entry.Next = nil
	head := stagedFloorTileHeadInWorld(world)
	entry.Previous = *head
	if entry.Previous != nil {
		entry.Previous.Next = entry
	}
	*head = entry
	if world != nil {
		world.MapgenStaging.TileCount++
	} else {
		*memmap.PtrUint32(0x5D4594, stagedMapFloorTileCountOffset_75ADDC)++
	}
	entry.LayerKind = kind
	// GAME.EXE keeps the X product in x87 precision and reloads Y from
	// its binary32 store before applying the half-tile offset.
	const tileStep = 2 * wall.GridStep
	tileX := float64(int64(x) * tileStep)
	tileY := storeFloat32TowardZero(float64(int64(y) * tileStep))
	if kind == 1 {
		tileX += wall.GridStep
	} else {
		tileY = addX87Float32MemoryAndStore(tileY, wall.GridStep)
	}
	entry.X, entry.Y = storeFloat32TowardZero(tileX), tileY
	return entry
}

func FreeMapgenTileList503F40() {
	freeMapgenTileListInWorld_503F40(nil)
}

func freeMapgenTileListInWorld_503F40(world *server.Server) {
	head := stagedFloorTileHeadInWorld(world)
	subtiles := floorSubtileFreeListInWorld(world)
	for entry := *head; entry != nil; {
		next := entry.Previous
		if entry.Layer != nil {
			subtiles.PutList(&entry.Layer.Subtiles)
			game4SupportFree(unsafe.Pointer(entry.Layer))
		}
		game4SupportFree(unsafe.Pointer(entry))
		entry = next
	}
	*head = nil
}

func floorSubtileFreeListInWorld(world *server.Server) *server.FloorSubtileFreeList {
	if world != nil {
		return world.Floor.SubtileFreeList()
	}
	return &floorEditorState.freeSubtiles_663EC8
}

func newFloorSubtileInWorld(world *server.Server, fields floorTileFields) *tileListNativeNode411350 {
	if world != nil {
		return world.Floor.NewSubtile(fields)
	}
	return floorEditorState.freeSubtiles_663EC8.Take(fields, func() *[server.FloorSubtileBatchSize]tileListNativeNode411350 {
		return (*[server.FloorSubtileBatchSize]tileListNativeNode411350)(unsafe.Pointer(allocateFloorSubtileBatch(server.FloorSubtileBatchSize)))
	})
}

func freeFloorSubtile(node *tileListNativeNode411350) *tileListNativeNode411350 {
	floorEditorState.freeSubtiles_663EC8.Put(node)
	return node
}

func freeFloorSubtiles(head **tileListNativeNode411350) {
	floorEditorState.freeSubtiles_663EC8.PutList(head)
}

func Nox_xxx_tileFreeTileOne_4221E0(ptr unsafe.Pointer) {
	freeFloorSubtile((*tileListNativeNode411350)(ptr))
}
