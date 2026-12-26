package legacy

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opennox/libs/datapath"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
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
	path := mapCyclePath_748720()
	oldPath, oldData, oldCycle, oldEnabled := *path, datapath.Data(), *sharedMapCycle_74E620, standaloneMapCycleEnabled_74E658
	t.Cleanup(func() {
		*path, *sharedMapCycle_74E620, standaloneMapCycleEnabled_74E658 = oldPath, oldCycle, oldEnabled
		datapath.SetData(oldData)
	})
	dir := t.TempDir()
	for fallbackNameOffset-len(dir) > 202 {
		dir = filepath.Join(dir, strings.Repeat("d", 200))
	}
	dir = filepath.Join(dir, strings.Repeat("d", fallbackNameOffset-len(dir)-1))
	datapath.SetData(dir)
	LoadMapCycle_4D0A30()
	if got := alloc.GoString((*byte)(questMapHistoryName_748B24(-1))); got != `\mapcycle.txt` {
		t.Fatalf("Quest fallback name = %q, want the map cycle path suffix", got)
	}
}

func TestNextMapCycleEntry4D0CF0SignedIndexAndEquality(t *testing.T) {
	const mode = 1
	cycle := sharedMapCycle_74E620
	oldCycle := *cycle
	oldGameFlags := noxflags.GetGame()
	t.Cleanup(func() {
		*cycle = oldCycle
		noxflags.ResetGame()
		noxflags.SetGame(oldGameFlags)
	})
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeArena)
	cycle.Counts[mode] = 3

	for _, tc := range []struct {
		index, slot, next int32
		name              string
	}{
		{2, 2, 0, "third.map"},
		{3, 3, 1, "past-count.map"},
		{4, 0, 1, "first.map"},
		{-2, -2, -1, "preceding-mode.map"},
	} {
		slot := mapCycleSlot_749B20(cycle, mode, tc.slot)
		alloc.StrCopyZero(slot[:], tc.name)
		cycle.NextIndices[mode] = tc.index
		if got := nextMapCycleEntry_4D0CF0(nil); got != slot || alloc.GoStringS(got[:]) != tc.name {
			t.Errorf("index %d selected %p, want slot %d at %p", tc.index, got, tc.slot, slot)
		}
		if got := cycle.NextIndices[mode]; got != tc.next {
			t.Errorf("index %d advanced to %d, want %d", tc.index, got, tc.next)
		}
	}

	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameModeQuest)
	const lastMode = server.MapCycleModes - 1
	cycle.Counts[lastMode] = server.MapCycleMapLimit
	cycle.NextIndices[lastMode] = server.MapCycleMapLimit
	if got := nextMapCycleEntry_4D0CF0(nil); got != nil || cycle.NextIndices[lastMode] != 1 {
		t.Fatalf("rotation after its final slot = %p, next index %d", got, cycle.NextIndices[lastMode])
	}
}
