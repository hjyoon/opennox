package legacy

import (
	"encoding/json"
	"os"
	"testing"
	"unsafe"
)

type mapgenPrefabConnectorTurnCase struct {
	Name                    string
	BeforeCount, AfterCount uint32
	BeforeSlots, AfterSlots [3]int
	First, Second, Target   int
	Direction               int32
	Cell                    [2]int32
	Position                [2]uint32
}

func TestMapgenPrefabConnectorTurnSlotAgainstGameEXE(t *testing.T) {
	// The four original hallway builders read the active scratch slot after
	// linking the first two halls. The original link can replace that slot.
	data, err := os.ReadFile("testdata/mapgen_connector_turn_slot_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []mapgenPrefabConnectorTurnCase
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 32 {
		t.Fatalf("original turn placements=%d, want 32", len(samples))
	}
	InitBlobData()
	for _, sample := range samples {
		t.Run(sample.Name, func(t *testing.T) { testMapgenPrefabConnectorTurn(t, sample) })
	}
	t.Run("missing-slot-keeps-allocated-hall", func(t *testing.T) {
		sample := samples[0]
		sample.AfterSlots[1] = 0
		testMapgenPrefabConnectorTurn(t, sample)
	})
	t.Run("count-outside-builder-slots-keeps-allocated-hall", func(t *testing.T) {
		sample := samples[0]
		sample.AfterCount = 3
		testMapgenPrefabConnectorTurn(t, sample)
	})
}

func testMapgenPrefabConnectorTurn(t *testing.T, sample mapgenPrefabConnectorTurnCase) {
	t.Helper()
	isolateMapgenPrefabConnectorTestState(t)
	var rooms [7]mapgenRoomRecord
	var tokens [7]uint32
	for index := 1; index < len(rooms); index++ {
		raw := unsafe.Pointer(&rooms[index])
		tokens[index] = registerMapgenPointer(raw)
		t.Cleanup(func() { forgetMapgenPointer(raw) })
	}
	*game5ConnectorCount() = sample.BeforeCount
	for slot, room := range sample.BeforeSlots {
		*game5ConnectorToken(uint32(slot)) = tokens[room]
	}
	links := 0
	allocated := unsafe.Pointer(&rooms[sample.BeforeSlots[sample.BeforeCount]])
	placeMapgenConnectorTurn(allocated, sample.Cell[0], sample.Cell[1], sample.Direction,
		func(first, second uint32, direction int32) {
			links++
			if game5ConnectorRoom(first) != (*mapgenDecorByte)(unsafe.Pointer(&rooms[sample.First])) ||
				game5ConnectorRoom(second) != (*mapgenDecorByte)(unsafe.Pointer(&rooms[sample.Second])) ||
				direction != sample.Direction {
				t.Fatal("turn linked a different pair of halls or used another direction")
			}
			*game5ConnectorCount() = sample.AfterCount
			for slot, room := range sample.AfterSlots {
				*game5ConnectorToken(uint32(slot)) = tokens[room]
			}
		})
	if links != 1 {
		t.Errorf("link operations=%d, want 1", links)
	}
	if count := *game5ConnectorCount(); count != sample.AfterCount {
		t.Errorf("count after positioning=%d, want %d", count, sample.AfterCount)
	}
	for index := 1; index < len(rooms); index++ {
		var position [2]uint32
		var grid [2]int32
		if index == sample.Target {
			position = sample.Position
			grid = sample.Cell
		}
		actual := rooms[index]
		if got := [2]uint32{uint32(actual.position[0]), uint32(actual.position[1])}; got != position {
			t.Errorf("room %d position=%08x, want %08x", index, got, position)
		}
		if got := [2]int32{int32(actual.grid[0]), int32(actual.grid[1])}; got != grid {
			t.Errorf("room %d grid=%v, want %v", index, got, grid)
		}
	}
}
