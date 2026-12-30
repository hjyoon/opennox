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
	Shared      bool
	Edits       []struct {
		At   int
		A, B *[2]int32
	}
	Prefab *struct {
		Side          int32
		CandidateSize [2]int32
	}
	Blocker *[2]int32
	Result  int32
	Count   uint32
	Slots   [3]int
	Halls   []struct {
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
	testMapgenPrefabConnectorsAgainstGameEXE(t, "mapgen_prefab_connectors_original.json", 210, 406, 4)
}

func TestMapgenPrefabConnectorLiveEndpointsAgainstGameEXE(t *testing.T) {
	// The allocator updates the input coordinate records between the original
	// hallway builders' reads. Two cases enter through 0054B2D0's marker.
	testMapgenPrefabConnectorsAgainstGameEXE(t, "mapgen_connector_live_endpoints_original.json", 24, 44, 0)
}

func testMapgenPrefabConnectorsAgainstGameEXE(t *testing.T, fixture string, wantSamples, wantPositions, wantBlocked int) {
	t.Helper()
	data, err := os.ReadFile("testdata/" + fixture)
	if err != nil {
		t.Fatal(err)
	}
	var samples []mapgenPrefabConnectorSample
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != wantSamples {
		t.Fatalf("original prefab connections = %d, want %d", len(samples), wantSamples)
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
	if positions != wantPositions || blocked != wantBlocked {
		t.Errorf("original placed positions=%d blocked=%d, want %d/%d", positions, blocked, wantPositions, wantBlocked)
	}
}

func isolateMapgenPrefabConnectorTestState(t *testing.T) {
	t.Helper()
	oldList, oldGrid := legacyMapgenLayout.rooms, legacyMapgenLayout.grid
	oldHead := legacyWords.mapgenRoomListHeadToken_833A9C
	oldAllocate, oldRelease := game4SupportAllocationService, game4SupportReleaseService
	oldCount := *game5ConnectorCount()
	var oldSlots [3]uint32
	for i := range oldSlots {
		slot := game5ConnectorToken(uint32(i))
		oldSlots[i] = *slot
		*slot = 0
	}
	t.Cleanup(func() {
		legacyMapgenLayout.rooms, legacyMapgenLayout.grid = oldList, oldGrid
		legacyWords.mapgenRoomListHeadToken_833A9C = oldHead
		game4SupportAllocationService, game4SupportReleaseService = oldAllocate, oldRelease
		*game5ConnectorCount() = oldCount
		for i, token := range oldSlots {
			*game5ConnectorToken(uint32(i)) = token
		}
	})
	legacyMapgenLayout.rooms, legacyMapgenLayout.grid = mapgenRoomList{}, mapgenGridStorage{}
	legacyWords.mapgenRoomListHeadToken_833A9C = 0
	*game5ConnectorCount() = 0
}

func blockMapgenPrefabConnectorTestCell(t *testing.T, position [2]int32, token uint32) {
	t.Helper()
	const half = 12
	var cells [2*half + 1][2*half + 1]mapgenGridCell
	var rows [2*half + 1]*mapgenGridCell
	for i := range rows {
		rows[i] = &cells[i][0]
	}
	legacyMapgenLayout.grid.mapgenGridView = mapgenGridView{rows: rows[:], offset: half}
	cell := legacyMapgenLayout.grid.at(position[0], position[1])
	if cell == nil {
		t.Fatal("blocked cell is outside the fixture grid")
	}
	cell.room = token
}

func testMapgenPrefabConnectorSample(t *testing.T, sample mapgenPrefabConnectorSample) {
	t.Helper()
	isolateMapgenPrefabConnectorTestState(t)
	*game5ConnectorCount() = 7

	var rooms [5]mapgenRoomRecord
	t.Cleanup(func() {
		for i := range rooms {
			forgetMapgenPointer(unsafe.Pointer(&rooms[i]))
		}
	})
	var tokens [5]uint32
	roomIDs := make(map[unsafe.Pointer]int, len(rooms))
	for i := range rooms {
		address := unsafe.Pointer(&rooms[i])
		tokens[i] = registerMapgenPointer(address)
		roomIDs[address] = i
	}
	rooms[0].kind, rooms[1].kind = 1, 1
	if sample.Blocker != nil {
		blockMapgenPrefabConnectorTestCell(t, *sample.Blocker, tokens[1])
	}
	a := mapgenPrefabIntPoint5262F0{x: sample.A[0], y: sample.A[1]}
	b := mapgenPrefabIntPoint5262F0{x: sample.B[0], y: sample.B[1]}
	firstPoint, secondPoint := &a, &b
	if sample.Shared {
		secondPoint = firstPoint
	}
	var prefab mapgenThemePrefabRecord
	if sample.Prefab != nil {
		prefab.room = tokens[0]
		marker := &prefab.markers[sample.Prefab.Side]
		*marker = mapgenPrefabExit5262F0{mapgenPrefabIntPoint5262F0: a, count: sample.Width, present: 1}
		firstPoint = &marker.mapgenPrefabIntPoint5262F0
		for axis, coord := range sample.B {
			rooms[1].grid[axis] = legacyUint32(coord)
			rooms[1].cellDimensions[axis] = mapgenDimension(sample.Prefab.CandidateSize[axis])
		}
	}
	allocations := 0
	game4SupportAllocationService = func(count, size uintptr) unsafe.Pointer {
		if count != 1 || size != mapgenRoomRecordSize || allocations >= len(sample.Halls) {
			t.Fatalf("unexpected hall allocation %d (%d × %d bytes)", allocations, count, size)
		}
		room := &rooms[2+allocations]
		for _, edit := range sample.Edits {
			if edit.At != allocations {
				continue
			}
			if edit.A != nil {
				*firstPoint = mapgenPrefabIntPoint5262F0{x: edit.A[0], y: edit.A[1]}
			}
			if edit.B != nil {
				*secondPoint = mapgenPrefabIntPoint5262F0{x: edit.B[0], y: edit.B[1]}
			}
		}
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
		result = legacyMapgenLayout.connectVerticalHall_54B810(first, second, firstPoint, secondPoint, sample.Width)
	case "horizontal":
		result = legacyMapgenLayout.connectHorizontalHall_54BB20(first, second, firstPoint, secondPoint, sample.Width)
	case "north":
		result = legacyMapgenLayout.connectNorthPrefabElbow_54BD90(first, second, firstPoint, secondPoint, sample.Width)
	case "south":
		result = legacyMapgenLayout.connectSouthPrefabElbow_54BF20(first, second, firstPoint, secondPoint, sample.Width)
	case "prefab":
		result = legacyMapgenLayout.connectPrefabToRoom_54B2D0(&prefab, legacyInt32(sample.Prefab.Side), &rooms[1])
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
	listed := legacyMapgenLayout.rooms.head
	for _, id := range slices.Backward(sample.Published) {
		if listed != &rooms[id] {
			t.Fatalf("room %d is out of order in the list", id)
		}
		listed = mapgenNextListedRoom(listed)
	}
	if listed != nil {
		t.Error("unexpected room in the published list")
	}
}

func TestMapgenPrefabConnectionRereadsRoomBetweenAttempts(t *testing.T) {
	// GAME.EXE 0054B2D0 reloads the prefab's room at +0x94 before each
	// straight or elbow attempt. Reject the first hall after replacing it.
	InitBlobData()
	for _, sample := range []struct {
		name                  string
		side                  int
		origin, size, blocked [2]int32
	}{
		{"north", 0, [2]int32{-4, -10}, [2]int32{9, 2}, [2]int32{0, -8}},
		{"south", 1, [2]int32{-4, 9}, [2]int32{9, 2}, [2]int32{0, 8}},
		{"east", 2, [2]int32{9, -4}, [2]int32{9, 9}, [2]int32{8, 0}},
		{"west", 3, [2]int32{-17, -4}, [2]int32{9, 9}, [2]int32{-8, 0}},
	} {
		t.Run(sample.name, func(t *testing.T) {
			isolateMapgenPrefabConnectorTestState(t)
			var prefabRoom, replacement, candidate mapgenRoomRecord
			var halls [4]mapgenRoomRecord
			t.Cleanup(func() {
				forgetMapgenPointer(unsafe.Pointer(&prefabRoom))
				forgetMapgenPointer(unsafe.Pointer(&replacement))
				forgetMapgenPointer(unsafe.Pointer(&candidate))
				for i := range halls {
					forgetMapgenPointer(unsafe.Pointer(&halls[i]))
				}
			})
			prefabRoom.kind, replacement.kind = 1, 1
			mapgenInitRoomGeometry(&candidate.mapgenRoomGeometry, sample.size[0], sample.size[1])
			candidate.grid = [2]legacyUint32{legacyUint32(sample.origin[0]), legacyUint32(sample.origin[1])}
			prefab := mapgenThemePrefabRecord{room: mapgenRoomToken(&prefabRoom)}
			prefab.markers[sample.side] = mapgenPrefabExit5262F0{count: 1, present: 1}
			replacementToken := mapgenRoomToken(&replacement)
			blockMapgenPrefabConnectorTestCell(t, sample.blocked, mapgenRoomToken(&candidate))

			allocations := 0
			game4SupportAllocationService = func(count, size uintptr) unsafe.Pointer {
				if count != 1 || size != mapgenRoomRecordSize || allocations >= len(halls) {
					t.Fatalf("unexpected hall allocation %d (%d × %d bytes)", allocations, count, size)
				}
				if allocations == 0 {
					prefab.room = replacementToken
				}
				room := &halls[allocations]
				allocations++
				return unsafe.Pointer(room)
			}
			var released []unsafe.Pointer
			game4SupportReleaseService = func(room unsafe.Pointer) { released = append(released, room) }
			got := legacyMapgenLayout.connectPrefabToRoom_54B2D0(&prefab, legacyInt32(sample.side), &candidate)
			if got != 1 || allocations != len(halls) || len(released) != 1 || released[0] != unsafe.Pointer(&halls[0]) {
				t.Fatalf("connection result=%d allocations=%d released=%v", got, allocations, released)
			}
			var want [4]uint8
			want[sample.side] = 1
			if prefabRoom.counts != [4]uint8{} || replacement.counts != want {
				t.Errorf("prefab links before replacement=%v after replacement=%v, want empty/%v",
					prefabRoom.counts, replacement.counts, want)
			}
		})
	}
}
