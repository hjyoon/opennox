package legacy

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"unsafe"
)

type mapgenPrefabCommitEvent struct {
	Step      string
	Room      int
	Neighbor  int
	Direction int32
	Count     uint32
}

type mapgenPrefabCommitChange struct {
	Step  string
	After int
	Slot  int // -1 changes the count. Other values replace a slot.
	Value uint32
}

type mapgenPrefabCommitCase struct {
	Name         string
	InitialCount uint32
	Blocked      int
	Changes      []mapgenPrefabCommitChange
	Result       int32
	Count        uint32
	Slots        [3]int
	Trace        []mapgenPrefabCommitEvent
	ExtraRelease []mapgenPrefabCommitEvent
}

func TestMapgenPrefabCommitOrderAgainstGameEXE(t *testing.T) {
	// GAME.EXE 0054BA60 ran with controlled occupant, list, release, and
	// link calls so the fixture could change the scratch list mid-call.
	data, err := os.ReadFile("testdata/mapgen_prefab_commit_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []mapgenPrefabCommitCase
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 15 {
		t.Fatalf("original prefab commit cases=%d, want 15", len(samples))
	}
	InitBlobData()
	steps := 0
	for _, sample := range samples {
		steps += len(sample.Trace)
		t.Run(sample.Name, func(t *testing.T) {
			testMapgenPrefabCommitCase(t, sample)
		})
	}
	if steps != 95 {
		t.Errorf("original prefab commit steps=%d, want 95", steps)
	}
}

func TestMapgenPrefabCommitKeepsValidSlotForEmptyCount(t *testing.T) {
	InitBlobData()
	t.Run("empty-at-entry", func(t *testing.T) {
		testMapgenPrefabCommitCase(t, mapgenPrefabCommitCase{Blocked: -1, Slots: [3]int{2, 3, 4}})
	})
	t.Run("emptied-after-first-link", func(t *testing.T) {
		testMapgenPrefabCommitCase(t, mapgenPrefabCommitCase{
			InitialCount: 2,
			Blocked:      -1,
			Changes:      []mapgenPrefabCommitChange{{Step: "link", After: 1, Slot: -1, Value: 0}},
			Result:       1,
			Slots:        [3]int{2, 3, 4},
			Trace: []mapgenPrefabCommitEvent{
				{Step: "occupant", Room: 2, Count: 2},
				{Step: "occupant", Room: 3, Count: 2},
				{Step: "publish", Room: 2, Count: 2},
				{Step: "publish", Room: 3, Count: 2},
				{Step: "link", Room: 0, Neighbor: 2, Count: 2},
				{Step: "link", Room: 1, Neighbor: 3, Direction: 1, Count: 0},
			},
		})
	})
}

func testMapgenPrefabCommitCase(t *testing.T, sample mapgenPrefabCommitCase) {
	t.Helper()
	isolateMapgenPrefabConnectorTestState(t)
	var rooms [5]mapgenRankedRoom
	var tokens [5]uint32
	roomIDs := make(map[unsafe.Pointer]int, len(rooms))
	for index := range rooms {
		room := unsafe.Pointer(&rooms[index])
		tokens[index] = registerMapgenPointer(room)
		roomIDs[room] = index
		t.Cleanup(func() { forgetMapgenPointer(room) })
	}
	identify := func(room unsafe.Pointer) int {
		index, ok := roomIDs[room]
		if !ok {
			t.Fatalf("unexpected room %p", room)
		}
		return index
	}
	count := game5ConnectorCount()
	*count = sample.InitialCount
	for slot := range sample.Slots {
		*game5ConnectorToken(uint32(slot)) = tokens[2+slot]
	}
	var trace []mapgenPrefabCommitEvent
	calls := make(map[string]int)
	record := func(event mapgenPrefabCommitEvent) {
		event.Count = *count
		trace = append(trace, event)
		calls[event.Step]++
		for _, change := range sample.Changes {
			if change.Step != event.Step || change.After != calls[event.Step] {
				continue
			}
			if change.Slot < 0 {
				*count = change.Value
			} else {
				*game5ConnectorToken(uint32(change.Slot)) = tokens[change.Value]
			}
		}
	}
	access := mapgenPrefabConnectorCommitAccess{
		findOccupant: func(room *mapgenDecorByte) unsafe.Pointer {
			id := identify(unsafe.Pointer(room))
			record(mapgenPrefabCommitEvent{Step: "occupant", Room: id})
			if id == sample.Blocked {
				return unsafe.Pointer(&rooms[1])
			}
			return nil
		},
		publish: func(room *legacyUint32) {
			record(mapgenPrefabCommitEvent{Step: "publish", Room: identify(unsafe.Pointer(room))})
		},
		release: func(room unsafe.Pointer) {
			record(mapgenPrefabCommitEvent{Step: "release", Room: identify(room)})
		},
		link: func(room, neighbor *mapgenDecorByte, direction legacyInt32) {
			record(mapgenPrefabCommitEvent{
				Step: "link", Room: identify(unsafe.Pointer(room)),
				Neighbor: identify(unsafe.Pointer(neighbor)), Direction: int32(direction),
			})
		},
	}
	result := commitMapgenPrefabConnectors_54BA60(uintptr(tokens[0]), uintptr(tokens[1]), 0, 1, access)
	wantCount := sample.Count
	wantSlots := sample.Slots
	if sample.Blocked >= 0 {
		// OpenNox releases the slots owned by the attempt and clears the
		// temporary list, including when a release reduces its live count.
		wantCount, wantSlots = 0, [3]int{}
	}
	if int32(result) != sample.Result || *count != wantCount {
		t.Errorf("result=%d count=%d, want %d/%d", result, *count, sample.Result, wantCount)
	}
	for slot, id := range wantSlots {
		var want uint32
		if id != 0 {
			want = tokens[id]
		}
		if got := *game5ConnectorToken(uint32(slot)); got != want {
			t.Errorf("slot %d=%#x, want %#x", slot, got, want)
		}
	}
	wantTrace := append(slices.Clone(sample.Trace), sample.ExtraRelease...)
	if !slices.Equal(trace, wantTrace) {
		t.Errorf("calls=%+v, want %+v", trace, wantTrace)
	}
}
