package legacy

import (
	"math"
	"testing"
)

func TestMapgenRoomFloorInterior(t *testing.T) {
	allocate := func() (*mapgenRoomRecord, uint32) {
		raw, token := mapgenAllocateDecorRecord(mapgenRoomRecordSize)
		if raw == nil || token == 0 {
			t.Fatal("could not allocate room floor fixture")
		}
		t.Cleanup(func() { mapgenReleaseDecorRecord(raw) })
		return (*mapgenRoomRecord)(raw), uint32(token)
	}
	room, _ := allocate()
	ordinary, roomToken := allocate()
	hall, hallToken := allocate()
	ordinary.kind = 1
	hall.kind = 2
	room.cellDimensions = [2]mapgenDimension{6, 9}
	origin := [2]float32{-234.25, 111.5}
	room.position = [2]legacyUint32{legacyUint32(math.Float32bits(origin[0])), legacyUint32(math.Float32bits(origin[1]))}

	const cellSize = 32.526913
	check := func(wantOrigin [2]float32, wantCells [2]int32, first, last int) {
		t.Helper()
		point, cells := mapgenRoomFloorInterior(room)
		gotOrigin := [2]uint32{math.Float32bits(float32(point.x)), math.Float32bits(float32(point.y))}
		wantBits := [2]uint32{math.Float32bits(wantOrigin[0]), math.Float32bits(wantOrigin[1])}
		gotCells := [2]int32{int32(cells[0]), int32(cells[1])}
		if gotOrigin != wantBits || gotCells != wantCells {
			t.Fatalf("type %d, neighbors %d/%d: origin %x, cells %v, want %x and %v",
				room.kind, first, last, gotOrigin, gotCells, wantBits, wantCells)
		}
	}
	check([2]float32{}, [2]int32{}, 0, 0)
	room.kind = 1
	check([2]float32{addX87Float32MemoryAndStore(origin[0], cellSize),
		addX87Float32MemoryAndStore(origin[1], cellSize)}, [2]int32{4, 7}, 0, 0)

	// The first and last neighbors are indexed as missing, room, and hall.
	tokens := [3]uint32{0, roomToken, hallToken}
	lengthChange := [3][3]int32{{-1, -2, 0}, {-1, -2, 0}, {0, -1, 1}}
	nearShift := [3]float32{cellSize, cellSize, 0}
	farShift := [3]float32{0, cellSize, -cellSize}
	for _, tc := range []struct {
		kind               uint32
		first, last, axis  int
		startsAtLowerBound bool
	}{
		{2, 0, 1, 1, true},
		{3, 1, 0, 1, false},
		{4, 2, 3, 0, false},
		{5, 3, 2, 0, true},
	} {
		room.kind = legacyUint32(tc.kind)
		room.links = [4][8]uint32{}
		for first, firstToken := range tokens {
			for last, lastToken := range tokens {
				room.links[tc.first][0] = firstToken
				room.links[tc.last][0] = lastToken
				point, cells := origin, [2]int32{6, 9}
				cross := 1 - tc.axis
				point[cross] = addX87Float32MemoryAndStore(point[cross], cellSize)
				cells[cross] -= 2
				cells[tc.axis] += lengthChange[first][last]
				if tc.startsAtLowerBound {
					point[tc.axis] = addX87Float32MemoryAndStore(point[tc.axis], nearShift[first])
				} else {
					point[tc.axis] = addX87Float32MemoryAndStore(point[tc.axis], farShift[last])
				}
				check(point, cells, first, last)
			}
		}
	}
}
