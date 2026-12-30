package legacy

import (
	"encoding/json"
	"math"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenStagedGridRecordsAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00504290, 005042F0, 005044B0, and the waypoint
	// allocator 00579E70 ran against controlled allocations.
	type call struct {
		Call string
		Head int
	}
	var cases []struct {
		Name, Mode                                            string
		A, B                                                  int32
		Position                                              [2]uint32
		Prior, Dirty, Result                                  bool
		FailAt, Head, PriorPrev, Next, Previous               int
		Calls                                                 []call
		Grid                                                  [2]byte
		Lookups                                               [][3]int32
		Waypoint                                              [4]uint32
		WaypointNext, WaypointPrevious, PriorWaypointPrevious int
	}
	data, err := os.ReadFile("testdata/mapgen_staged_grid_records_original.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 15 {
		t.Fatalf("original capture has %d grid records, want 15", len(cases))
	}
	calls, searches := 0, 0
	for _, test := range cases {
		calls += len(test.Calls)
		searches += len(test.Lookups)
		t.Run(test.Name, func(t *testing.T) {
			priorStaging := mapStaging
			priorAllocate, priorRelease := game4SupportAllocationService, game4SupportReleaseService
			priorObserver := game4SupportFreeObserver
			var published *server.Waypoint
			t.Cleanup(func() {
				mapStaging = priorStaging
				game4SupportAllocationService, game4SupportReleaseService = priorAllocate, priorRelease
				game4SupportFreeObserver = priorObserver
				if published != nil {
					alloc.Free(published)
				}
			})
			mapStaging = &mapStagingState{}
			game4SupportFreeObserver = nil
			var wallNode, oldWallNode mapStagedWall
			var wpNode, oldWPNode mapStagedWaypoint
			wallValue := server.Wall{}
			oldWallValue := server.Wall{GridX: 250, GridY: 128}
			oldWaypoint := server.Waypoint{}
			oldWallNode.Wall, oldWPNode.Waypoint = &oldWallValue, &oldWaypoint
			if test.Prior {
				mapStaging.wallHead, mapStaging.waypointHead = &oldWallNode, &oldWPNode
			}
			if test.Dirty {
				wallNode.Previous, wpNode.Previous = &oldWallNode, &oldWPNode
			}

			wallNodes := []*mapStagedWall{nil, &wallNode, &oldWallNode}
			waypointNodes := []*mapStagedWaypoint{nil, &wpNode, &oldWPNode}
			head := func() int {
				if test.Mode == "wall" {
					return slices.Index(wallNodes, mapStaging.wallHead)
				}
				return slices.Index(waypointNodes, mapStaging.waypointHead)
			}
			var observed []call
			record := func(kind string) { observed = append(observed, call{kind, head()}) }
			allocations := 0
			game4SupportAllocationService = func(count, size uintptr) unsafe.Pointer {
				allocations++
				if count != 1 {
					t.Fatalf("allocation count %d, want 1", count)
				}
				switch allocations {
				case 1:
					record("alloc-node")
					if allocations == test.FailAt {
						return nil
					}
					if test.Mode == "wall" && size == unsafe.Sizeof(wallNode) {
						return unsafe.Pointer(&wallNode)
					}
					if test.Mode == "waypoint" && size == unsafe.Sizeof(wpNode) {
						return unsafe.Pointer(&wpNode)
					}
				case 2:
					record("alloc-payload")
					if test.Mode == "wall" && size == unsafe.Sizeof(wallValue) {
						return unsafe.Pointer(&wallValue)
					}
				}
				t.Fatalf("unexpected node or wall allocation %d, size %d", allocations, size)
				return nil
			}
			game4SupportReleaseService = func(p unsafe.Pointer) {
				if p != unsafe.Pointer(&wpNode) {
					t.Fatalf("released allocation %p, want waypoint staging node %p", p, &wpNode)
				}
				record("release-node")
			}

			expected := slices.Clone(test.Calls)
			var result bool
			if test.Mode == "wall" {
				node := mapStageWall504290(int8(test.A), int8(test.B))
				result = node != nil
				if len(expected) == 2 {
					// The existing OpenNox allocator publishes after the
					// payload exists, so a failed allocation leaves the list intact.
					expected[1].Head = expected[0].Head
				}
				if node != nil {
					grid := [2]byte{node.Wall.GridX, node.Wall.GridY}
					if node != &wallNode || node.Wall != &wallValue || grid != test.Grid ||
						slices.Index(wallNodes, node.Next) != test.Next || slices.Index(wallNodes, node.Previous) != test.Previous {
						t.Errorf("wall node links or coordinates disagree with the original: grid %v, want %v", grid, test.Grid)
					}
					for _, lookup := range test.Lookups {
						if index := slices.Index(wallNodes, mapStagedWallAt5042F0(lookup[0], lookup[1])); index != int(lookup[2]) {
							t.Errorf("wall lookup %v returned index %d", lookup, index)
						}
					}
				}
				if slices.Index(wallNodes, oldWallNode.Previous) != test.PriorPrev {
					t.Error("wrong predecessor on the previous wall node")
				}
			} else {
				node := mapStageWaypoint5044B0(test.A, types.Ptf(math.Float32frombits(test.Position[0]),
					math.Float32frombits(test.Position[1])), func() *server.Waypoint {
					record("alloc-payload")
					if test.FailAt == 2 {
						return nil
					}
					published = allocateMapgenWaypoint_579E70()
					if test.Dirty {
						published.WpNext, published.WpPrev = &oldWaypoint, &oldWaypoint
					}
					return published
				})
				result = node != nil
				if node != nil {
					waypoints := []*server.Waypoint{nil, published, &oldWaypoint}
					wp := node.Waypoint
					got := [4]uint32{wp.Index, math.Float32bits(wp.WorldPosition.X), math.Float32bits(wp.WorldPosition.Y), wp.Flags}
					if node != &wpNode || wp != published || got != test.Waypoint ||
						slices.Index(waypointNodes, node.Next) != test.Next || slices.Index(waypointNodes, node.Previous) != test.Previous ||
						slices.Index(waypoints, wp.WpNext) != test.WaypointNext ||
						slices.Index(waypoints, wp.WpPrev) != test.WaypointPrevious ||
						slices.Index(waypoints, oldWaypoint.WpPrev) != test.PriorWaypointPrevious {
						t.Errorf("waypoint node links or data disagree with the original: data %x, want %x", got, test.Waypoint)
					}
				}
				if slices.Index(waypointNodes, oldWPNode.Previous) != test.PriorPrev {
					t.Error("wrong predecessor on the previous waypoint node")
				}
			}
			if result != test.Result || head() != test.Head || !slices.Equal(observed, expected) {
				t.Errorf("staged record got result %t, head %d and calls %v; want %t, %d and %v",
					result, head(), observed, test.Result, test.Head, expected)
			}
		})
	}
	if calls != 29 || searches != 30 {
		t.Fatalf("original capture has %d calls and %d searches, want 29 and 30", calls, searches)
	}
}

