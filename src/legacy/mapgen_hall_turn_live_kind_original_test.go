package legacy

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

type mapgenHallTurnSample struct {
	Name   string
	Parent struct {
		Kind          uint32
		Cells         [2]int32
		Point, Extent [2]uint32
	}
	Seed, FinalSeed        uint32
	Edits, AllocationKinds []uint32
	Result                 int32
	Listed                 []int
	AfterParent            mapgenExpansionRoomSnapshot
	Rooms                  []mapgenExpansionRoomSnapshot
}

func TestMapgenHallTurnLiveKindAgainstGameEXE(t *testing.T) {
	// The original reads the parent kind to choose each hall to allocate,
	// again to position the returned hall, and again to select its back link.
	data, err := os.ReadFile("testdata/mapgen_hall_turn_live_kind_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []mapgenHallTurnSample
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 12 {
		t.Fatalf("original turn sequences=%d, want 12", len(samples))
	}
	InitBlobData()
	if !noxflags.HasEngine(noxflags.EngineNoRendering) {
		noxflags.SetEngine(noxflags.EngineNoRendering)
		t.Cleanup(func() { noxflags.UnsetEngine(noxflags.EngineNoRendering) })
	}
	for _, sample := range samples {
		t.Run(sample.Name, func(t *testing.T) { testMapgenHallTurnLiveKind(t, sample) })
	}
}

func testMapgenHallTurnLiveKind(t *testing.T, sample mapgenHallTurnSample) {
	t.Helper()
	isolateMapgenHallExpansionTest(t, mapgenThemeAlgorithm{
		midHallLength:  6,
		midHallWidth:   3,
		hallLimit:      1,
		hallBranchRate: 100,
		midRoomSize:    6,
		radius:         4096,
		recursionLimit: 2,
	}, sample.Seed)
	var parent mapgenRankedRoom
	parent.kind = legacyUint32(sample.Parent.Kind)
	for axis := range sample.Parent.Cells {
		parent.cellDimensions[axis] = mapgenDimension(sample.Parent.Cells[axis])
		parent.position[axis] = legacyUint32(sample.Parent.Point[axis])
		parent.dimensions[axis] = legacyUint32(sample.Parent.Extent[axis])
	}

	rooms := make([]mapgenRankedRoom, len(sample.Edits))
	ids := map[unsafe.Pointer]int{unsafe.Pointer(&parent): -1}
	t.Cleanup(func() { forgetMapgenPointer(unsafe.Pointer(&parent)) })
	for i := range rooms {
		raw := unsafe.Pointer(&rooms[i])
		ids[raw] = i + 1
		t.Cleanup(func() { forgetMapgenPointer(raw) })
	}
	var allocations []uint32
	game4SupportAllocationService = func(count, size uintptr) unsafe.Pointer {
		i := len(allocations)
		if count != 1 || size != mapgenRoomRecordSize || i >= len(rooms) {
			t.Fatalf("allocation %d requested count=%d size=%d", i, count, size)
		}
		if kind := sample.Edits[i]; kind != 0 {
			parent.kind = legacyUint32(kind)
		}
		allocations = append(allocations, uint32(parent.kind))
		return unsafe.Pointer(&rooms[i])
	}
	game4SupportReleaseService = func(raw unsafe.Pointer) {
		t.Errorf("original retained all rooms, released room %d", ids[raw])
	}

	result := mapgenExpandHall((*mapgenDecorByte)(unsafe.Pointer(&parent)), 0, 0, 3, nil)
	var listed []int
	for room := mapgenRooms.head; room != nil; room = mapgenNextListedRoom(room, mapgenResolveListedRoom) {
		listed = append(listed, ids[unsafe.Pointer(room)])
	}
	if int32(result) != sample.Result || !slices.Equal(listed, sample.Listed) || !slices.Equal(allocations, sample.AllocationKinds) {
		t.Errorf("result=%d list=%v parent kinds at allocation=%v, want %d, %v, %v",
			result, listed, allocations, sample.Result, sample.Listed, sample.AllocationKinds)
	}
	legacyCRTRand.Lock()
	state := legacyCRTRand.state
	legacyCRTRand.Unlock()
	if state != sample.FinalSeed {
		t.Errorf("final random state=%08x, want %08x", state, sample.FinalSeed)
	}

	checkMapgenExpansionRoom(t, &parent, sample.AfterParent, ids)
	for i := range rooms {
		checkMapgenExpansionRoom(t, &rooms[i], sample.Rooms[i], ids)
	}
}
