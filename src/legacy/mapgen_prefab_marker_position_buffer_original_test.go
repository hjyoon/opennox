package legacy

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

type mapgenPrefabPositionObject struct {
	Extent                               uint32
	State                                string
	World, Position, Shifted, WorldAfter [2]uint32
	Grid                                 [2]int32
	Ready                                bool
}

type mapgenPrefabPositionSample struct {
	Name           string
	West, Capacity [2]int32
	Dimensions     [2]uint32
	Objects        []mapgenPrefabPositionObject
	Accepted       bool
	Maximum        int32
	Exits          [4][4]int32
}

func TestMapgenPrefabMarkerPositionBufferAgainstGameEXE(t *testing.T) {
	// The original analyzer reuses the output pair passed to 00503EC0 for
	// every object. The positioning routine can fail without writing it.
	data, err := os.ReadFile("testdata/mapgen_prefab_marker_position_buffer_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []mapgenPrefabPositionSample
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	if len(samples) != 11 {
		t.Fatalf("original analyses=%d, want 11", len(samples))
	}
	InitBlobData()
	for _, sample := range samples {
		t.Run(sample.Name, func(t *testing.T) { testMapgenPrefabPositionBuffer(t, sample) })
	}
	t.Run("first-position-unavailable-uses-zero", func(t *testing.T) {
		// The original's first output pair has no preceding coordinates.
		world := [2]uint32{0x45042000, 0x4530A000}
		testMapgenPrefabPositionBuffer(t, mapgenPrefabPositionSample{
			West: samples[0].West, Capacity: samples[0].Capacity, Dimensions: samples[0].Dimensions,
			Objects: []mapgenPrefabPositionObject{{
				Extent: 101, State: "placed", World: world, WorldAfter: world,
				Shifted: [2]uint32{0xBF800000, 0xBF800000},
			}},
			Accepted: true, Maximum: 1, Exits: [4][4]int32{{0, 0, 1, 1}},
		})
	})
}

func testMapgenPrefabPositionBuffer(t *testing.T, sample mapgenPrefabPositionSample) {
	t.Helper()
	savedArchive, savedStaging := mapArchive, mapStaging
	corners := stagedMapBounds_75ADA0()
	savedCorners := *corners
	t.Cleanup(func() {
		mapArchive, mapStaging = savedArchive, savedStaging
		*corners = savedCorners
	})
	corners.West.X, corners.West.Y = sample.West[0], sample.West[1]

	archive := mapgenArchiveRecord{}
	copy(archive.name[:], "archive")
	binary.LittleEndian.PutUint32(archive.widthBits[:], sample.Dimensions[0])
	binary.LittleEndian.PutUint32(archive.heightBits[:], sample.Dimensions[1])
	mapArchive = &mapArchiveState{archiveRecords: unsafe.Pointer(&archive), archiveRecordCount: 1}
	mapStaging = &mapStagingState{}
	units := make([]server.Object, len(sample.Objects))
	for i, object := range sample.Objects {
		units[i].Extent = object.Extent
		units[i].WorldPosition = types.Pointf{
			X: math.Float32frombits(object.World[0]), Y: math.Float32frombits(object.World[1]),
		}
		if i+1 < len(units) {
			units[i].ObjNext = &units[i+1]
		}
	}
	if len(units) != 0 {
		mapStaging.objectHead = &mapStagedObject{object: &units[0]}
	}

	theme := [mapgenThemeWordCount]legacyUint32{3: legacyUint32(sample.Capacity[0]), 4: legacyUint32(sample.Capacity[1])}
	prefab := mapgenThemePrefabRecord{areaIndex: 123}
	copy(prefab.name[:], "archive")
	deps := mapgenPrefabRuntimeDeps5262F0(unsafe.Pointer(&theme), unsafe.Pointer(&prefab))
	deps.load = func(index int32) {
		selectMapgenArchiveRecordWithLoader_502D70(index, func(index int32) int32 {
			mapStaging.loadedArchiveIndex = uint32(index)
			return 1
		})
	}
	for direction, id := range [4]uint32{101, 202, 303, 404} {
		deps.markerID[direction] = func() uint32 { return id }
	}
	position, round := deps.position, deps.round
	visits := 0
	deps.position = func(unit *server.Object, out *mapgenWorldPoint) bool {
		if visits >= len(units) || unit != &units[visits] {
			t.Fatalf("unexpected staged object at visit %d", visits)
		}
		target := sample.Objects[visits]
		mapStaging.loadedArchiveIndex, mapArchive.selectedArchiveIndex, mapStaging.placementFlag = 0, 0, 0
		switch target.State {
		case "ready":
		case "mismatched":
			mapStaging.loadedArchiveIndex = 1
		case "invalid":
			mapStaging.loadedArchiveIndex, mapArchive.selectedArchiveIndex = math.MaxUint32, math.MaxUint32
		case "placed":
			mapStaging.placementFlag = 1
		case "other-flag":
			mapStaging.placementFlag = 2
		default:
			t.Fatalf("unknown archive state %q", target.State)
		}
		ready := position(unit, out)
		if got := [2]uint32{math.Float32bits(out.x), math.Float32bits(out.y)}; ready != target.Ready || got != target.Position {
			t.Errorf("object %d ready=%t position=%08x, want %t and %08x", visits, ready, got, target.Ready, target.Position)
		}
		return ready
	}
	deps.round = func(point mapgenWorldPoint) mapgenPrefabIntPoint5262F0 {
		target := sample.Objects[visits]
		if got := [2]uint32{math.Float32bits(point.x), math.Float32bits(point.y)}; got != target.Shifted {
			t.Errorf("object %d shifted=%08x, want %08x", visits, got, target.Shifted)
		}
		grid := round(point)
		if got := [2]int32{grid.x, grid.y}; got != target.Grid {
			t.Errorf("object %d grid=%v, want %v", visits, got, target.Grid)
		}
		visits++
		return grid
	}
	if passed := mapgenAnalyzePrefabWithDeps5262F0(deps); passed != sample.Accepted || visits != len(units) {
		t.Errorf("accepted=%t, processed=%d, want %t and %d", passed, visits, sample.Accepted, len(units))
	}
	if got := [2]uint32{math.Float32bits(prefab.width), math.Float32bits(prefab.height)}; got != sample.Dimensions ||
		prefab.areaIndex != 0 || int32(prefab.maxMarkerCount) != sample.Maximum {
		t.Errorf("prefab index=%d dimensions=%08x maximum=%d, want 0, %08x, %d",
			prefab.areaIndex, got, prefab.maxMarkerCount, sample.Dimensions, sample.Maximum)
	}
	for direction, exit := range prefab.markers {
		if got := [4]int32{exit.x, exit.y, exit.count, exit.present}; got != sample.Exits[direction] {
			t.Errorf("direction %d exit=%v, want %v", direction, got, sample.Exits[direction])
		}
	}
	for i := range units {
		position := units[i].WorldPosition
		world := [2]uint32{math.Float32bits(position.X), math.Float32bits(position.Y)}
		if world != sample.Objects[i].WorldAfter {
			t.Errorf("object %d world=%08x, want %08x", i, world, sample.Objects[i].WorldAfter)
		}
	}
}
