package legacy

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenDecorEntryAgainstGameEXE(t *testing.T) {
	// GAME.EXE 005224B0 computes a count and dispatches each decoration
	// kind. The fixture records the requests made to its placement services.
	type event struct {
		Kind string
		Args []int64
	}
	data, err := os.ReadFile("testdata/mapgen_decor_entry_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name                   string
		Kind                   uint32
		Draw, Low, High        int32
		RoomSize               [2]int32
		Density, KindAfterRoll *uint32
		ChoicesAfterSpawn      []uint32
		SpawnResults           []bool
		LookupIndex            int32
		TryResults             []bool
		Point                  [2]uint32
		Found, Created         bool
		Modifiers              [4]uint32
		ModifiersAfterFind     *[4]uint32
		Calls                  []event
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 48 {
		t.Fatalf("original comparison has %d entries, want 48", len(cases))
	}
	modifierSets := func(words [4]uint32) [mapgenItemSetSlotCount]mapgenItemSet {
		return [mapgenItemSetSlotCount]mapgenItemSet{
			{head: legacyUint32(words[0]), count: int32(words[1])},
			{head: legacyUint32(words[2]), count: int32(words[3])},
		}
	}
	totalCalls := 0
	for _, sample := range cases {
		totalCalls += len(sample.Calls)
		t.Run(sample.Name, func(t *testing.T) {
			entry := mapGenDecorEntry{
				_type:         legacyUint32(sample.Kind),
				min_count:     legacyInt32(sample.Low),
				max_count:     legacyInt32(sample.High),
				choices_token: 0x222,
			}
			if sample.Density != nil {
				entry.density_enabled = 1
				entry.density = mapgenDecorFloat(math.Float32frombits(*sample.Density))
			}
			size := [2]mapgenDimension{mapgenDimension(sample.RoomSize[0]), mapgenDimension(sample.RoomSize[1])}
			modifiers := modifierSets(sample.Modifiers)
			unit := &server.Object{}
			var calls []event
			record := func(kind string, args ...int64) {
				calls = append(calls, event{Kind: kind, Args: args})
			}
			spawnIndex, tryIndex := 0, 0
			mapGenPopulateDecorEntry5224B0(&entry, &size, &modifiers, mapGenDecorPlacement{
				roll: func(low, high int32) int32 {
					record("roll", int64(low), int64(high))
					if sample.KindAfterRoll != nil {
						entry._type = legacyUint32(*sample.KindAfterRoll)
					}
					return sample.Draw
				},
				spawn: func(*mapGenDecorEntry) *server.Object {
					record("spawn")
					index := spawnIndex
					spawnIndex++
					if index < len(sample.ChoicesAfterSpawn) {
						entry.choices_token = legacyUint32(sample.ChoicesAfterSpawn[index])
					}
					if index < len(sample.SpawnResults) && !sample.SpawnResults[index] {
						return nil
					}
					return unit
				},
				give: func(target *server.Object, token uint32) {
					if target != unit {
						t.Fatal("inventory choice was passed a different object")
					}
					record("give", int64(token))
				},
				lookup: func(*mapGenDecorEntry) int32 {
					record("lookup")
					return sample.LookupIndex
				},
				tryObject: func(_ *mapGenDecorEntry, index int32) bool {
					record("try", int64(index))
					cursor := tryIndex
					tryIndex++
					return cursor >= len(sample.TryResults) || sample.TryResults[cursor]
				},
				clear: func() { record("clear") },
				find: func(scale float32, dst *types.Pointf) bool {
					record("find", int64(math.Float32bits(scale)))
					*dst = types.Ptf(math.Float32frombits(sample.Point[0]), math.Float32frombits(sample.Point[1]))
					if sample.ModifiersAfterFind != nil {
						modifiers = modifierSets(*sample.ModifiersAfterFind)
					}
					return sample.Found
				},
				enchanted: func(_ *mapGenDecorEntry, set mapgenItemSet) *server.Object {
					record("enchanted", int64(set.head), int64(set.count))
					if sample.Created {
						return unit
					}
					return nil
				},
				book: func(*mapGenDecorEntry) *server.Object {
					record("book")
					if sample.Created {
						return unit
					}
					return nil
				},
				move: func(target *server.Object, point *types.Pointf) {
					if target != unit {
						t.Fatal("placement was passed a different object")
					}
					record("move", int64(math.Float32bits(point.X)), int64(math.Float32bits(point.Y)))
				},
			})
			if !slices.EqualFunc(calls, sample.Calls, func(got, want event) bool {
				return got.Kind == want.Kind && slices.Equal(got.Args, want.Args)
			}) {
				t.Errorf("service calls %+v, want %+v", calls, sample.Calls)
			}
		})
	}
	if totalCalls != 159 {
		t.Fatalf("original comparison has %d calls, want 159", totalCalls)
	}
}
