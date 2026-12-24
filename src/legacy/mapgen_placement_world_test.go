package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

type mapgenPlacementTestHost struct {
	waypointSectionReadTestServer506260
}

func (h mapgenPlacementTestHost) CreateObjectAt(object, _ server.Obj, _ types.Pointf) {
	h.world.Objs.Pending = server.ToObject(object)
}

func TestMapgenWaypointPlacementKeepsLinksInTheirWorld(t *testing.T) {
	oldServer, oldFlags := GetServer, noxflags.GetGame()
	oldLast := *mapgenLastWaypoint_833960
	state := mapgenTileState_97CB60()
	oldMode, oldKind := state.waypointAutoLink, state.waypointKind
	noxflags.UnsetGame(noxflags.GameHost)
	state.waypointAutoLink, state.waypointKind = 1, 2
	ClearLastGeneratedWaypoint_51D0E0()
	t.Cleanup(func() {
		GetServer = oldServer
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		state.waypointAutoLink, state.waypointKind = oldMode, oldKind
		storeForeignPointer(unsafe.Pointer(mapgenLastWaypoint_833960), oldLast)
	})
	first, second := new(server.Server), new(server.Server)
	GetServer = func() Server { return waypointSectionReadTestServer506260{world: second} }
	for i, world := range []*server.Server{first, second} {
		t.Cleanup(world.DeleteMapWaypoints_579DD0)
		resetMapgenPlacementInWorld(world)
		setMapgenWaypointAutoLink(1, world)
		setMapgenWaypointKind(byte(i+2), world)
	}
	place := func(world *server.Server, x float32) *server.Waypoint {
		t.Helper()
		waypoint := createMapgenWaypoint_51D120(&mapgenWaypointPoint{x: mapgenDecorFloat(x)}, world)
		if waypoint == nil {
			t.Fatal("could not place a generated waypoint")
		}
		return waypoint
	}
	a, b := place(first, 0), place(second, 23)
	c, d := place(first, 46), place(second, 69)
	for i, pair := range [][2]*server.Waypoint{{a, c}, {c, a}, {b, d}, {d, b}} {
		from, to := pair[0], pair[1]
		if from.LinkCount != 1 || from.Links[0].Waypoint != to || from.Links[0].LinkFlags != byte(i/2+2) {
			t.Errorf("waypoint %p links to %p with %d links, want one link to %p", from, from.Links[0].Waypoint, from.LinkCount, to)
		}
	}
	if first.WPs.First() != c || second.WPs.First() != d || *mapgenLastWaypoint_833960 != nil {
		t.Fatal("the generated points were published outside their world")
	}
	first.DeleteMapWaypoints_579DD0()
	if first.WPs.First() != nil || lastMapgenWaypoint(first) != nil || lastMapgenWaypoint(second) != d {
		t.Fatal("clearing one world changed the other world's last waypoint")
	}
}

func TestMapgenPendingObjectExtentsAdvanceOnlyTheirWorld(t *testing.T) {
	state := mapgenTileState_97CB60()
	oldExtent, oldSelected := state.nextObjectExtent, state.selectedObjectType
	oldHost := MapgenHostForWorld
	state.nextObjectExtent = 1
	state.selectedObjectType = 57
	MapgenHostForWorld = func(world *server.Server) Server {
		return mapgenPlacementTestHost{waypointSectionReadTestServer506260{world: world}}
	}
	t.Cleanup(func() {
		state.nextObjectExtent, state.selectedObjectType = oldExtent, oldSelected
		MapgenHostForWorld = oldHost
	})
	newWorld := func(names ...string) (*server.Server, uint16) {
		t.Helper()
		world := server.New(nil, nil, strman.New())
		resetMapgenPlacementInWorld(world)
		world.FreeObjectTypes()
		t.Cleanup(func() {
			world.Objs.Pending = nil
			world.FreeObjectTypes()
			world.Close()
		})
		for _, name := range names {
			if err := world.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
				t.Fatal(err)
			}
		}
		definition := world.Types.ByID(names[len(names)-1])
		definition.Xfer = Get_nox_xxx_XFerDoor_4F4CB0()
		if !world.Objs.Init(1) {
			t.Fatal("could not initialize object pool")
		}
		return world, uint16(definition.Ind())
	}
	first, firstType := newWorld("FirstProp")
	second, secondType := newWorld("OtherProp", "SecondProp")
	selectMapgenObjectType("FirstProp", first)
	selectMapgenObjectType("SecondProp", second)
	for _, item := range []struct {
		world     *server.Server
		typeIndex uint16
	}{{first, firstType}, {second, secondType}} {
		obj := spawnMapgenObject(&mapgenWorldPoint{}, item.world)
		if obj == nil || obj.TypeInd != item.typeIndex || obj.Extent != 1 || item.world.Objs.First() != obj {
			t.Fatal("spawn used another world's type, object number, or publication list")
		}
	}
	fixup := func(world *server.Server, typeIndex uint16, original uint32) uint32 {
		t.Helper()
		unit := &server.Object{TypeInd: typeIndex, Extent: original}
		world.Objs.Pending = unit
		mapgenPlaceRuntimeDeps503B30(world).fixupPendingObjects(ntype.MapRegionBounds{})
		if uint32(unit.ScriptIDVal) != original {
			t.Fatalf("object script ID = %d, want original extent %d", unit.ScriptIDVal, original)
		}
		return unit.Extent
	}
	got := [4]uint32{fixup(first, firstType, 20), fixup(second, secondType, 10), fixup(first, firstType, 21), fixup(second, secondType, 11)}
	if want := [4]uint32{2, 2, 3, 3}; got != want {
		t.Errorf("interleaved object extents = %v, want %v", got, want)
	}
	if state.nextObjectExtent != 1 || state.selectedObjectType != 57 {
		t.Fatal("world placement changed the legacy object counter or selection")
	}
}
