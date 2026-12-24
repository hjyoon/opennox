package legacy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opennox/libs/datapath"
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

func TestMapCyclePathSharesOriginalQuestFallbackSlot(t *testing.T) {
	// 00748B04 is the name in slot -1, 28 bytes before the path buffer ends.
	const fallbackNameOffset = mapCyclePathSize - 28
	path := memmap.PtrT[[mapCyclePathSize]byte](0x5D4594, mapCyclePathOffset_748720)
	oldPath, oldData, oldRotation := *path, datapath.Data(), mapRotation
	t.Cleanup(func() {
		*path, mapRotation = oldPath, oldRotation
		datapath.SetData(oldData)
	})
	dir := t.TempDir()
	for fallbackNameOffset-len(dir) > 202 {
		dir = filepath.Join(dir, strings.Repeat("d", 200))
	}
	dir = filepath.Join(dir, strings.Repeat("d", fallbackNameOffset-len(dir)-1))
	datapath.SetData(dir)
	LoadMapCycle_4D0A30()
	if got := alloc.GoString((*byte)(questMapNameNative4D0F60(-1))); got != `\mapcycle.txt` {
		t.Fatalf("Quest fallback name = %q, want the map cycle path suffix", got)
	}
}

func TestNextMapCycleEntry4D0CF0SignedIndexAndEquality(t *testing.T) {
	const mode = 1
	oldRotation := mapRotation
	oldGameFlags := noxflags.GetGame()
	t.Cleanup(func() {
		mapRotation = oldRotation
		noxflags.ResetGame()
		noxflags.SetGame(oldGameFlags)
	})
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeArena)
	mapRotation.counts[mode] = 3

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
		mapRotation.nextIndices[mode] = tc.index
		if got := nextMapCycleEntry_4D0CF0(); got != slot || alloc.GoStringS(got[:]) != tc.name {
			t.Errorf("index %d selected %p, want slot %d at %p", tc.index, got, tc.slot, slot)
		}
		if got := mapRotation.nextIndices[mode]; got != tc.next {
			t.Errorf("index %d advanced to %d, want %d", tc.index, got, tc.next)
		}
	}

	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeQuest)
	const lastMode = mapCycleModes - 1
	mapRotation.counts[lastMode] = mapCycleMapLimit
	mapRotation.nextIndices[lastMode] = mapCycleMapLimit
	if got := nextMapCycleEntry_4D0CF0(); got != nil || mapRotation.nextIndices[lastMode] != 1 {
		t.Fatalf("rotation after its final slot = %p, next index %d", got, mapRotation.nextIndices[lastMode])
	}
}
