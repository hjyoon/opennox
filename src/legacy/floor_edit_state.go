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

type mapStagedFloorLayer struct {
	fields   floorTileFields // PE32 +0x00. The subtile list follows at +0x10.
	subtiles *tileListNativeNode411350
}

type mapStagedFloorTile struct {
	layer      *mapStagedFloorLayer
	x, y       float32
	kind       byte
	prev, next *mapStagedFloorTile
}

func mapStageFloorTile5040A0(x, y int32, kind byte) *mapStagedFloorTile {
	entry := (*mapStagedFloorTile)(game4SupportAllocate(1, unsafe.Sizeof(mapStagedFloorTile{})))
	if entry == nil {
		return nil
	}
	entry.layer = (*mapStagedFloorLayer)(game4SupportAllocate(1, unsafe.Sizeof(mapStagedFloorLayer{})))
	if entry.layer == nil {
		game4SupportReleaseMemory(unsafe.Pointer(entry))
		return nil
	}
	entry.next = nil
	entry.prev = mapStaging.tileHead
	if entry.prev != nil {
		entry.prev.next = entry
	}
	mapStaging.tileHead = entry
	*memmap.PtrUint32(0x5D4594, stagedMapFloorTileCountOffset_75ADDC)++
	entry.kind = kind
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
	entry.x, entry.y = storeFloat32TowardZero(tileX), tileY
	return entry
}

func FreeMapgenTileList503F40() {
	for entry := mapStaging.tileHead; entry != nil; {
		next := entry.prev
		if entry.layer != nil {
			freeFloorSubtiles(&entry.layer.subtiles)
			game4SupportFree(unsafe.Pointer(entry.layer))
		}
		game4SupportFree(unsafe.Pointer(entry))
		entry = next
	}
	mapStaging.tileHead = nil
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
