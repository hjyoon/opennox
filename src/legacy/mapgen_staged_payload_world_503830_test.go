package legacy

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenPlacementPreservesTheLegacyWallOrigin(t *testing.T) {
	world := server.New(nil, nil, nil)
	t.Cleanup(world.Close)
	world.MapgenWorkspace.Archive = []server.MapgenArchiveEntry{{
		WidthBits: math.Float32bits(46), HeightBits: math.Float32bits(92),
	}}
	stage := &world.MapgenStaging
	stage.Loaded, stage.Selected = true, true
	stage.SourceWallOrigin, stage.HasSourceOrigin = ntype.MapWallGridOrigin{Column: 20, Row: 30}, true
	previousServer, previousOrigin := GetServer, *stagedMapWallOrigin_75AD90()
	t.Cleanup(func() {
		GetServer = previousServer
		*stagedMapWallOrigin_75AD90() = previousOrigin
	})
	GetServer = nil
	callerOrigin := stagedMapWallOriginPE32{grid: [2]uint32{77, 88}, world: [2]float32{1771, 2024}}
	*stagedMapWallOrigin_75AD90() = callerOrigin

	if !placeMapgenArea_503B30(100, 200, world) || stage.PlacementFlag != 1 || world.MapgenWorkspace.Script.PlacementOrdinal != 1 {
		t.Fatal("the world's prefab was not placed")
	}
	if got := *stagedMapWallOrigin_75AD90(); got != callerOrigin {
		t.Fatalf("legacy placement origin = %+v, want %+v", got, callerOrigin)
	}
}

func TestMapgenStagedPayloadUsesItsLoadingWorld_503830(t *testing.T) {
	oldIndex := mapgenTileState_97CB60().selectedArchiveIndex
	t.Cleanup(func() {
		mapgenTileState_97CB60().selectedArchiveIndex = oldIndex
	})

	load := func(index int32, name string) *server.Server {
		t.Helper()
		world := server.New(nil, nil, nil)
		world.MapgenWorkspace.Archive = make([]server.MapgenArchiveEntry, 2)
		t.Cleanup(func() {
			FreeMapStagingInWorld_503F40(world)
			world.Close()
		})
		if !world.Objs.Init(1) {
			t.Fatal("cannot initialize object allocator")
		}
		ops := mapgenAreaLoadOps503830{
			freeStaging: func() { FreeMapStagingInWorld_503F40(world) },
			open:        func() bool { return true },
			seek:        func(int32) bool { return true },
			read: func() bool {
				object := world.Objs.NewObject(&server.ObjectType{})
				if object == nil || mapObjectListAddInWorld_5048A0(object, world) == nil ||
					mapStageWallInWorld_504290(2, 3, world) == nil ||
					mapStageWaypointInWorld_5044B0(index, types.Ptf(10, 12), allocateMapgenWaypoint_579E70, world) == nil {
					t.Fatal("cannot stage payload")
				}
				world.MapgenStaging.ScriptPayload = []byte(name)
				world.MapgenStaging.ScriptSize = uint32(len(name))
				return true
			},
			close: func() {},
		}
		if loadMapgenAreaRecordWithOpsInWorld_503830(index, ops, world) != 1 {
			t.Fatal("the world's prefab was rejected")
		}
		return world
	}

	first, second := load(0, "first-script"), load(1, "second-script")
	if !mapgenStagedArchiveReadyInWorld(first) || !mapgenStagedArchiveReadyInWorld(second) ||
		selectedMapgenArchiveIndex(first) != 0 || selectedMapgenArchiveIndex(second) != 1 ||
		mapgenTileState_97CB60().selectedArchiveIndex != oldIndex {
		t.Fatal("prefab selection and readiness should belong to the loading world")
	}
	if firstMapgenStagedObjectInWorld(first) == firstMapgenStagedObjectInWorld(second) ||
		mapStagedWallAtInWorld_5042F0(2, 3, first) == mapStagedWallAtInWorld_5042F0(2, 3, second) {
		t.Fatal("staged objects or wall coordinates crossed worlds")
	}
	activeScript := filepath.Join(t.TempDir(), "active.obj")
	for _, world := range []*server.Server{second, first} {
		if err := restorePrefabScriptForPlacement(&world.MapgenStaging, activeScript); err != nil {
			t.Fatal(err)
		}
		contents, err := os.ReadFile(activeScript)
		if err != nil || !bytes.Equal(contents, world.MapgenStaging.ScriptPayload) {
			t.Fatalf("active script = %q, error = %v", contents, err)
		}
	}
	FreeMapStagingInWorld_503F40(first)
	if first.Objs.Alive != 0 || second.Objs.Alive != 1 ||
		first.MapgenStaging.Walls != nil || first.MapgenStaging.Waypoints != nil ||
		first.MapgenStaging.Loaded || mapgenStagedArchiveReadyInWorld(first) ||
		second.MapgenStaging.Walls == nil || second.MapgenStaging.Waypoints == nil ||
		!mapgenStagedArchiveReadyInWorld(second) {
		t.Fatal("clearing the first map touched the second world's staged payload")
	}
}
