package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type floorEditStorage struct {
	freeSubtiles  *tileListNativeNode411350
	selectedEdge  uint32
	edgeTile      uint32 // GAME.EXE 0097CB70. 004D3A31 selects the empty edge tile.
	edgeVariation uint32 // GAME.EXE 0097CB74.
	brushMode     uint32 // GAME.EXE 0097CB6C.
	floodCount    uint32
}

var floorEditorState, _ = alloc.New(floorEditStorage{})

type mapStagedFloorLayer struct {
	fields   [4]uint32
	subtiles *tileListNativeNode411350
}

type mapStagedFloorTile struct {
	layer      *mapStagedFloorLayer
	x, y       float32
	kind       byte
	prev, next *mapStagedFloorTile
}

func mapStageFloorTile(x, y int32, kind byte) *mapStagedFloorTile {
	entry := (*mapStagedFloorTile)(game4SupportAllocate(1, unsafe.Sizeof(mapStagedFloorTile{})))
	if entry == nil {
		return nil
	}
	entry.layer = (*mapStagedFloorLayer)(game4SupportAllocate(1, unsafe.Sizeof(mapStagedFloorLayer{})))
	if entry.layer == nil {
		game4SupportReleaseMemory(unsafe.Pointer(entry))
		return nil
	}
	entry.prev = mapStaging.tileHead
	if entry.prev != nil {
		entry.prev.next = entry
	}
	mapStaging.tileHead = entry
	*memmap.PtrUint32(0x5D4594, stagedMapFloorTileCountOffset_75ADDC)++
	entry.kind = kind
	// GAME.EXE stores and reloads the rounded Y product before adding 23.
	tileX := int64(x) * 46
	tileY := float32(int64(y) * 46)
	if kind == 1 {
		tileX += 23
	} else {
		tileY += 23
	}
	entry.x, entry.y = float32(tileX), tileY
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
