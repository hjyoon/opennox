package legacy

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type mapgenPlaceOriginalCall struct {
	Call   string
	Values []int64
}

type mapgenPlaceOriginalState struct {
	Placed, Ordinal, ScriptCount, MergeStarted, Extent, Selected, ScriptSize uint32
	WallOrigin                                                               [4]uint32
	WaypointFlags, WaypointOriginalIndex, ObjectScriptID                     [2]uint32
}

type mapgenPlaceOriginalCase struct {
	Name, Fail, Switch           string
	Loaded, Selected             int32
	Placed, Script, MergeStarted uint32
	Reload, Pending, NilInput    bool
	ReloadSelected               uint32
	ScriptAfterRead              *uint32
	Result                       bool
	Calls                        []mapgenPlaceOriginalCall
	After                        mapgenPlaceOriginalState
}

func TestMapgenPlacePipelineAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00503B30 ran with controlled map publishers, pending lists
	// and script I/O. The original 004D3D90 still transformed each point.
	data, err := os.ReadFile("testdata/mapgen_place_pipeline_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []mapgenPlaceOriginalCase
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	var originalCalls, comparedCalls int
	for _, tc := range cases {
		originalCalls += len(tc.Calls)
		t.Run(tc.Name, func(t *testing.T) {
			// Go reads the list links and wall header directly.
			want := slices.DeleteFunc(slices.Clone(tc.Calls), func(call mapgenPlaceOriginalCall) bool {
				return call.Call == "next-waypoint" || call.Call == "next-object" || call.Call == "wall-origin"
			})
			comparedCalls += len(want)
			calls, after, result := runMapgenPlaceOriginalCase(t, tc)
			if result != tc.Result {
				t.Errorf("placement returned %t, want %t", result, tc.Result)
			}
			if after != tc.After {
				t.Errorf("state = %+v, want %+v", after, tc.After)
			}
			for i := range min(len(calls), len(want)) {
				if calls[i].Call != want[i].Call || !slices.Equal(calls[i].Values, want[i].Values) {
					t.Errorf("call %d = %+v, want %+v", i, calls[i], want[i])
				}
			}
			if len(calls) != len(want) {
				t.Errorf("placement calls = %v, want %v", calls, want)
			}
		})
	}
	if len(cases) != 19 || originalCalls != 332 || comparedCalls != 247 {
		t.Fatalf("capture coverage = %d cases, %d native calls, %d compared calls", len(cases), originalCalls, comparedCalls)
	}
}

