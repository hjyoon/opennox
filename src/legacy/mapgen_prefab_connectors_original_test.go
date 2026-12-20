package legacy

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"unsafe"
)

type mapgenPrefabConnectorSample struct {
	Name, Entry string
	A, B        [2]int32
	Width       int32
	Blocker     *[2]int32
	Result      int32
	Count       uint32
	Slots       [3]int
	Halls       []struct {
		Kind     uint32
		Cells    [2]int32
		Position [2]uint32
	}
	Links     [][3]int
	Published []int
	Released  []int
}

func TestMapgenPrefabConnectorGeometryAgainstGameEXE(t *testing.T) {
	// GAME.EXE 0054B810, 0054BB20, 0054BD90 and 0054BF20 place the
	// halls. The reference runs 0054BA60 with controlled grid occupancy.
	data, err := os.ReadFile("testdata/mapgen_prefab_connectors_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []mapgenPrefabConnectorSample
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 210 {
		t.Fatalf("original prefab connections = %d, want 210", len(samples))
	}
	InitBlobData()
	positions, blocked := 0, 0
	for _, sample := range samples {
		positions += len(sample.Halls)
		if sample.Blocker != nil {
			blocked++
		}
		t.Run(sample.Name, func(t *testing.T) {
			testMapgenPrefabConnectorSample(t, sample)
		})
	}
	if positions != 406 || blocked != 4 {
		t.Errorf("original placed positions=%d blocked=%d, want 406/4", positions, blocked)
	}
}

func testMapgenPrefabConnectorSample(t *testing.T, sample mapgenPrefabConnectorSample) {
	t.Helper()
	oldList, oldGrid := mapgenRooms, mapgenGrid
	oldHead := legacyWords.mapgenRoomListHeadToken_833A9C
	oldAllocate, oldRelease := game4SupportAllocationService, game4SupportReleaseService
	oldCount := *game5ConnectorCount()
	var oldSlots [3]uint32
	for i := range oldSlots {
		slot := game5ConnectorToken(uint32(i))
		oldSlots[i] = *slot
		*slot = 0
	}
	var rooms [5]mapgenRankedRoom
	t.Cleanup(func() {
		mapgenRooms, mapgenGrid = oldList, oldGrid
		legacyWords.mapgenRoomListHeadToken_833A9C = oldHead
		game4SupportAllocationService, game4SupportReleaseService = oldAllocate, oldRelease
		*game5ConnectorCount() = oldCount
		for i, token := range oldSlots {
			*game5ConnectorToken(uint32(i)) = token
		}
		for i := range rooms {
			forgetMapgenPointer(unsafe.Pointer(&rooms[i]))
		}
	})
	mapgenRooms, mapgenGrid = mapgenRoomList{}, mapgenGridStorage{}
	legacyWords.mapgenRoomListHeadToken_833A9C = 0
	*game5ConnectorCount() = 7

	var tokens [5]uint32
	roomIDs := make(map[unsafe.Pointer]int, len(rooms))
	for i := range rooms {
		address := unsafe.Pointer(&rooms[i])
		tokens[i] = registerMapgenPointer(address)
		roomIDs[address] = i
	}
	rooms[0].kind, rooms[1].kind = 1, 1
	if sample.Blocker != nil {
		const half = 10
		var cells [2*half + 1][2*half + 1]mapgenGridCell
		var rows [2*half + 1]*mapgenGridCell
		for i := range rows {
			rows[i] = &cells[i][0]
		}
		mapgenGrid.mapgenGridView = mapgenGridView{rows: rows[:], offset: half}
		cell := mapgenGrid.at(sample.Blocker[0], sample.Blocker[1])
		if cell == nil {
			t.Fatal("blocked cell is outside the fixture grid")
		}
		cell.room = tokens[1]
	}
	allocations := 0
	game4SupportAllocationService = func(count, size uintptr) unsafe.Pointer {
		if count != 1 || size != mapgenRoomRecordSize || allocations >= len(sample.Halls) {
			t.Fatalf("unexpected hall allocation %d (%d × %d bytes)", allocations, count, size)
		}
		room := &rooms[2+allocations]
		allocations++
		return unsafe.Pointer(room)
	}
	var released []int
	game4SupportReleaseService = func(room unsafe.Pointer) {
		id, ok := roomIDs[room]
		if !ok {
			t.Fatalf("unexpected released room %p", room)
		}
		released = append(released, id)
	}
	first, second := uintptr(tokens[0]), uintptr(tokens[1])
	var result legacyInt32
	switch sample.Entry {
	case "vertical":
		result = game5ConnectVertical(first, second, sample.A, sample.B, sample.Width)
	case "horizontal":
		result = game5ConnectHorizontal(first, second, sample.A, sample.B, sample.Width)
	case "north", "south":
		result = game5ConnectElbow(first, second, sample.A, sample.B, sample.Width, sample.Entry == "south")
	default:
		t.Fatalf("unexpected connector %q", sample.Entry)
	}
	if int32(result) != sample.Result || allocations != len(sample.Halls) {
		t.Fatalf("result=%d allocations=%d, want %d/%d", result, allocations, sample.Result, len(sample.Halls))
	}
	if !slices.Equal(released, sample.Released) {
		t.Errorf("released rooms=%v, want %v", released, sample.Released)
	}
	count, slots := sample.Count, sample.Slots
	if sample.Blocker != nil {
		// After releasing the same rooms, OpenNox clears the freed slots.
		count, slots = 0, [3]int{}
	}
	if got := *game5ConnectorCount(); got != count {
		t.Errorf("connector count=%d, want %d", got, count)
	}
	for i, id := range slots {
		var want uint32
		if id != 0 {
			want = tokens[id]
		}
		if got := *game5ConnectorToken(uint32(i)); got != want {
			t.Errorf("slot %d=%#x, want %#x", i, got, want)
		}
	}
	for i, hall := range sample.Halls {
		room := &rooms[i+2]
		cells := [2]int32{int32(room.cellDimensions[0]), int32(room.cellDimensions[1])}
		point := [2]uint32{uint32(room.position[0]), uint32(room.position[1])}
		if uint32(room.kind) != hall.Kind || cells != hall.Cells || point != hall.Position {
			t.Errorf("hall %d kind=%d cells=%v point=%08x, want %d %v %08x",
				i, room.kind, cells, point, hall.Kind, hall.Cells, hall.Position)
		}
	}
	var wantedLinks [5][4][]uint32
	opposite := [4]int{1, 0, 3, 2}
	for _, link := range sample.Links {
		first, second, direction := link[0], link[1], link[2]
		wantedLinks[first][direction] = append(wantedLinks[first][direction], tokens[second])
		reverse := opposite[direction]
		wantedLinks[second][reverse] = append(wantedLinks[second][reverse], tokens[first])
	}
	for id := range rooms[:2+allocations] {
		for direction, want := range wantedLinks[id] {
			if got := rooms[id].links[direction][:rooms[id].counts[direction]]; !slices.Equal(got, want) {
				t.Errorf("room %d links on side %d=%#x, want %#x", id, direction, got, want)
			}
		}
	}
	listed := mapgenRooms.head
	for _, id := range slices.Backward(sample.Published) {
		if listed != (*mapgenRoomListNode)(unsafe.Pointer(&rooms[id])) {
			t.Fatalf("room %d is out of order in the list", id)
		}
		listed = mapgenNextListedRoom(listed, mapgenResolveListedRoom)
	}
	if listed != nil {
		t.Error("unexpected room in the published list")
	}
}
