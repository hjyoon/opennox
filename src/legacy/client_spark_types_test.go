package legacy

import (
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestLoadClientSparkTypesStoresFireballTiers(t *testing.T) {
	const memoryBase = 0x5D4594
	for index := 0; index < 6; index++ {
		slot := memmap.PtrUint32(memoryBase, sparkTypeTableOffset_6F9818+4*uintptr(index))
		original := *slot
		t.Cleanup(func() { *slot = original })
	}
	oldBlue, oldViolet := legacyWords.blueSparkType_6F981C, legacyWords.violetSparkType_6F9830
	t.Cleanup(func() { legacyWords.blueSparkType_6F981C, legacyWords.violetSparkType_6F9830 = oldBlue, oldViolet })
	for index := 0; index < 5; index++ {
		slot := memmap.PtrUint32(memoryBase, fireballTypeTableOffset_6F9840+4*uintptr(index))
		original := *slot
		t.Cleanup(func() { *slot = original })
	}

	// GAME.EXE 00494F95 reads the five tier names from 005AE5C0.
	wantNames := []string{
		"Spark", "BlueSpark", "YellowSpark", "CyanSpark", "GreenSpark", "Puff",
		"PitifulFireball", "WeakFireball", "Fireball", "StrongFireball", "TitanFireball", "VioletSpark",
	}
	var lookedUp []string
	if result := loadClientSparkAndFireballTypes_494F00(func(name string) int {
		lookedUp = append(lookedUp, name)
		return len(lookedUp)
	}); result != 1 {
		t.Fatalf("loading all spark and fireball types returned %d", result)
	}
	if !slices.Equal(lookedUp, wantNames) {
		t.Fatalf("type lookup order = %v, want %v", lookedUp, wantNames)
	}
	if got := ClientVioletSparkType_6F9830(); got != len(wantNames) {
		t.Errorf("startup VioletSpark type = %d, want %d", got, len(wantNames))
	}
	for tier, wantID := range []uint32{7, 8, 9, 10, 11} {
		id := memmap.Uint32(memoryBase, fireballTypeTableOffset_6F9840+4*uintptr(tier))
		if id != wantID {
			t.Errorf("fireball tier %d has type ID %d, want %d", tier+1, id, wantID)
		}
	}
}
