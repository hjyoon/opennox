package legacy

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"slices"
	"testing"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestRoomWaypointPassesAgainstGameEXE(t *testing.T) {
	// The capture ran 00522D30 and 00522F40 with the original geometry and
	// waypoint functions. The captures change a live count or DEBUG during
	// a link to check which reads govern the remainder of the pass.
	data, err := os.ReadFile("testdata/room_waypoint_passes_original.json")
	if err != nil {
		t.Fatal(err)
	}
	type waypointState struct {
		ID, Flags  uint32
		Position   [2]uint32
		Next, Prev int
		Edges      [][2]int
	}
	type graphState struct {
		RoomPoints [][][2]uint32
		Waypoints  []waypointState
		Head, Last int
		Kind       byte
	}
	var cases []struct {
		Name    string
		Mode    uint32
		Control uint16
		Rooms   []struct {
			Kind       uint32
			Bounds     [4]uint32
			Dimensions [2]uint32
			Sides      [4][]int
			Points     [][2]uint32
		}
		Seeds                                                [][2]uint32
		LineState, PointState                                *graphState
		ReduceNeighborCount, ReducePointCount, ReturnedTheme bool
		LineDebugAfterFirstLink, PointDebugAfterFirstLink    *uint32
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 14 {
		t.Fatalf("original room waypoint cases = %d, want 14", len(cases))
	}
	InitBlobData()
	point := func(bits [2]uint32) mapgenWaypointPoint {
		return mapgenWaypointPoint{x: mapgenRoomFloat(legacyUint32(bits[0])), y: mapgenRoomFloat(legacyUint32(bits[1]))}
	}
	for _, sample := range cases {
		t.Run(sample.Name, func(t *testing.T) {
			if sample.Control != 0x0e3f {
				t.Fatalf("original x87 control word = %#04x", sample.Control)
			}
			var world server.Server
			var theme [mapgenThemeWordCount]legacyUint32
			theme[15] = legacyUint32(sample.Mode)
			themeRecord := (*mapgenThemeAlgorithm)(unsafe.Pointer(&theme[0]))
			previousRooms, previousRoomHead := legacyMapgenLayout.rooms, legacyWords.mapgenRoomListHeadToken_833A9C
			previousServer, previousLast := GetServer, *mapgenLastWaypoint_833960
			mode := memmap.PtrUint32(mapgenWaypointStateBase, mapgenWaypointAutoLinkOffset_97CBA0)
			kind := memmap.PtrUint8(mapgenWaypointStateBase, mapgenWaypointKindOffset_97CB9C)
			previousMode, previousKind := *mode, *kind
			host, editor := noxflags.HasGame(noxflags.GameHost), noxflags.HasGame(noxflags.GameMapEditor)
			rooms := make([]mapgenRoomRecord, len(sample.Rooms))
			t.Cleanup(func() {
				legacyMapgenLayout.rooms, legacyWords.mapgenRoomListHeadToken_833A9C = previousRooms, previousRoomHead
				GetServer = previousServer
				storeForeignPointer(unsafe.Pointer(mapgenLastWaypoint_833960), previousLast)
				*mode, *kind = previousMode, previousKind
				if host {
					noxflags.SetGame(noxflags.GameHost)
				}
				if !editor {
					noxflags.UnsetGame(noxflags.GameMapEditor)
				}
				for i := range rooms {
					forgetMapgenPointer(unsafe.Pointer(&rooms[i]))
				}
				for _, waypoint := range world.WPs.All() {
					alloc.Free(waypoint)
				}
			})
			noxflags.UnsetGame(noxflags.GameHost)
			noxflags.SetGame(noxflags.GameMapEditor)
			tokens := make([]uint32, len(rooms)+2)
			for i := range rooms {
				tokens[i+1] = registerMapgenPointer(unsafe.Pointer(&rooms[i]))
				if tokens[i+1] == 0 {
					t.Fatalf("register room %d", i+1)
				}
			}
			legacyMapgenLayout.rooms = mapgenRoomList{}
			if len(rooms) != 0 {
				legacyMapgenLayout.rooms.head = &rooms[0]
				legacyMapgenLayout.rooms.token = tokens[1]
			}
			legacyWords.mapgenRoomListHeadToken_833A9C = legacyUint32(tokens[1])
			for i, spec := range sample.Rooms {
				room := &rooms[i]
				room.kind = legacyUint32(spec.Kind)
				for axis, dim := range spec.Dimensions {
					room.position[axis], room.dimensions[axis] = legacyUint32(spec.Bounds[axis]), legacyUint32(dim)
				}
				for j, bound := range spec.Bounds {
					room.bounds[j] = legacyUint32(bound)
				}
				room.listPrev, room.listNext = tokens[i], tokens[i+2]
				for direction, neighbors := range spec.Sides {
					room.counts[direction] = uint8(len(neighbors))
					for slot, neighbor := range neighbors {
						room.links[direction][slot] = tokens[neighbor]
					}
				}
				room.pointCount = uint8(len(spec.Points))
				for slot, position := range spec.Points {
					room.points[slot] = point(position)
				}
			}
			*mode, *kind = 0, 0x36
			storeForeignPointer(unsafe.Pointer(mapgenLastWaypoint_833960), nil)
			serverAccesses := 0
			var onAccess func(int)
			GetServer = func() Server {
				serverAccesses++
				if onAccess != nil {
					onAccess(serverAccesses)
				}
				return waypointSectionReadTestServer506260{world: &world}
			}
			for _, position := range sample.Seeds {
				input := point(position)
				ensureMapgenWaypoint_522C80(&input, nil)
			}
			check := func(stage string, want *graphState) {
				t.Helper()
				if *kind != want.Kind {
					t.Fatalf("%s link kind = %#x, want %#x", stage, *kind, want.Kind)
				}
				for i, room := range rooms {
					points := make([][2]uint32, room.pointCount)
					for slot := range points {
						points[slot] = mapgenWaypointBits(room.points[slot])
					}
					if !slices.Equal(points, want.RoomPoints[i]) {
						t.Errorf("%s room %d points = %08x, want %08x", stage, i+1, points, want.RoomPoints[i])
					}
				}
				waypoints := world.WPs.All()
				slices.Reverse(waypoints)
				ordinals := make(map[*server.Waypoint]int, len(waypoints))
				for i, waypoint := range waypoints {
					ordinals[waypoint] = i + 1
				}
				ordinal := func(waypoint *server.Waypoint) int {
					if number, ok := ordinals[waypoint]; ok || waypoint == nil {
						return number
					}
					t.Fatalf("%s reference to unpublished waypoint %p", stage, waypoint)
					return 0
				}
				last := (*server.Waypoint)(*mapgenLastWaypoint_833960)
				if len(waypoints) != len(want.Waypoints) || ordinal(world.WPs.List) != want.Head || ordinal(last) != want.Last {
					t.Fatalf("%s graph length/head/last = %d/%d/%d, want %d/%d/%d", stage,
						len(waypoints), ordinal(world.WPs.List), ordinal(last), len(want.Waypoints), want.Head, want.Last)
				}
				for i, waypoint := range waypoints {
					state := waypointState{
						ID: waypoint.Index, Flags: waypoint.Flags,
						Position: [2]uint32{math.Float32bits(waypoint.WorldPosition.X), math.Float32bits(waypoint.WorldPosition.Y)},
						Next:     ordinal(waypoint.WpNext), Prev: ordinal(waypoint.WpPrev), Edges: make([][2]int, waypoint.LinkCount),
					}
					for j, edge := range waypoint.Links[:waypoint.LinkCount] {
						state.Edges[j] = [2]int{ordinal(edge.Waypoint), int(edge.LinkFlags)}
					}
					if !reflect.DeepEqual(state, want.Waypoints[i]) {
						t.Errorf("%s waypoint %d = %+v, want %+v", stage, i+1, state, want.Waypoints[i])
					}
				}
			}
			if sample.LineState != nil {
				serverAccesses = 0
				if sample.ReduceNeighborCount || sample.LineDebugAfterFirstLink != nil {
					onAccess = func(access int) {
						// After looking up both endpoints of the first link.
						if access == 6 {
							if sample.ReduceNeighborCount {
								rooms[0].counts[0] = 1
							}
							if debug := sample.LineDebugAfterFirstLink; debug != nil {
								theme[15] = legacyUint32(*debug)
							}
						}
					}
				}
				legacyMapgenLayout.connectRoomLines_522D30(themeRecord, nil)
				if sample.ReduceNeighborCount && rooms[0].counts[0] != 1 {
					t.Fatal("the first line did not reduce the available neighbors")
				}
				if debug := sample.LineDebugAfterFirstLink; debug != nil && uint32(theme[15]) != *debug {
					t.Fatal("the line pass did not observe the DEBUG change")
				}
				check("line pass", sample.LineState)
			}
			serverAccesses, onAccess = 0, nil
			if sample.ReducePointCount || sample.PointDebugAfterFirstLink != nil {
				onAccess = func(access int) {
					if access == 2 {
						if sample.ReducePointCount {
							rooms[0].pointCount = 2
						}
						if debug := sample.PointDebugAfterFirstLink; debug != nil {
							theme[15] = legacyUint32(*debug)
						}
					}
				}
			}
			var expectedReturn *mapgenThemeAlgorithm
			if sample.ReturnedTheme {
				expectedReturn = themeRecord
			}
			if returned := legacyMapgenLayout.connectRoomPoints_522F40(themeRecord, nil); returned != expectedReturn {
				t.Fatalf("point pass returned %p, original returned %p", returned, expectedReturn)
			}
			if debug := sample.PointDebugAfterFirstLink; debug != nil && uint32(theme[15]) != *debug {
				t.Fatal("the point pass did not observe the DEBUG change")
			}
			check("point pass", sample.PointState)
		})
	}
}
