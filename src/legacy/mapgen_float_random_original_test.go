package legacy

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestMapgenFloatRandomAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00526BC0 returns the x87 result after consuming one CRT
	// draw. The fixture stores it as a double and as a prefab coordinate.
	data, err := os.ReadFile("testdata/mapgen_float_random_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Low, High, Draw uint32
		Double          uint64
		Single          uint32
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 344 {
		t.Fatalf("original fixture has %d draws, want 344", len(cases))
	}
	for i, entry := range cases {
		low, high := math.Float32frombits(entry.Low), math.Float32frombits(entry.High)
		number := mapgenFloatRandomFromDraw(entry.Draw, low, high)
		if got := math.Float64bits(number); got != entry.Double {
			t.Errorf("draw %d, float bounds [%08x %08x]: value %016x, want %016x",
				entry.Draw, entry.Low, entry.High, got, entry.Double)
		}
		if got := math.Float32bits(storeFloat32TowardZero(number)); got != entry.Single {
			t.Errorf("case %d: coordinate %08x, want %08x", i, got, entry.Single)
		}
	}
}

func TestMapgenPrefabStartsAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00525DF0 updates the shuffled indices, position slots,
	// count and cursor. The fixture also records the CRT seed after it.
	data, err := os.ReadFile("testdata/mapgen_prefab_starts_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Seed, Radius         uint32
		Count                int32
		WrittenCount, Cursor uint32
		Order                [5]uint32
		Positions            [10]uint32
		FinalSeed            uint32
		Draws                int
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 240 {
		t.Fatalf("original fixture has %d layouts, want 240", len(cases))
	}
	order := (*[5]uint32)(memmap.PtrOff(0x5D4594, mapgenPrefabStartOrderOffset_833AB8))
	positions := mapgenPrefabStartCells()
	cursor := memmap.PtrUint32(0x5D4594, mapgenPrefabStartCursorOffset_833ACC)
	priorCursor, priorCount, priorOrder := *cursor, legacyWords.mapgenPrefabStartCount_833AF8, *order
	var priorPositions [10]uint32
	for i, ptr := range positions {
		priorPositions[i] = *ptr
	}
	legacyCRTRand.Lock()
	priorSeed := legacyCRTRand.state
	legacyCRTRand.Unlock()
	t.Cleanup(func() {
		*cursor, legacyWords.mapgenPrefabStartCount_833AF8, *order = priorCursor, priorCount, priorOrder
		for i, ptr := range positions {
			*ptr = priorPositions[i]
		}
		legacyCRTRand.Lock()
		legacyCRTRand.state = priorSeed
		legacyCRTRand.Unlock()
	})
	draws := 0
	for _, entry := range cases {
		draws += entry.Draws
		t.Run(fmt.Sprintf("%08x-count-%d-radius-%08x", entry.Seed, entry.Count, entry.Radius), func(t *testing.T) {
			*cursor, legacyWords.mapgenPrefabStartCount_833AF8 = 257, 258
			for i := range order {
				order[i] = uint32(100 + i)
			}
			for i, ptr := range positions {
				*ptr = math.Float32bits(float32(200 + i))
			}
			legacyCRTRand.Lock()
			legacyCRTRand.state = entry.Seed
			legacyCRTRand.Unlock()
			var theme [mapgenThemeWordCount]legacyUint32
			theme[16], theme[21] = legacyUint32(entry.Radius), legacyUint32(entry.Count)
			prepareMapgenPrefabStarts((*mapgenDecorByte)(unsafe.Pointer(&theme)))
			legacyCRTRand.Lock()
			finalSeed := legacyCRTRand.state
			legacyCRTRand.Unlock()
			if *cursor != entry.Cursor || uint32(legacyWords.mapgenPrefabStartCount_833AF8) != entry.WrittenCount ||
				*order != entry.Order || finalSeed != entry.FinalSeed {
				t.Errorf("cursor %d count %d order %v seed %08x, want %d %d %v %08x",
					*cursor, legacyWords.mapgenPrefabStartCount_833AF8, *order, finalSeed,
					entry.Cursor, entry.WrittenCount, entry.Order, entry.FinalSeed)
			}
			var got [10]uint32
			for i, ptr := range positions {
				got[i] = *ptr
			}
			if got != entry.Positions {
				t.Errorf("start positions %08x, want %08x", got, entry.Positions)
			}
		})
	}
	if draws != 720 {
		t.Fatalf("original layouts have %d draws, want 720", draws)
	}
}
