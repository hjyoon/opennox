package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
)

func TestSummonGrid4C2F70PacksBySizeAndRetainsRecordPointers(t *testing.T) {
	// The application loads this original table when it initializes its data blobs.
	positions := memmap.PtrT[[summonGridSide * summonGridSide]ntype.Point32](0x587000, summonPlacementOffset_5B4088)
	savedPositions := *positions
	t.Cleanup(func() { *positions = savedPositions })
	*positions = [summonGridSide * summonGridSide]ntype.Point32{{X: 0, Y: 0}, {X: 0, Y: 1}, {X: 1, Y: 0}, {X: 1, Y: 1}}

	for i := 0; i < summonRecordCount; i++ {
		record := summonRecordAt(i)
		old := *record
		t.Cleanup(func() { *record = old })
		*record = summonRecord{}
	}
	for x := int32(0); x < summonGridSide; x++ {
		for y := int32(0); y < summonGridSide; y++ {
			cell := summonGridCell(x, y)
			old := *cell
			t.Cleanup(func() { *cell = old })
			*cell = nil
		}
	}

	const wireCode = 0x80001234
	tall := allocateSummonRecord_4C2F20()
	tall.footprint, tall.netCode = summonFootprintMedium, wireCode
	small := allocateSummonRecord_4C2F20()
	small.footprint = summonFootprintSmall
	large := allocateSummonRecord_4C2F20()
	large.footprint = summonFootprintLarge

	checkGrid := func(want [4]*summonRecord) {
		t.Helper()
		got := [4]*summonRecord{
			*summonGridCell(0, 0), *summonGridCell(0, 1), *summonGridCell(1, 0), *summonGridCell(1, 1),
		}
		if got != want {
			t.Fatalf("grid pointers = %v, want %v", got, want)
		}
	}
	packSummonGrid_4C2F70()
	checkGrid([4]*summonRecord{small, nil, tall, tall})
	if tall.gridColumn != 1 || tall.gridRow != 0 || findActiveSummon_4C31D0(wireCode-(1<<32)) != tall {
		t.Fatalf("tall summon at (%d, %d) with net code %#x", tall.gridColumn, tall.gridRow, tall.netCode)
	}
	sprite := &client.Drawable{NetCode32: wireCode}
	if got := Nox_xxx_sprite_4C3220(sprite); got != 1 {
		t.Fatalf("active summon cursor state = %d", got)
	}

	deactivateSummon_4C3210(small)
	packSummonGrid_4C2F70()
	checkGrid([4]*summonRecord{tall, tall, nil, nil})

	deactivateSummon_4C3210(tall)
	if got := Nox_xxx_sprite_4C3220(sprite); got != 0 {
		t.Fatalf("inactive summon cursor state = %d", got)
	}
	packSummonGrid_4C2F70()
	checkGrid([4]*summonRecord{large, large, large, large})
	if first := firstActiveSummon_4C2D60(); first != large || nextActiveSummon_4C2D90(first) != nil {
		t.Fatalf("first active record = %p, want only %p", first, large)
	}
	clearSummonGrid_4C2BF0()
	checkGrid([4]*summonRecord{})
}
