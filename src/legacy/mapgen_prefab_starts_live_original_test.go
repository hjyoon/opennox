package legacy

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

type mapgenPrefabStartSnapshot struct {
	Count     int32
	Cursor    uint32
	Order     [5]uint32
	Positions [10]uint32
}

type mapgenPrefabStartEvent struct {
	mapgenPrefabStartSnapshot
	Kind   string
	Bounds [2]uint32
}

func TestMapgenPrefabStartDrawOrderAgainstGameEXE(t *testing.T) {
	// Capture 00525DF0 with the CRT stream and edits at its random calls.
	data, err := os.ReadFile("testdata/mapgen_prefab_starts_live_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name       string
		Seed       uint32
		Radius     uint32
		ThemeCount int32
		Changes    []struct {
			At       int
			Count    *int32
			Order    *[2]uint32
			Position *[2]uint32
		}
		Events    []mapgenPrefabStartEvent
		Final     mapgenPrefabStartSnapshot
		FinalSeed uint32
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 23 {
		t.Fatalf("original preparations=%d, want 23", len(cases))
	}

	cursor := memmap.PtrUint32(0x5D4594, mapgenPrefabStartCursorOffset_833ACC)
	order := (*[5]uint32)(memmap.PtrOff(0x5D4594, mapgenPrefabStartOrderOffset_833AB8))
	count := &legacyWords.mapgenPrefabStartCount_833AF8
	positions := mapgenPrefabStartCells()
	snapshot := func() mapgenPrefabStartSnapshot {
		got := mapgenPrefabStartSnapshot{Cursor: *cursor, Count: int32(*count), Order: *order}
		for index, position := range positions {
			got.Positions[index] = *position
		}
		return got
	}
	restore := func(state mapgenPrefabStartSnapshot) {
		*cursor, *count, *order = state.Cursor, legacyUint32(state.Count), state.Order
		for index, position := range positions {
			*position = state.Positions[index]
		}
	}
	seed := func() uint32 {
		legacyCRTRand.Lock()
		defer legacyCRTRand.Unlock()
		return legacyCRTRand.state
	}
	setSeed := func(value uint32) {
		legacyCRTRand.Lock()
		legacyCRTRand.state = value
		legacyCRTRand.Unlock()
	}
	saved, savedSeed := snapshot(), seed()
	t.Cleanup(func() {
		restore(saved)
		setSeed(savedSeed)
	})

	initial := mapgenPrefabStartSnapshot{Cursor: 257, Count: 258, Order: [5]uint32{100, 101, 102, 103, 104}}
	for i := range initial.Positions {
		initial.Positions[i] = math.Float32bits(float32(200 + i))
	}
	total := 0
	for _, sample := range cases {
		total += len(sample.Events)
		t.Run(sample.Name, func(t *testing.T) {
			restore(initial)
			setSeed(sample.Seed)
			var events []mapgenPrefabStartEvent
			record := func(kind string, bounds [2]uint32) {
				index := len(events)
				events = append(events, mapgenPrefabStartEvent{snapshot(), kind, bounds})
				for _, change := range sample.Changes {
					if change.At != index {
						continue
					}
					if change.Count != nil {
						*count = legacyUint32(*change.Count)
					}
					if change.Order != nil {
						order[change.Order[0]] = change.Order[1]
					}
					if change.Position != nil {
						*positions[change.Position[0]] = change.Position[1]
					}
				}
			}
			var theme mapgenPrefabTheme
			theme.prefabCount, theme.radius = sample.ThemeCount, math.Float32frombits(sample.Radius)
			legacyMapgenLayout.preparePrefabStarts_525DF0(&theme,
				func(low, high int32) int32 {
					record("range", [2]uint32{uint32(low), uint32(high)})
					return mapgenRandomRange_526AC0(low, high)
				},
				func(low, high float32) float64 {
					record("coordinate", [2]uint32{math.Float32bits(low), math.Float32bits(high)})
					return mapgenRandomFloat_526BC0(low, high)
				})
			if !slices.Equal(events, sample.Events) {
				t.Errorf("random calls=%d, want %d", len(events), len(sample.Events))
				for index := 0; index < min(len(events), len(sample.Events)); index++ {
					if events[index] != sample.Events[index] {
						t.Errorf("first difference at call %d: got %+v, want %+v", index, events[index], sample.Events[index])
						break
					}
				}
			}
			if got := snapshot(); got != sample.Final {
				t.Errorf("final state=%+v, want %+v", got, sample.Final)
			}
			if got := seed(); got != sample.FinalSeed {
				t.Errorf("final CRT seed=%08x, want %08x", got, sample.FinalSeed)
			}
		})
	}
	if total != 74 {
		t.Errorf("original random calls=%d, want 74", total)
	}
}
