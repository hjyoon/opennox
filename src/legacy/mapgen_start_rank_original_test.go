package legacy

import (
	"math"
	"testing"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

func TestMapgenStartingRoomRereadAgainstGameEXE(t *testing.T) {
	// GAME.EXE reads the starting room at 004D45D1 and again at 004D45E1.
	// In the original capture, changing the start during distance calculation
	// leaves distance calculation on the first room and classifies the replacement.
	threshold := memmap.PtrInt32(0x587000, mapgenProgressIntervalOffset_5C53E4)
	oldThreshold, oldTicks := *threshold, PlatformTicks
	oldArchive, oldRanking, oldHead := *mapArchive, legacyMapgenLayout.ranking, legacyMapgenLayout.rooms.head
	oldWords, oldAddressable := legacyWords, *legacyAddressableWords
	oldEngineFlag := noxflags.GetEngine() & noxflags.EngineNoRendering
	oldGameFlag := noxflags.GetGame() & noxflags.GameMapEditor
	t.Cleanup(func() {
		*threshold, PlatformTicks = oldThreshold, oldTicks
		*mapArchive, legacyMapgenLayout.ranking, legacyMapgenLayout.rooms.head = oldArchive, oldRanking, oldHead
		legacyWords, *legacyAddressableWords = oldWords, oldAddressable
		noxflags.SetEngine(oldEngineFlag)
		noxflags.SetGame(oldGameFlag)
	})
	noxflags.UnsetEngine(noxflags.EngineNoRendering)
	noxflags.UnsetGame(noxflags.GameMapEditor)
	*threshold = math.MaxInt32
	legacyMapgenLayout.rooms.head = nil

	for _, sample := range []struct {
		name          string
		changeStart   bool
		wantRoomIndex int
		wantVisits    [2]uint8
	}{
		{"unchanged", false, 0, [2]uint8{2, 0}},
		{"changes-during-distance-calculation", true, 1, [2]uint8{1, 2}},
	} {
		t.Run(sample.name, func(t *testing.T) {
			var rooms [2]mapgenRoomRecord
			var tokens [2]uint32
			for i := range rooms {
				rooms[i].kind = 1
				tokens[i] = mapgenRoomToken(&rooms[i])
				if tokens[i] == 0 {
					t.Fatal("failed to register test room")
				}
				t.Cleanup(func() { forgetMapgenPointer(unsafe.Pointer(&rooms[i])) })
			}
			mapArchive.startingRoomToken_74EFD8 = tokens[0]
			clockCalls := 0
			PlatformTicks = func() uint64 {
				clockCalls++
				if sample.changeStart {
					mapArchive.startingRoomToken_74EFD8 = tokens[1]
				}
				return 0
			}
			legacyMapgenLayout.rankStartingRooms_4D45D1()
			want := &rooms[sample.wantRoomIndex]
			if clockCalls != 1 {
				t.Errorf("distance progress checked time %d times, want 1", clockCalls)
			}
			if got := [2]uint8{rooms[0].visit, rooms[1].visit}; got != sample.wantVisits {
				t.Errorf("room visits = %v, want %v", got, sample.wantVisits)
			}
			if legacyMapgenLayout.ranking.farthest != want || want.flags&1 == 0 {
				t.Errorf("classification selected %p, want %p with the farthest flag", legacyMapgenLayout.ranking.farthest, want)
			}
		})
	}
}
