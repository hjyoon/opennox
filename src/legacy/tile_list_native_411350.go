package legacy

import (
	"runtime"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// Matches nox_tile_list_node_t, with a native pointer at +0x10.
type tileListNativeNode411350 = server.FloorSubtile

type tileListNativeOperand411350 struct {
	Site                                          uint32
	Field                                         int // value0, edge1, variation2, next3, X4, Y5, edge-byte0=6, edge-byte1=7
	Base, Address                                 unsafe.Pointer
	Offset                                        uintptr // actual native offset, not a PE-pointer encoding
	Width                                         uint32
	ValueWord                                     uint32
	ValuePointer                                  unsafe.Pointer
	LogicalPEAddress                              uint32 // metadata only; never converted into a Go pointer
	IsPointer, Complete, ValueValid, AddressValid bool
}

type tileListNativeCall411350 struct {
	Site, Target uint32
	// ABI-indexed slots: 490 words0/1; 3A0 arg0=Pointer, arg1=Words[1].
	Words    [2]uint32
	Pointer  unsafe.Pointer
	Result   int32
	Complete bool
}

type tileListNativeObserver411350 struct {
	Operand func(tileListNativeOperand411350)
	Call    func(tileListNativeCall411350) // notification; cannot replace either actual helper body
	// Optional diagnostic resolver names an actual C-owned/guarded BYTE address.
	// Default nil selects the actual85B3FC owner with the raw32 offset below.
	EdgeByteAddress func(site, rawIndex, rawOffset, logicalPEAddress uint32) unsafe.Pointer
}

// Proposed bridge functions, to be implemented/reviewed after root chooses scope:
// tileListNativeReadWord411350(site,field,base,offset) reads exactlyDWORD4.
// tileListNativeReadPointer411350(site,field,base,offset) reads nativePTR8.
// tileListNativeReadEdgeByte411350(site,index,offset) resolves then reads exactlyBYTE1.
// Each emits BEFORE with ValueValid=false, then actual load, then COMPLETE.
// No extra preload; a fault has no fabricated COMPLETE/value/AFTER event.
// tileListNativeObserveCall411350(event) is optional, serial and LIFO-scoped.

func resolveFloorTileAtPoint_411350(head, tilePoint unsafe.Pointer, baseTileIndex int32) int32 {
	return resolveFloorTileAtPointInWorld_411350(nil, head, tilePoint, baseTileIndex)
}

func resolveFloorTileAtPointInWorld_411350(world *server.Server, head, tilePoint unsafe.Pointer, baseTileIndex int32) int32 {
	defer func() { runtime.KeepAlive(head); runtime.KeepAlive(tilePoint) }()
	if head == nil {
		return baseTileIndex
	} // no eager coordinate/node/EDGE access
	tileIndex := baseTileIndex
	var layout tileListNativeNode411350
	for node := head; node != nil; {
		edgeVariantIndex := int32(tileListNativeReadWord411350(0x411363, 2, node, unsafe.Offsetof(layout.EdgeVariant)))
		edgeIndex := int32(tileListNativeReadWord411350(0x411366, 1, node, unsafe.Offsetof(layout.EdgeIndex)))
		call := tileListNativeCall411350{Site: 0x41136b, Target: 0x411490, Words: [2]uint32{uint32(edgeIndex), uint32(edgeVariantIndex)}}
		tileListNativeObserveCall411350(call)
		edgeSelector := floorEdgeSelectorInWorld_411490(world, edgeIndex, edgeVariantIndex)
		call.Result, call.Complete = edgeSelector, true
		tileListNativeObserveCall411350(call)
		call = tileListNativeCall411350{Site: 0x411372, Target: 0x4113a0, Words: [2]uint32{0, uint32(edgeSelector)}, Pointer: tilePoint}
		tileListNativeObserveCall411350(call)
		coversPoint := floorEdgeCoversPoint_4113A0(tilePoint, edgeSelector)
		call.Result, call.Complete = coversPoint, true
		tileListNativeObserveCall411350(call)
		if coversPoint != 0 {
			tileIndex = int32(tileListNativeReadWord411350(0x41137e, 0, node, unsafe.Offsetof(layout.TileIndex)))
		}
		// Load after both actual calls and the optional lazy tileIndex read.
		node = tileListNativeReadPointer411350(0x411380, 3, node, unsafe.Offsetof(layout.Next))
	}
	return tileIndex
}

func floorEdgeCoversPoint_4113A0(tilePoint unsafe.Pointer, selector int32) int32 {
	defer runtime.KeepAlive(tilePoint)
	x := int32(tileListNativeReadWord411350(0x4113a7, 4, tilePoint, 0))
	y := int32(tileListNativeReadWord411350(0x4113a9, 5, tilePoint, 4))
	xAtLeastY, xAtMostY := x >= y, x <= y
	oppositeDiagonalX := int32(uint32(46) - uint32(y)) // SUB DWORD, then signed comparisons
	xAtLeastOpposite, xAtMostOpposite := x >= oppositeDiagonalX, x <= oppositeDiagonalX
	if uint32(selector) > 11 {
		return 0
	} // after both coordinate loads
	var coversPoint bool
	switch selector {
	case 0:
		coversPoint = xAtMostY && xAtLeastOpposite
	case 1:
		coversPoint = xAtMostY
	case 2:
		coversPoint = xAtMostY && xAtMostOpposite
	case 3:
		coversPoint = xAtLeastOpposite
	case 4:
		coversPoint = xAtMostOpposite
	case 5:
		coversPoint = xAtLeastOpposite && xAtLeastY
	case 6:
		coversPoint = xAtLeastY
	case 7:
		coversPoint = xAtLeastY && xAtMostOpposite
	case 8:
		coversPoint = xAtMostY || xAtLeastOpposite
	case 9:
		coversPoint = xAtMostY || xAtMostOpposite
	case 10:
		coversPoint = xAtLeastY || xAtMostOpposite
	case 11:
		coversPoint = xAtLeastY || xAtLeastOpposite
	}
	if coversPoint {
		return 1
	}
	return 0
}

func floorEdgeSelector_411490(edgeIndex, edgeVariantIndex int32) int32 {
	return floorEdgeSelectorInWorld_411490(nil, edgeIndex, edgeVariantIndex)
}

func floorEdgeSelectorInWorld_411490(world *server.Server, edgeIndex, edgeVariantIndex int32) int32 {
	x, y, ok := floorEdgeExtentsInWorld(world, edgeIndex)
	if !ok {
		edgeExtentOffset := uint32(floorEdgeVariantExtentOffset_862414) + uint32(edgeIndex)*floorEdgeDefinitionSizePE32
		x = tileListNativeReadEdgeByte411350(0x4114a2, uint32(edgeIndex), edgeExtentOffset)
		y = tileListNativeReadEdgeByte411350(0x4114a8, uint32(edgeIndex), edgeExtentOffset+1)
	}
	firstExtent, secondExtent := int32(x), int32(y)
	if firstExtent == 3 && secondExtent == 3 {
		return edgeVariantIndex
	}
	if edgeVariantIndex == 0 {
		return 0
	}
	if edgeVariantIndex <= firstExtent-2 {
		return 1
	}
	if edgeVariantIndex == firstExtent-1 {
		return 2
	}
	bound := firstExtent + 2*secondExtent - 4
	if edgeVariantIndex < bound {
		return int32((uint32(firstExtent)^uint32(edgeVariantIndex))&1) + 3
	}
	if edgeVariantIndex == bound {
		return 5
	}
	if edgeVariantIndex <= 2*(secondExtent+firstExtent)-6 {
		return 6
	}
	if edgeVariantIndex == 2*(secondExtent+firstExtent)-5 {
		return 7
	}
	delta := 2 * (int32(6) - secondExtent - firstExtent)
	return int32(uint32(edgeVariantIndex) + uint32(delta)) // full DWORD wrap
}
