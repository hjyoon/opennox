package legacy

import (
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/server"
)

func TestMapgenPrefabMarkersUseTheirWorldsObjectTypes(t *testing.T) {
	markers := [4]string{"ExitNorthMarker", "ExitSouthMarker", "ExitEastMarker", "ExitWestMarker"}
	readTypes := func(world *server.Server, names []string) {
		t.Helper()
		for _, name := range names {
			if err := world.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
				t.Fatal(err)
			}
		}
	}
	newWorld := func(names []string) *server.Server {
		t.Helper()
		world := server.New(nil, nil, strman.New())
		world.FreeObjectTypes()
		t.Cleanup(func() {
			world.FreeObjectTypes()
			world.Close()
		})
		readTypes(world, names)
		return world
	}
	first := newWorld(append(slices.Clone(markers[:]), "Furniture"))
	second := newWorld(append([]string{"Furniture"}, markers[:]...))
	oldServer := GetServer
	GetServer = func() Server { return waypointSectionReadTestServer506260{world: second} }
	t.Cleanup(func() { GetServer = oldServer })
	rawMarkers := mapgenPrefabExitMarkerWords(nil)
	for i, marker := range rawMarkers {
		old := *marker
		*marker = 91 + uint32(i)
		t.Cleanup(func() { *marker = old })
	}
	mapgenInitializePrefabExitTypes(first)
	mapgenInitializePrefabExitTypes(second)
	for _, world := range []*server.Server{first, second} {
		deps := mapgenPrefabRuntimeDeps5262F0(world)
		for side, name := range markers {
			if got, want := deps.markerID[side](), uint32(world.Types.IndByID(name)); got != want {
				t.Errorf("prefab analysis read %s as %d, want %d", name, got, want)
			}
		}
	}
	marker := &server.Object{TypeInd: uint16(first.Types.IndByID(markers[0]))}
	furniture := &server.Object{TypeInd: uint16(first.Types.IndByID("Furniture"))}
	marker.ObjNext = furniture
	prefab := &mapgenThemePrefabRecord{placed: 1}
	theme := &mapgenPrefabTheme{prefabHead: registerMapgenPointer(unsafe.Pointer(prefab))}
	t.Cleanup(func() { forgetMapgenPointer(unsafe.Pointer(prefab)) })
	var removed []uint16
	mapgenFinalizePrefabs526830(theme, first, mapgenPrefabFinalization{
		selectArchive: func(int32) int32 { return 1 },
		firstObject:   func() *server.Object { return marker },
		nextObject:    nextMapgenStagedObject_5049C0,
		removeObject:  func(object *server.Object) bool { removed = append(removed, object.TypeInd); return true },
		applyChoices:  func(uintptr) {},
	})
	if !slices.Equal(removed, []uint16{marker.TypeInd}) {
		t.Errorf("prefab finalization removed types %v, want north marker type %d", removed, marker.TypeInd)
	}
	first.FreeObjectTypes()
	readTypes(first, append([]string{"OtherFurniture", "Furniture"}, markers[:]...))
	mapgenInitializePrefabExitTypes(first)
	if got, want := mapgenPrefabRuntimeDeps5262F0(first).markerID[0](), uint32(first.Types.IndByID(markers[0])); got != want {
		t.Errorf("north marker after object definitions reloaded = %d, want %d", got, want)
	}
	if got := mapgenPrefabRuntimeDeps5262F0(second).markerID[0](); got != uint32(second.Types.IndByID(markers[0])) {
		t.Error("reloading the first world's types changed the second world's marker cache")
	}
	for i, marker := range rawMarkers {
		if *marker != 91+uint32(i) {
			t.Error("a world overwrote a legacy marker word")
		}
	}
}
