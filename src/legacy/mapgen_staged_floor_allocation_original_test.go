package legacy

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestMapgenStagedFloorAllocationAgainstGameEXE(t *testing.T) {
	// GAME.EXE 005040A0 ran with the game's x87 control word and
	// controlled native allocation and release calls.
	type entryResult struct {
		Prev, Next   int
		XBits, YBits uint32
		Kind         byte
	}
	type call struct {
		Call string
	}
	var cases []struct {
		Name                     string
		X, Y                     int32
		Kind, Count, FinalCount  uint32
		Prior, DirtyNext, Result bool
		FailAt, Head, PriorNext  int
		Calls                    []call
		Entry                    entryResult
	}
	data, err := os.ReadFile("testdata/mapgen_staged_floor_allocation_original.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 32 {
		t.Fatalf("original capture has %d allocation cases, want 32", len(cases))
	}
	calls := 0
	for _, test := range cases {
		calls += len(test.Calls)
		t.Run(test.Name, func(t *testing.T) {
			count := memmap.PtrUint32(0x5D4594, stagedMapFloorTileCountOffset_75ADDC)
			oldCount, oldHead := *count, mapStaging.tileHead
			oldAllocate, oldRelease := game4SupportAllocationService, game4SupportReleaseService
			t.Cleanup(func() {
				*count, mapStaging.tileHead = oldCount, oldHead
				game4SupportAllocationService, game4SupportReleaseService = oldAllocate, oldRelease
			})
			previous := mapStagedFloorTile{}
			entry := mapStagedFloorTile{}
			const payloadBase = -0x54f6f000 // PE32 bits 0xab091000.
			payload := floorTileFields{TileIndex: payloadBase, TileVariant: payloadBase + 1, EdgeIndex: payloadBase + 2, EdgeVariant: payloadBase + 3}
			layer := mapStagedFloorLayer{Fields: payload}
			*count, mapStaging.tileHead = test.Count, nil
			if test.Prior {
				mapStaging.tileHead, entry.Previous = &previous, &previous
			}
			if test.DirtyNext {
				entry.Next = &previous
			}

			pointerID := func(p *mapStagedFloorTile) int {
				switch p {
				case nil:
					return 0
				case &entry:
					return 1
				case &previous:
					return 2
				default:
					t.Fatalf("untracked staging pointer %p", p)
					return -1
				}
			}
			var observed []call
			allocations := 0
			game4SupportAllocationService = func(count, size uintptr) unsafe.Pointer {
				allocations++
				if count != 1 {
					t.Fatalf("allocation count %d, want 1", count)
				}
				switch allocations {
				case 1:
					observed = append(observed, call{"alloc-entry"})
					if size != unsafe.Sizeof(entry) {
						t.Fatalf("entry allocation size %d, want %d", size, unsafe.Sizeof(entry))
					}
					if allocations != test.FailAt {
						return unsafe.Pointer(&entry)
					}
				case 2:
					observed = append(observed, call{"alloc-layer"})
					if size != unsafe.Sizeof(layer) {
						t.Fatalf("layer allocation size %d, want %d", size, unsafe.Sizeof(layer))
					}
					if allocations != test.FailAt {
						return unsafe.Pointer(&layer)
					}
				default:
					t.Fatal("unexpected third allocation")
				}
				return nil
			}
			game4SupportReleaseService = func(p unsafe.Pointer) {
				if p != unsafe.Pointer(&entry) {
					t.Fatalf("released pointer %p, want entry %p", p, &entry)
				}
				observed = append(observed, call{"release-entry"})
			}
			got := mapStageFloorTile5040A0(test.X, test.Y, byte(test.Kind))
			if (got != nil) != test.Result || *count != test.FinalCount || pointerID(mapStaging.tileHead) != test.Head ||
				pointerID(previous.Next) != test.PriorNext || !slices.Equal(observed, test.Calls) {
				t.Errorf("allocation got result %t, count %d, head %d, prior next %d, calls %v; want %t, %d, %d, %d, %v",
					got != nil, *count, pointerID(mapStaging.tileHead), pointerID(previous.Next), observed,
					test.Result, test.FinalCount, test.Head, test.PriorNext, test.Calls)
			}
			if got != nil {
				state := entryResult{pointerID(got.Previous), pointerID(got.Next), math.Float32bits(got.X), math.Float32bits(got.Y), got.LayerKind}
				if got != &entry || got.Layer != &layer || state != test.Entry {
					t.Errorf("entry got prev %d, next %d, coordinate bits %08x/%08x and kind %d; want %d, %d, %08x/%08x and %d",
						state.Prev, state.Next, state.XBits, state.YBits, state.Kind,
						test.Entry.Prev, test.Entry.Next, test.Entry.XBits, test.Entry.YBits, test.Entry.Kind)
				}
			}
			if layer.Fields != payload || layer.Subtiles != nil {
				t.Fatalf("the layer allocator's data was changed: %+v", layer)
			}
		})
	}
	if calls != 64 {
		t.Fatalf("original capture has %d allocation/release calls, want 64", calls)
	}
}
