package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/client"
)

type inventoryCompactionClient struct {
	Client
	freed []*client.Drawable
}

func (c *inventoryCompactionClient) FreeDrawable_45A4B0(drawable *client.Drawable) int {
	c.freed = append(c.freed, drawable)
	return 1
}

func useInventoryCompactionFixture(t *testing.T) *inventoryCompactionClient {
	t.Helper()
	before, oldClient := *inventoryGrid, GetClient
	selected, alternate := savedAlternateWeaponCell(), inventoryAlternateHands
	clear(inventoryGrid[:])
	storeAlternateInventoryCell_6D7BE4(nil)
	cl := &inventoryCompactionClient{}
	GetClient = func() Client { return cl }
	t.Cleanup(func() {
		*inventoryGrid, GetClient, inventoryAlternateHands = before, oldClient, alternate
		storeAlternateInventoryCell_6D7BE4(selected)
	})
	return cl
}

func TestInventoryStackRemove461E60(t *testing.T) {
	cl := useInventoryCompactionFixture(t)
	appearance := &client.Drawable{TypeIDVal: 7}
	for count := 1; count <= inventoryStackMax; count++ {
		for index := range count {
			cell := inventoryCell{drawable: appearance, count: uint8(count), equipped: 0x77}
			for i := range cell.codes {
				cell.codes[i] = uint32(1000 + i)
			}
			want := cell
			// 00461E7F shifts only the suffix and leaves the last word intact.
			for i := index; i < count-1; i++ {
				want.codes[i] = cell.codes[i+1]
			}
			want.count--
			if count == 1 {
				want.drawable = nil
			}
			removeInventoryStackEntry_461E60(&cell, uint32(index))
			if cell != want || len(cl.freed) != 1 || cl.freed[0] != appearance {
				t.Fatalf("count %d index %d left %+v, frees %d", count, index, cell, len(cl.freed))
			}
		}
	}
	for _, tc := range []struct {
		count uint8
		index uint32
	}{{0, 0}, {2, 2}, {2, 3}, {2, 0xffffffff}, {33, 32}} {
		cell := inventoryCell{drawable: appearance, count: tc.count, alternate: 1}
		before := cell
		removeInventoryStackEntry_461E60(&cell, tc.index)
		if cell != before || len(cl.freed) != 1 {
			t.Fatalf("invalid count %d, index %d changed the stack or freed the drawable", tc.count, tc.index)
		}
	}
}

func TestInventoryCompactionFillsOneStackPerRow_461B50(t *testing.T) {
	cl := useInventoryCompactionFixture(t)
	first, second := saveInventoryCell(0, 0), saveInventoryCell(0, 1)
	gap, source := saveInventoryCell(0, 2), saveInventoryCell(0, 3)
	for _, cell := range []*inventoryCell{first, second} {
		cell.count = 31
		cell.drawable = &client.Drawable{TypeIDVal: 7}
	}
	appearance := &client.Drawable{TypeIDVal: 7}
	*source = inventoryCell{drawable: appearance, count: 2, codes: [32]uint32{901, 902}, alternate: 1, equipped: 1, reservedTail_90: 70}
	storeAlternateInventoryCell_6D7BE4(source)
	inventoryAlternateHands.returnWeapon = 901
	reserved := saveInventoryCell(inventoryBagRows, 0)
	*reserved = inventoryCell{drawable: appearance, count: 1, codes: [32]uint32{400}, equipped: 1}
	reservedBefore := *reserved

	compactClientInventory_461B50()

	if first.count != 32 || first.codes[31] != 902 || second.count != 31 {
		t.Fatalf("counts = %d/%d, first new code = %d", first.count, second.count, first.codes[31])
	}
	if gap.count != 1 || gap.codes[0] != 901 || gap.drawable != appearance || gap.alternate != 1 || gap.equipped != 1 || gap.reservedTail_90 != 70 {
		t.Fatalf("remaining item did not move with its cell state: %+v", *gap)
	}
	if source.count != 0 || source.drawable != nil || source.equipped != 0 || len(cl.freed) != 0 {
		t.Fatal("moving the retained appearance left an occupied source or freed the appearance")
	}
	if savedAlternateWeaponCell() != gap || inventoryAlternateHands.returnWeapon != 901 || *reserved != reservedBefore {
		t.Fatal("compaction lost the alternate selection or modified the reserve row")
	}
}

func TestInventoryCompactionMergesAcrossRows_461B50(t *testing.T) {
	cl := useInventoryCompactionFixture(t)
	first, secondRow := saveInventoryCell(0, 0), saveInventoryCell(1, 0)
	gap, source := saveInventoryCell(0, 1), saveInventoryCell(0, 2)
	firstAppearance, secondAppearance, sourceAppearance := &client.Drawable{TypeIDVal: 7}, &client.Drawable{TypeIDVal: 7}, &client.Drawable{TypeIDVal: 7}
	*first = inventoryCell{drawable: firstAppearance, count: 31}
	*secondRow = inventoryCell{drawable: secondAppearance, count: 31, alternate: 1}
	*source = inventoryCell{drawable: sourceAppearance, count: 2, codes: [32]uint32{901, 902}}
	storeAlternateInventoryCell_6D7BE4(secondRow)

	compactClientInventory_461B50()

	if first.count != 32 || first.codes[31] != 902 || gap.count != 32 || gap.codes[31] != 901 || gap.drawable != secondAppearance {
		t.Fatalf("row merges in the compacted cells: counts = %d/%d; new codes = %d/%d", first.count, gap.count, first.codes[31], gap.codes[31])
	}
	if len(cl.freed) != 1 || cl.freed[0] != sourceAppearance || source.drawable != nil || secondRow.drawable != nil {
		t.Fatal("compaction did not free exactly the consumed source appearance")
	}
	if savedAlternateWeaponCell() != gap || gap.alternate != 1 {
		t.Fatal("the alternate selection did not follow the second row's moved cell")
	}
}
