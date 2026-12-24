package legacy

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenStagedPayloadUsesItsLoadingWorld_503830(t *testing.T) {
	oldCount := mapArchive.archiveRecordCount
	oldIndex := mapgenTileState_97CB60().selectedArchiveIndex
	mapArchive.archiveRecordCount = 2
	t.Cleanup(func() {
		mapArchive.archiveRecordCount = oldCount
		mapgenTileState_97CB60().selectedArchiveIndex = oldIndex
	})

	load := func(index int32, name string) *server.Server {
		t.Helper()
		world := server.New(nil, nil, nil)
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
					mapStageWaypointInWorld_5044B0(index, types.Ptf(10, 12), allocateMapgenWaypoint, world) == nil {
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