func TestMapgenStagedWallPayloadFailureKeepsList(t *testing.T) {
	previous := mapStagedWall{Wall: &server.Wall{GridX: 7, GridY: 3}}
	allocated := mapStagedWall{}
	priorStaging := mapStaging
	priorAllocate, priorRelease := game4SupportAllocationService, game4SupportReleaseService
	priorObserver := game4SupportFreeObserver
	t.Cleanup(func() {
		mapStaging = priorStaging
		game4SupportAllocationService, game4SupportReleaseService = priorAllocate, priorRelease
		game4SupportFreeObserver = priorObserver
	})
	mapStaging = &mapStagingState{wallHead: &previous}
	game4SupportFreeObserver = nil
	allocations := 0
	game4SupportAllocationService = func(_, _ uintptr) unsafe.Pointer {
		allocations++
		if allocations == 1 {
			return unsafe.Pointer(&allocated)
		}
		return nil
	}
	var released unsafe.Pointer
	game4SupportReleaseService = func(p unsafe.Pointer) { released = p }
	if node := mapStageWall504290(21, 37); node != nil || mapStaging.wallHead != &previous ||
		previous.Previous != nil || released != unsafe.Pointer(&allocated) || allocations != 2 {
		t.Fatalf("failed allocation published or retained a new wall node: %p, released %p, calls %d", node, released, allocations)
	}
}
