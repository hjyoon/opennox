package legacy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestMapCycleReadsFinalLineAndOriginalBufferLimit(t *testing.T) {
	long := strings.Repeat("x", mapCycleLineLimit)
	path := filepath.Join(t.TempDir(), "mapcycle.txt")
	if err := os.WriteFile(path, []byte(long+"continuation\r\nlast.map"), 0o600); err != nil {
		t.Fatal(err)
	}
	input, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	file := binfile.NewTextFile(input)
	defer file.Close()

	for _, want := range []string{long, "continuation", "last.map"} {
		if got, ok := readMapCycleLine(file); !ok || got != want {
			t.Fatalf("map cycle read %q, %t, want %q", got, ok, want)
		}
	}
	if _, ok := readMapCycleLine(file); ok {
		t.Fatal("EOF reported an extra map cycle entry")
	}
}

func TestNextMapCycleEntry4D0CF0SignedIndexAndEquality(t *testing.T) {
	const mode = 1
	const gameFlags = 2
	rotation := mapCycleRotation_74E620()
	oldRotation := *rotation
	oldGameFlags := noxflags.GetGame()
	var modeFlags [mapCycleModes]*uint32
	var oldModeFlags [mapCycleModes]uint32
	for i := range modeFlags {
		modeFlags[i] = memmap.PtrUint32(0x587000, mapCycleModeFlagsOffset_5B5D5C+mapCycleModeRecordSize*uintptr(i))
		oldModeFlags[i], *modeFlags[i] = *modeFlags[i], 1<<i
	}
	t.Cleanup(func() {
		*rotation = oldRotation
		noxflags.ResetGame()
		noxflags.SetGame(oldGameFlags)
		for i, flags := range modeFlags {
			*flags = oldModeFlags[i]
		}
	})
	noxflags.ResetGame()
	noxflags.SetGame(gameFlags)
	rotation.counts[mode] = 3

	for _, tc := range []struct {
		index, slot, next int32
		name              string
	}{
		{2, 2, 0, "third.map"},
		{3, 3, 1, "past-count.map"},
		{4, 0, 1, "first.map"},
		{-2, -2, -1, "preceding-mode.map"},
	} {
		slot := mapCycleSlot_749B20(mode, tc.slot)
		saved := *slot
		t.Cleanup(func() { *slot = saved })
		alloc.StrCopyZero(slot[:], tc.name)
		rotation.nextIndices[mode] = tc.index
		if got := nextMapCycleEntry_4D0CF0(); got != &slot[0] || alloc.GoString(got) != tc.name {
			t.Errorf("index %d selected %p, want slot %d at %p", tc.index, got, tc.slot, &slot[0])
		}
		if got := rotation.nextIndices[mode]; got != tc.next {
			t.Errorf("index %d advanced to %d, want %d", tc.index, got, tc.next)
		}
	}
}
