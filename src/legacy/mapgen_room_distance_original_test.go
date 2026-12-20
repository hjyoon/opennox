package legacy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

type originalMapgenDistanceWalk struct {
	Order     []int
	Distances [6]uint32
	Visits    [6]uint8
}

type originalMapgenDistanceCycle struct {
	Height uint32
	originalMapgenDistanceWalk
}

func TestMapgenRoomDistancesAgainstGameEXE(t *testing.T) {
	// GAME.EXE 005259F0 ran with its gameplay x87 control word. Only the
	// progress callback was intercepted during capture.
	data, err := os.ReadFile("testdata/mapgen_room_distance_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var original struct {
		DiagonalDigest string
		Arithmetic     []struct {
			Name                                       string
			Kind, Width, Height, Accumulated, Previous uint32
			Visited, Visit                             uint8
			Distance                                   uint32
		}
		Walk []struct {
			Name          string
			Direction     int
			Before, After uint8
			originalMapgenDistanceWalk
		}
		FiniteCycle     originalMapgenDistanceCycle
		BoundedNaNCycle originalMapgenDistanceCycle
	}
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if len(original.Arithmetic) != 201 || len(original.Walk) != 8 {
		t.Fatalf("original capture has %d distance cases and %d walks, want 201 and 8", len(original.Arithmetic), len(original.Walk))
	}
	prepareMapgenDistanceTestProgress(t)
	for _, sample := range original.Arithmetic {
		t.Run(sample.Name, func(t *testing.T) {
			room := mapgenRankedRoom{distance: math.Float32frombits(sample.Previous), visit: sample.Visited}
			parent := &mapgenRankedRoom{}
			parent.kind = legacyUint32(sample.Kind)
			parent.dimensions = [2]legacyUint32{legacyUint32(sample.Width), legacyUint32(sample.Height)}
			if sample.Kind == 255 {
				parent = nil
			}
			mapgenComputeRoomDistances(&room, parent, math.Float32frombits(sample.Accumulated))
			if distance := math.Float32bits(room.distance); distance != sample.Distance || room.visit != sample.Visit {
				t.Errorf("distance/visit = %08x/%d, want %08x/%d", distance, room.visit, sample.Distance, sample.Visit)
			}
		})
	}
	t.Run("diagonal-distance-digest", func(t *testing.T) {
		// Use the same inputs as the former nearest-rounding C fixture.
		digest := sha256.New()
		parent := mapgenRankedRoom{}
		parent.kind = 1
		var bits [4]byte
		for i := uint32(0); i < 4096; i++ {
			parent.dimensions[0] = legacyUint32(0x41800000 + (0x1d872b41*i)&0x3ffffff)
			parent.dimensions[1] = legacyUint32(0x41800000 + (0x965e6217*i)&0x3ffffff)
			accumulated := 0x41800000 + (0x3f5cbe47*i)&0x3ffffff
			for _, incoming := range [2]uint32{0, accumulated} {
				room := mapgenRankedRoom{}
				mapgenComputeRoomDistances(&room, &parent, math.Float32frombits(incoming))
				binary.LittleEndian.PutUint32(bits[:], math.Float32bits(room.distance))
				digest.Write(bits[:])
			}
		}
		if got := hex.EncodeToString(digest.Sum(nil)); got != original.DiagonalDigest {
			t.Errorf("8,192 distance values produced digest %s, want %s", got, original.DiagonalDigest)
		}
	})
	for _, sample := range original.Walk {
		t.Run(sample.Name, func(t *testing.T) {
			rooms, tokens := registerMapgenDistanceTestRooms(t)
			rooms[0].distance = 100
			rooms[0].kind = 2
			rooms[0].dimensions[1] = legacyUint32(math.Float32bits(9))
			rooms[0].counts[sample.Direction] = sample.Before
			rooms[0].counts[(sample.Direction+1)%4] = 1
			copy(rooms[0].links[sample.Direction][:], tokens[1:4])
			rooms[0].links[(sample.Direction+1)%4][0] = tokens[4]

			var order []int
			var seen [6]bool
			observe := func() {
				for i, room := range rooms {
					if room.visit == 1 && !seen[i] {
						order = append(order, i)
						seen[i] = true
					}
				}
			}
			mutationCall := 2
			if sample.Direction == 3 {
				mutationCall = 3
			}
			clockCalls := 0
			PlatformTicks = func() uint64 {
				observe()
				clockCalls++
				if clockCalls == mutationCall {
					rooms[0].counts[sample.Direction] = sample.After
				}
				return 0
			}
			mapgenComputeRoomDistances(&rooms[0], nil, 0)
			observe()
			if clockCalls != len(sample.Order) || !slices.Equal(order, sample.Order) {
				t.Errorf("order = %v in %d calls, want %v in %d calls", order, clockCalls, sample.Order, len(sample.Order))
			}
			checkMapgenDistanceTestState(t, rooms, sample.originalMapgenDistanceWalk)
		})
	}
	t.Run("finite-bidirectional-link", func(t *testing.T) {
		checkMapgenDistanceCycle(t, original.FiniteCycle)
	})
	t.Run("nan-bidirectional-link", func(t *testing.T) {
		// The original capture cut the link at its next unordered re-entry.
		// Go should stop that branch with both links still in place.
		checkMapgenDistanceCycle(t, original.BoundedNaNCycle)
	})
}

