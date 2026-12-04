package opennox

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestMapReset5028E0ClearsOriginalSlotsAndPreservesLazyBuffers(t *testing.T) {
	const blob = 0x5D4594
	zeroSlots := []uintptr{
		1599484, 1599488, 1599492, 1599496,
		1599500, 1599504, 1599508, 1599512,
		1599516, 1599520, 1599524, 1599528,
		1599536, 1599544, 1599552, 1599560,
		1599568,
	}
	oldSlots := make([]uint32, len(zeroSlots))
	for i, off := range zeroSlots {
		oldSlots[i] = *memmap.PtrUint32(blob, off)
	}
	oldLastID := *memmap.PtrUint32(blob, 1599572)
	oldLegacyGroupRef := *memmap.PtrUint32(blob, 1599564)
	oldAdjacent := *memmap.PtrUint32(blob, 1599576)
	oldIndex := legacy.GetLoadedMapgenArchiveIndex_75AD8C()
	oldFlag := legacy.GetMapStagingPlacementFlag_75AD88()
	oldListA := legacy.GetStagedMapObjectHead_75ADC8()
	oldListB := legacy.GetStagedMapWallHead_75ADC0()
	oldListC := legacy.GetStagedMapFloorTileHead_75ADD8()
	oldListD := legacy.GetStagedMapWaypointHead_75ADD0()
	oldBufferA := legacy.GetMapgenArchivePathBuffer_75ADF8()
	oldBufferB := legacy.GetMapgenStagingPathBuffer_75ADFC()

	list, freeList := alloc.MallocHigh(16)
	bufferA, freeBufferA := alloc.MallocHigh(2048)
	bufferB, freeBufferB := alloc.MallocHigh(2048)
	var newBufferA, newBufferB unsafe.Pointer
	t.Cleanup(func() {
		legacy.SetLoadedMapgenArchiveIndex_75AD8C(oldIndex)
		legacy.SetMapStagingPlacementFlag_75AD88(oldFlag)
		legacy.SetStagedMapObjectHead_75ADC8(oldListA)
		legacy.SetStagedMapWallHead_75ADC0(oldListB)
		legacy.SetStagedMapFloorTileHead_75ADD8(oldListC)
		legacy.SetStagedMapWaypointHead_75ADD0(oldListD)
		legacy.SetMapgenArchivePathBuffer_75ADF8(oldBufferA)
		legacy.SetMapgenStagingPathBuffer_75ADFC(oldBufferB)
		*memmap.PtrUint32(blob, 1599572) = oldLastID
		*memmap.PtrUint32(blob, 1599564) = oldLegacyGroupRef
		*memmap.PtrUint32(blob, 1599576) = oldAdjacent
		for i, off := range zeroSlots {
			*memmap.PtrUint32(blob, off) = oldSlots[i]
		}
		if newBufferA != nil {
			alloc.FreePtr(newBufferA)
		}
		if newBufferB != nil {
			alloc.FreePtr(newBufferB)
		}
		freeBufferB()
		freeBufferA()
		freeList()
	})

	legacy.SetLoadedMapgenArchiveIndex_75AD8C(17)
	legacy.SetMapStagingPlacementFlag_75AD88(1)
	legacy.SetStagedMapObjectHead_75ADC8(list)
	legacy.SetStagedMapWallHead_75ADC0(list)
	legacy.SetStagedMapFloorTileHead_75ADD8(list)
	legacy.SetStagedMapWaypointHead_75ADD0(list)
	legacy.SetMapgenArchivePathBuffer_75ADF8(bufferA)
	legacy.SetMapgenStagingPathBuffer_75ADFC(bufferB)
	*memmap.PtrUint32(blob, 1599572) = 17
	*memmap.PtrUint32(blob, 1599564) = 0x12345678
	*memmap.PtrUint32(blob, 1599576) = 0x12345678
	for _, off := range zeroSlots {
		*memmap.PtrUint32(blob, off) = 0xA5A5A5A5
	}
	s := &Server{Server: &server.Server{}}
	s.MapGroups.StagedGroups = &server.MapGroupRef{}
	s.ResetMapStaging_5028E0()

	if got := legacy.GetLoadedMapgenArchiveIndex_75AD8C(); got != math.MaxUint32 {
		t.Fatalf("map index = %#x, want -1", got)
	}
	if got := *memmap.PtrUint32(blob, 1599572); got != math.MaxUint32 {
		t.Fatalf("last map ID = %#x, want -1", got)
	}
	if got := legacy.GetMapStagingPlacementFlag_75AD88(); got != 0 {
		t.Fatalf("map flag = %d, want 0", got)
	}
	if legacy.GetStagedMapObjectHead_75ADC8() != nil || legacy.GetStagedMapWallHead_75ADC0() != nil ||
		legacy.GetStagedMapFloorTileHead_75ADD8() != nil || legacy.GetStagedMapWaypointHead_75ADD0() != nil || s.MapGroups.StagedGroups != nil {
		t.Fatal("map list head retained after reset")
	}
	for _, off := range zeroSlots {
		if got := *memmap.PtrUint32(blob, off); got != 0 {
			t.Fatalf("map slot +%d = %#x, want 0", off, got)
		}
	}
	// The legacy 32-bit group pointer was replaced by MapGroups.StagedGroups.
	if got := *memmap.PtrUint32(blob, 1599564); got != 0x12345678 {
		t.Fatalf("obsolete group pointer slot = %#x, want unchanged value", got)
	}
	if got := *memmap.PtrUint32(blob, 1599576); got != 0x12345678 {
		t.Fatalf("adjacent map slot = %#x, want unchanged value", got)
	}
	if legacy.GetMapgenArchivePathBuffer_75ADF8() != bufferA || legacy.GetMapgenStagingPathBuffer_75ADFC() != bufferB {
		t.Fatal("reset replaced existing map buffers")
	}

	legacy.SetMapgenArchivePathBuffer_75ADF8(nil)
	legacy.SetMapgenStagingPathBuffer_75ADFC(nil)
	s.ResetMapStaging_5028E0()
	newBufferA = legacy.GetMapgenArchivePathBuffer_75ADF8()
	newBufferB = legacy.GetMapgenStagingPathBuffer_75ADFC()
	if newBufferA == nil || newBufferB == nil || newBufferA == newBufferB {
		t.Fatal("reset did not allocate two distinct map buffers")
	}
	for _, p := range []unsafe.Pointer{newBufferA, newBufferB} {
		for i, b := range unsafe.Slice((*byte)(p), 2048) {
			if b != 0 {
				t.Fatalf("new map buffer byte %d = %#x, want zero", i, b)
			}
		}
	}
}
