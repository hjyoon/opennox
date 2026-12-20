package legacy

import (
	"unsafe"

	"github.com/opennox/libs/wall"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type floorEditStorage struct {
	freeSubtiles               *tileListNativeNode411350
	edgeSelectionActive_8341F0 uint32 // GAME.EXE 008341F0.
	edgeTile                   uint32 // GAME.EXE 0097CB70. 004D3A31 selects the empty edge tile.
	edgeVariation              uint32 // GAME.EXE 0097CB74.
	brushMode                  uint32 // GAME.EXE 0097CB6C.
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

func newFloorSubtile(tile, variation, edge, edgeVariation int32) *tileListNativeNode411350 {
	node := floorEditorState.freeSubtiles
	if node == nil {
		const batch = 10
		node = allocateFloorSubtileBatch(batch)
		if node == nil {
			return nil
		}
		nodes := unsafe.Slice(node, batch)
		for i := range nodes[:batch-1] {
			nodes[i].Next = &nodes[i+1]
		}
	}
	floorEditorState.freeSubtiles = node.Next
	node.TileIndex, node.TileVariant, node.EdgeIndex, node.EdgeVariant = tile, variation, edge, edgeVariation
	node.Next = nil
	return node
}

func freeFloorSubtile(node *tileListNativeNode411350) *tileListNativeNode411350 {
	node.Next = floorEditorState.freeSubtiles
	floorEditorState.freeSubtiles = node
	return node
}

func freeFloorSubtiles(head **tileListNativeNode411350) {
	for node := *head; node != nil; {
		next := node.Next
		freeFloorSubtile(node)
		node = next
	}
	*head = nil
}

func Nox_xxx_tileFreeTileOne_4221E0(ptr unsafe.Pointer) {
	freeFloorSubtile((*tileListNativeNode411350)(ptr))
}
