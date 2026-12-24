package legacy

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestGeneratedWaypointGraphAgainstGameEXE(t *testing.T) {
	// The capture ran the original mapgen entry points, including the world
	// coordinate transform, nearest search, creation, and link insert. Only the
	// allocator supplied a fixed PE32 address so links can be compared by ordinal.
	data, err := os.ReadFile("testdata/generated_waypoint_graph_original.json")
	if err != nil {
		t.Fatal(err)
	}
	type nodeState struct {
		Index, Flags uint32
		Position     [2]uint32
		Mask         byte
		Links        [][2]int
		Spare        [2]int
		Next, Prev   int
	}
	var cases []struct {
		Name, Action                         string
		Nodes, After                         []nodeState
		Position, Destination                *[2]uint32
		Source, Target, Last                 int
		Mode                                 uint32
		Kind                                 byte
		Control                              uint16
		Result, HeadAfter, LastAfter, Allocs int
		Queries, Creates                     [][2]uint32
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 25 {
		t.Fatalf("original graph cases = %d, want 25", len(cases))
	}
	point := func(bits *[2]uint32) *mapgenWaypointPoint {
		if bits == nil {
			return nil
		}
		return &mapgenWaypointPoint{x: mapgenDecorFloat(math.Float32frombits(bits[0])), y: mapgenDecorFloat(math.Float32frombits(bits[1]))}
	}
	for _, sample := range cases {
		t.Run(sample.Name, func(t *testing.T) {
			if sample.Control != 0x0e3f {
				t.Fatalf("original x87 control word = %#04x", sample.Control)
			}
			var world server.Server
			points := make([]*server.Waypoint, len(sample.Nodes)+1)
			previousServer, previousLast := GetServer, *mapgenLastWaypoint_833960
			mode := memmap.PtrUint32(mapgenWaypointStateBase, mapgenWaypointAutoLinkOffset_97CBA0)
			kind := memmap.PtrUint8(mapgenWaypointStateBase, mapgenWaypointKindOffset_97CB9C)
			previousMode, previousKind := *mode, *kind
			host := noxflags.HasGame(noxflags.GameHost)
			t.Cleanup(func() {
				GetServer = previousServer
				storeForeignPointer(unsafe.Pointer(mapgenLastWaypoint_833960), previousLast)
				*mode, *kind = previousMode, previousKind
				if host {
					noxflags.SetGame(noxflags.GameHost)
				}
				for _, waypoint := range points[1:] {
					alloc.Free(waypoint)
				}
			})
			noxflags.UnsetGame(noxflags.GameHost)
			serverAccesses := 0
			GetServer = func() Server {
				serverAccesses++
				return waypointSectionReadTestServer506260{world: &world}
			}
			*mode, *kind = sample.Mode, sample.Kind
			for i, state := range sample.Nodes {
				waypoint, _ := alloc.New(server.Waypoint{})
				*waypoint = server.Waypoint{
					Index: state.Index, Flags: state.Flags, LinkFlags: state.Mask, LinkCount: byte(len(state.Links)),
					WorldPosition: types.Ptf(math.Float32frombits(state.Position[0]), math.Float32frombits(state.Position[1])),
				}
				points[i+1] = waypoint
			}
			var tail *server.Waypoint
			for i, state := range sample.Nodes {
				waypoint := points[i+1]
				waypoint.WpPrev = tail
				if tail == nil {
					world.WPs.List = waypoint
				} else {
					tail.WpNext = waypoint
				}
				tail = waypoint
				for slot, edge := range state.Links {
					waypoint.Links[slot].Waypoint = points[edge[0]]
					waypoint.Links[slot].LinkFlags = byte(edge[1])
				}
				waypoint.Links[31].Waypoint = waypoint
				waypoint.Links[31].LinkFlags = 0xa7
			}
			storeForeignPointer(unsafe.Pointer(mapgenLastWaypoint_833960), unsafe.Pointer(points[sample.Last]))
			originalHead := world.WPs.List
			result := 0
			var returned *server.Waypoint
			switch sample.Action {
			case "find":
				returned = findMapgenWaypoint_51D1A0(point(sample.Position), nil)
			case "add":
				returned = createMapgenWaypoint_51D120(point(sample.Position), nil)
			case "ensure":
				returned = ensureMapgenWaypoint_522C80(point(sample.Position), nil)
			case "positions":
				result = bool2int(linkMapgenWaypointPositions_51D3F0(point(sample.Position), point(sample.Destination), nil))
			case "link":
				result = bool2int(appendMapgenWaypointLink_51D300(points[sample.Source], points[sample.Target], sample.Kind))
			default:
				t.Fatalf("unknown original graph action %q", sample.Action)
			}
			if world.WPs.List != originalHead && world.WPs.List != nil {
				points = append(points, world.WPs.List)
			}
			ordinal := func(waypoint *server.Waypoint) int {
				for i, known := range points {
					if waypoint == known {
						return i
					}
				}
				t.Fatalf("unknown waypoint at %p", waypoint)
				return 0
			}
			if returned != nil {
				result = ordinal(returned)
			}
			if sample.Action == "link" && sample.Target == 0 {
				// GAME.EXE stores a nil edge. Keep the existing Go guard for
				// direct callers, while checking the rest of the graph as usual.
				state := &sample.After[sample.Source-1]
				if sample.Result != 1 || !reflect.DeepEqual(state.Links, [][2]int{{0, int(sample.Kind)}}) {
					t.Fatal("original nil-target edge was not captured")
				}
				sample.Result = 0
				state.Links = sample.Nodes[sample.Source-1].Links
			}
			if result != sample.Result || ordinal(world.WPs.List) != sample.HeadAfter ||
				ordinal((*server.Waypoint)(*mapgenLastWaypoint_833960)) != sample.LastAfter {
				t.Fatalf("result/head/last = %d/%d/%d, want %d/%d/%d", result, ordinal(world.WPs.List),
					ordinal((*server.Waypoint)(*mapgenLastWaypoint_833960)), sample.Result, sample.HeadAfter, sample.LastAfter)
			}
			if len(points)-1-len(sample.Nodes) != sample.Allocs || serverAccesses != len(sample.Queries)+len(sample.Creates) ||
				len(points)-1 != len(sample.After) {
				t.Fatalf("nodes/allocations/server lookups = %d/%d/%d, want %d/%d/%d",
					len(points)-1, len(points)-1-len(sample.Nodes), serverAccesses,
					len(sample.After), sample.Allocs, len(sample.Queries)+len(sample.Creates))
			}
			for i, waypoint := range points[1:] {
				state := nodeState{
					Index: waypoint.Index, Flags: waypoint.Flags, Mask: waypoint.LinkFlags,
					Position: [2]uint32{math.Float32bits(waypoint.WorldPosition.X), math.Float32bits(waypoint.WorldPosition.Y)},
					Links:    make([][2]int, waypoint.LinkCount),
					Spare:    [2]int{ordinal(waypoint.Links[31].Waypoint), int(waypoint.Links[31].LinkFlags)},
					Next:     ordinal(waypoint.WpNext), Prev: ordinal(waypoint.WpPrev),
				}
				for slot, edge := range waypoint.Links[:waypoint.LinkCount] {
					state.Links[slot] = [2]int{ordinal(edge.Waypoint), int(edge.LinkFlags)}
				}
				if want := sample.After[i]; !reflect.DeepEqual(state, want) {
					t.Fatalf("waypoint %d = %+v, want %+v", i+1, state, want)
				}
			}
		})
	}
}