func prepareMapgenDistanceTestProgress(t *testing.T) {
	t.Helper()
	threshold := memmap.PtrInt32(0x587000, mapgenProgressIntervalOffset_5C53E4)
	oldThreshold, oldTicks := *threshold, PlatformTicks
	oldAddressable := *legacyAddressableWords
	oldEngineFlag := noxflags.GetEngine() & noxflags.EngineNoRendering
	oldGameFlag := noxflags.GetGame() & noxflags.GameMapEditor
	t.Cleanup(func() {
		*threshold, PlatformTicks, *legacyAddressableWords = oldThreshold, oldTicks, oldAddressable
		noxflags.SetEngine(oldEngineFlag)
		noxflags.SetGame(oldGameFlag)
	})
	noxflags.UnsetEngine(noxflags.EngineNoRendering)
	noxflags.UnsetGame(noxflags.GameMapEditor)
	*threshold = math.MaxInt32
	PlatformTicks = func() uint64 { return 0 }
}

func registerMapgenDistanceTestRooms(t *testing.T) (*[6]mapgenRankedRoom, [6]uint32) {
	t.Helper()
	rooms := new([6]mapgenRankedRoom)
	var tokens [6]uint32
	for i := range rooms {
		tokens[i] = mapgenRankedRoomToken(&rooms[i])
		if tokens[i] == 0 {
			t.Fatalf("failed to register room %d", i)
		}
		t.Cleanup(func() { forgetMapgenPointer(unsafe.Pointer(&rooms[i])) })
	}
	return rooms, tokens
}

func checkMapgenDistanceTestState(t *testing.T, rooms *[6]mapgenRankedRoom, want originalMapgenDistanceWalk) {
	t.Helper()
	for i, room := range rooms {
		if distance := math.Float32bits(room.distance); distance != want.Distances[i] || room.visit != want.Visits[i] {
			t.Errorf("room %d distance/visit = %08x/%d, want %08x/%d", i, distance, room.visit, want.Distances[i], want.Visits[i])
		}
	}
}

func checkMapgenDistanceCycle(t *testing.T, sample originalMapgenDistanceCycle) {
	t.Helper()
	rooms, tokens := registerMapgenDistanceTestRooms(t)
	rooms[0].distance = 100
	for i := 0; i < 2; i++ {
		rooms[i].kind = 2
		rooms[i].dimensions[1] = legacyUint32(math.Float32bits(9))
		rooms[i].counts[0] = 1
		rooms[i].links[0][0] = tokens[1-i]
	}
	rooms[0].dimensions[1] = legacyUint32(sample.Height)
	clockCalls := 0
	PlatformTicks = func() uint64 {
		clockCalls++
		if clockCalls > len(sample.Order) {
			t.Fatalf("distance walk exceeded the expected %d cycle calls", len(sample.Order))
		}
		return 0
	}
	mapgenComputeRoomDistances(&rooms[0], nil, 0)
	if clockCalls != len(sample.Order) {
		t.Errorf("cycle returned after %d calls, want %d", clockCalls, len(sample.Order))
	}
	checkMapgenDistanceTestState(t, rooms, sample.originalMapgenDistanceWalk)
}
