package legacy

import "testing"

func TestInventoryEquippedRingForWarriorHands(t *testing.T) {
	hands := [2]uint32{27, 42}
	for _, tc := range []struct {
		name  string
		codes []uint32
		hands [2]uint32
		want  int
	}{
		{"active weapon", []uint32{27}, hands, inventoryImageQuickItemRing},
		{"equipped shield", []uint32{42}, hands, inventoryImageQuickItemRing},
		{"another equipped item", []uint32{13}, hands, inventoryImageEquipRing},
		{"shield in a stack", []uint32{43, 42}, hands, inventoryImageQuickItemRing},
		{"weapon without shield", []uint32{27}, [2]uint32{27, 0}, inventoryImageEquipRing},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := inventoryEquippedRing(tc.codes, tc.hands); got != tc.want {
				t.Fatalf("ring image = %d, want %d", got, tc.want)
			}
		})
	}
}
