package opennox

import (
	"testing"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestNextRoundMapFromCycle4D281DUsesOriginalMapNameComparison(t *testing.T) {
	const dataBase = 0x5D4594
	// A zero mode word selects the first rotation. Each map name takes 128 bytes.
	entries := memmap.PtrT[[2][128]byte](dataBase, 0x749B20-dataBase)
	count := memmap.PtrUint32(dataBase, 0x74E620-dataBase)
	index := memmap.PtrUint32(dataBase, 0x74E638-dataBase)
	current := memmap.PtrT[[128]byte](dataBase, 0x84EAC0-dataBase)
	oldEntries, oldCount, oldIndex, oldCurrent := *entries, *count, *index, *current
	oldGameFlags := noxflags.GetGame()
	t.Cleanup(func() {
		*entries, *count, *index, *current = oldEntries, oldCount, oldIndex, oldCurrent
		noxflags.ResetGame()
		noxflags.SetGame(oldGameFlags)
	})
	noxflags.ResetGame()
	*count = 2
	alloc.StrCopyZero(entries[1][:], "inferno.map")
	for _, test := range []struct {
		name, current, first, want string
		wantIndex                  uint32
	}{
		{"ASCII duplicate", "BLUDEATH.MAP", "bludeath.map", "inferno.map", 0},
		{"distinct bytes", "É.map", "é.map", "é.map", 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			*index = 0
			alloc.StrCopyZero(current[:], test.current)
			alloc.StrCopyZero(entries[0][:], test.first)
			if got := nextRoundMapFromCycle_4D281D(); got != test.want || *index != test.wantIndex {
				t.Fatalf("map %q, next index %d, want %q at index %d", got, *index, test.want, test.wantIndex)
			}
		})
	}
}
