package legacy

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"
)

func TestMapgenFreePointAgainstGameEXE(t *testing.T) {
	// GAME.EXE 005226D0 computes the intervals and tests each candidate
	// against the occupied rectangles. The fixture substitutes only the
	// CRT state service and records the actual calls to 005227B0.
	data, err := os.ReadFile("testdata/mapgen_free_point_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name                   string
		Bounds                 [4]uint32
		Scale, Seed, FinalSeed uint32
		Blocks                 [][4]uint32
		Intervals, Candidates  [][2]uint32
		Success                bool
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 144 {
		t.Fatalf("original comparison has %d room searches, want 144", len(cases))
	}

	legacyCRTRand.Lock()
	savedSeed := legacyCRTRand.state
	legacyCRTRand.Unlock()
	setSeed := func(seed uint32) {
		legacyCRTRand.Lock()
		legacyCRTRand.state = seed
		legacyCRTRand.Unlock()
	}
	currentSeed := func() uint32 {
		legacyCRTRand.Lock()
		defer legacyCRTRand.Unlock()
		return legacyCRTRand.state
	}
	t.Cleanup(func() { setSeed(savedSeed) })

	toBits := func(point *types.Pointf) [2]uint32 {
		return [2]uint32{math.Float32bits(point.X), math.Float32bits(point.Y)}
	}
	checks := 0
	for _, entry := range cases {
		checks += len(entry.Candidates)
		t.Run(entry.Name, func(t *testing.T) {
			room := mapgenRankedRoom{}
			for i, word := range entry.Bounds {
				room.bounds[i] = legacyUint32(word)
			}
			raw := unsafe.Pointer(&room)
			blocks := make([]mapGenOccupiedRect5227B0, len(entry.Blocks))
			t.Cleanup(func() {
				for i := range blocks {
					forgetMapgenPointer(unsafe.Pointer(&blocks[i]))
				}
			})
			head := mapgenRoomRectList(raw)
			for i := len(blocks) - 1; i >= 0; i-- {
				words := entry.Blocks[i]
				blocks[i] = mapGenOccupiedRect5227B0{
					bounds: mapgenRectBounds{
						min: mapgenWorldPoint{x: math.Float32frombits(words[0]), y: math.Float32frombits(words[1])},
						max: mapgenWorldPoint{x: math.Float32frombits(words[2]), y: math.Float32frombits(words[3])},
					},
					next: *head,
				}
				*head = registerMapgenPointer(unsafe.Pointer(&blocks[i]))
				if *head == 0 {
					t.Fatalf("could not register occupied rectangle %d", i)
				}
			}
			scale := math.Float32frombits(entry.Scale)
			var intervals, candidates [][2]uint32
			var point types.Pointf
			wantPoint := entry.Candidates[len(entry.Candidates)-1]
			setSeed(entry.Seed)
			ok := mapGenFindFreePoint5226D0(mapGenRoomBounds5226D0((*mapgenDecorByte)(raw)), scale, &point,
				func(low, high float32) float64 {
					intervals = append(intervals, [2]uint32{math.Float32bits(low), math.Float32bits(high)})
					return mapgenRandomFloat(low, high)
				}, func(p *types.Pointf) bool {
					candidates = append(candidates, toBits(p))
					return mapGenRoomOccupied5227B0((*mapgenDecorByte)(raw), p)
				})
			if !slices.Equal(intervals, entry.Intervals) {
				t.Errorf("intervals %08x, want %08x", intervals, entry.Intervals)
			}
			if !slices.Equal(candidates, entry.Candidates) {
				t.Errorf("candidates %08x, want %08x", candidates, entry.Candidates)
			}
			if seed := currentSeed(); ok != entry.Success || seed != entry.FinalSeed {
				t.Errorf("search = %t, seed %08x, want %t, %08x", ok, seed, entry.Success, entry.FinalSeed)
			}

			setSeed(entry.Seed)
			ok = mapgenFindRoomPoint((*mapgenDecorByte)(raw), scale, &point)
			if got, seed := toBits(&point), currentSeed(); got != wantPoint || ok != entry.Success || seed != entry.FinalSeed {
				t.Errorf("entry point: coordinates %08x, success %t, seed %08x, want %08x, %t, %08x",
					got, ok, seed, wantPoint, entry.Success, entry.FinalSeed)
			}
		})
	}
	if checks != 534 {
		t.Fatalf("original comparison has %d candidate checks, want 534", checks)
	}
}
