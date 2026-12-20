//go:build cgo

package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestMapgenPrefabStartConsumesWrittenPositions(t *testing.T) {
	InitBlobData()
	raw, _ := mapgenAllocateDecorRecord(mapgenRoomRecordSize)
	if raw == nil {
		t.Fatal("could not allocate prefab room fixture")
	}
	t.Cleanup(func() { mapgenReleaseDecorRecord(raw) })
	room := (*mapgenRoomGeometry)(raw)
	*(*[2]float32)(unsafe.Pointer(&room.dimensions)) = [2]float32{60, 80}

	slots := mapgenPrefabStartCells()
	var previousSlots [10]uint32
	for i, slot := range slots {
		previousSlots[i] = *slot
	}
	order := (*[5]uint32)(memmap.PtrOff(0x5D4594, 2487588))
	cursor := memmap.PtrUint32(0x5D4594, 2487608)
	previousOrder, previousCursor := *order, *cursor
	t.Cleanup(func() {
		*order, *cursor = previousOrder, previousCursor
		for i, slot := range slots {
			*slot = previousSlots[i]
		}
	})

	for i, value := range [...]float32{90, 140, 123, -456, 999, -275, -950, 470, -72, -91} {
		*slots[i] = math.Float32bits(value)
	}
	*order = [5]uint32{1, 2, 3, 4, 0}
	*cursor = 0
	// GAME.EXE 00526260 results for these consecutive slots.
	want := [...]struct {
		world [2]uint32
		yCell int64
	}{
		{[2]uint32{0x42821b8f, 0xc3f3f3ac}, -15},
		{[2]uint32{0x446bd1f3, 0xc3925f00}, -9},
		{[2]uint32{0xc473f3ac, 0x43d36cc8}, 13},
		{[2]uint32{0xc2c32956, 0xc3021b8f}, -4},
		{[2]uint32{0x42021b8f, 0x42c32956}, 3},
	}
	for step, expected := range want {
		world, y := mapgenPrefabRoomStartFixture(raw)
		origin := [2]uint32{math.Float32bits(world[0]), math.Float32bits(world[1])}
		if origin != expected.world || y != expected.yCell || *cursor != uint32(step+1) {
			t.Fatalf("step %d: origin %08x, Y cell %d, cursor %d, want %08x, %d, %d",
				step, origin, y, *cursor, expected.world, expected.yCell, step+1)
		}
	}
}