func runMapgenPlaceOriginalCase(t *testing.T, tc mapgenPlaceOriginalCase) ([]mapgenPlaceOriginalCall, mapgenPlaceOriginalState, bool) {
	t.Helper()
	InitBlobData()

	var records [2]mapgenArchiveRecord
	for i, dimensions := range [2][2]float32{{400.75, 249.125}, {810.5, 730.125}} {
		binary.LittleEndian.PutUint32(records[i].widthBits[:], math.Float32bits(dimensions[0]))
		binary.LittleEndian.PutUint32(records[i].heightBits[:], math.Float32bits(dimensions[1]))
	}
	priorArchive, priorStaging, priorServer := mapArchive, mapStaging, GetServer
	selection := &mapgenTileState_97CB60().selectedArchiveIndex
	priorSelection := *selection
	t.Cleanup(func() {
		mapArchive, mapStaging, GetServer = priorArchive, priorStaging, priorServer
		*selection = priorSelection
	})
	mapArchive = &mapArchiveState{
		archiveRecords: &records[0], archiveRecordCount: uint32(len(records)),
		compiledScriptSize_75AE30: tc.Script,
	}
	*selection = uint32(tc.Selected)
	mapStaging = &mapStagingState{loadedArchiveIndex: uint32(tc.Loaded), placementFlag: tc.Placed}
	world := new(server.Server)
	GetServer = func() Server { return &mapgenWallTestServer{srv: world} }
	waypoints := [2]server.Waypoint{{Flags: 2, OriginalIndex: 17}, {Flags: 4, OriginalIndex: 18}}
	objects := [2]server.Object{{ScriptIDVal: 80}, {ScriptIDVal: 81}}
	if tc.Pending {
		waypoints[0].WpNext, objects[0].ObjNext = &waypoints[1], &objects[1]
		world.WPs.Pending, world.Objs.Pending = &waypoints[0], &objects[0]
	}

	ordinal := &legacyWords.mapgenPlacementOrdinal_97CB44
	extent := memmap.PtrUint32(mapgenTileStateBase, 0x97CB94-mapgenTileStateBase)
	originalOrdinal, originalExtent := *ordinal, *extent
	origin, corners := stagedMapWallOrigin_75AD90(), stagedMapBounds_75ADA0()
	originalOrigin, originalCorners := *origin, *corners
	t.Cleanup(func() {
		*ordinal, *extent = originalOrdinal, originalExtent
		*origin, *corners = originalOrigin, originalCorners
	})
	*ordinal, *extent = 7, 123
	*origin = stagedMapWallOriginPE32{}
	*corners = ntype.MapRegionCorners{
		North: ntype.Point32{X: 2300, Y: 2311}, West: ntype.Point32{X: 179, Y: 323},
		East: ntype.Point32{X: 912, Y: 145}, South: ntype.Point32{X: 601, Y: 449},
	}
	setWord := func(word *uint32, value uint32) {
		prior := *word
		t.Cleanup(func() { *word = prior })
		*word = value
	}
	setWord(memmap.PtrUint32(0x5D4594, mapWallOriginXOffset_689020), 41)
	setWord(memmap.PtrUint32(0x5D4594, mapWallOriginYOffset_689024), 62)
	scriptCount := memmap.PtrUint32(0x973F18, mapgenPlacedScriptCountOffset_97CB40)
	mergeStarted := memmap.PtrUint32(0x5D4594, mapgenScriptMergeStartedOffset_75ADF0)
	setWord(scriptCount, 15)
	setWord(mergeStarted, tc.MergeStarted)

	var calls []mapgenPlaceOriginalCall
	record := func(kind string, values ...int64) {
		calls = append(calls, mapgenPlaceOriginalCall{kind, values})
	}
	place := func(kind string) func([2]int32) bool {
		return func(delta [2]int32) bool {
			record(kind, int64(delta[0]), int64(delta[1]))
			return tc.Fail != kind
		}
	}

	deps := mapgenPlaceRuntimeDeps503B30(nil)
	transformCount := 0
	deps.fixCoords = func(point mapgenWorldPoint) (mapgenWorldPoint, bool) {
		if tc.NilInput {
			record("fix-world")
			return mapgenWorldPoint{}, false
		}
		record("fix-world", int64(math.Float32bits(point.x)), int64(math.Float32bits(point.y)))
		fixed, ok := fixMapgenPlaceCoords503B30(point)
		transformCount++
		if (transformCount == 2 && tc.Switch == "east") || (transformCount == 3 && tc.Switch == "north") {
			*selection = 1
		}
		return fixed, ok
	}
	deps.loadSelected = func() bool {
		record("load", int64(int32(*selection)))
		if tc.Reload {
			*selection = tc.ReloadSelected
			mapStaging.loadedArchiveIndex, mapStaging.placementFlag = tc.ReloadSelected, 0
		}
		return tc.Reload
	}
	deps.placeTiles, deps.placeWalls = place("floor"), place("walls")
	deps.placeWaypoints, deps.placeObjects, deps.placeGroups = place("waypoints"), place("objects"), place("groups")
	deps.prepareWaypoints = func() { record("prepare-waypoints") }
	markWaypoints, clearWaypoints, clearObjects := deps.markPendingWaypoints, deps.clearWaypointTempIDs, deps.clearObjectScriptIDs
	deps.markPendingWaypoints = func() {
		record("waypoint-head")
		markWaypoints()
	}
	deps.fixupPendingObjects = func(bounds ntype.MapRegionBounds) {
		record("object-fixup", int64(bounds.Min.X), int64(bounds.Min.Y), int64(int32(*extent)))
		*extent += 7
	}
	deps.clearWaypointTempIDs = func() {
		record("waypoint-head")
		clearWaypoints()
	}
	deps.clearObjectScriptIDs = func() {
		record("object-head")
		clearObjects()
	}
	deps.finalizeWaypoints = func() { record("publish-waypoints") }
	deps.finalizePendingObjects = func() { record("publish-objects") }
	markPlaced := deps.markPlaced
	deps.markPlaced = func() {
		if tc.ScriptAfterRead != nil {
			mapArchive.compiledScriptSize_75AE30 = *tc.ScriptAfterRead
		}
		markPlaced()
	}
	deps.finishScriptPayload = func(delta [2]int32) {
		mapgenFinishScriptPayload503B30(delta, mapgenOriginalScriptOps(t, record))
	}

	ok := mapgenPlaceWithDeps503B30(mapgenWorldPoint{x: 172.375, y: -125.625}, deps)
	return calls, mapgenPlaceOriginalState{
		Placed: mapStaging.placementFlag, Ordinal: uint32(*ordinal), ScriptCount: *scriptCount, MergeStarted: *mergeStarted,
		Extent: *extent, Selected: *selection, ScriptSize: mapArchive.compiledScriptSize_75AE30,
		WallOrigin:            [4]uint32{origin.grid[0], origin.grid[1], math.Float32bits(origin.world[0]), math.Float32bits(origin.world[1])},
		WaypointFlags:         [2]uint32{waypoints[0].Flags, waypoints[1].Flags},
		WaypointOriginalIndex: [2]uint32{waypoints[0].OriginalIndex, waypoints[1].OriginalIndex},
		ObjectScriptID:        [2]uint32{uint32(objects[0].ScriptIDVal), uint32(objects[1].ScriptIDVal)},
	}, ok
}

func mapgenOriginalScriptOps(t *testing.T, record func(string, ...int64)) mapgenPlaceScriptOps503B30 {
	t.Helper()
	paths := []struct {
		name   string
		offset uintptr
	}{
		{"current", mapgenCurrentScriptPathOffset_97B740},
		{"previous", mapgenPreviousScriptPathOffset_97CBC0},
		{"merged", mapgenMergedScriptPathOffset_97D3C0},
	}
	for _, path := range paths {
		slot := memmap.Slice(0x973F18, path.offset)[:len(path.name)+1]
		before := slices.Clone(slot)
		t.Cleanup(func() { copy(slot, before) })
		copy(slot, path.name+"\x00")
	}
	pathID := func(name string) int64 {
		for i, path := range paths {
			if path.name == name {
				return int64(i + 1)
			}
		}
		t.Fatalf("unexpected script file role %q", name)
		return 0
	}
	return mapgenPlaceScriptOps503B30{
		qualify: func(ordinal, x, y int32) { record("qualify", int64(ordinal), int64(x), int64(y)) },
		rewrite: func(current string, delta [2]int32) bool {
			record("rewrite-script", pathID(current), int64(delta[0]), int64(delta[1]))
			return false
		},
		remove: func(previous string) error {
			record("remove", pathID(previous))
			return nil
		},
		rename: func(from, to string) error {
			record("rename", pathID(from), pathID(to))
			return nil
		},
		merge: func(previous, current, merged *byte) int {
			record("merge", pathID(alloc.GoString(previous)), pathID(alloc.GoString(current)), pathID(alloc.GoString(merged)))
			return 0
		},
	}
}
