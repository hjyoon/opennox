package legacy

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func TestMapgenStagedObjectLinksAgainstGameEXE(t *testing.T) {
	// GAME.EXE 005048A0 and 00504A10 update both link sets. The fixture
	// records the lists at each allocation or release boundary.
	type topology struct {
		Nodes   [][4]int
		Objects [][2]int
	}
	type event struct {
		Call     string
		ID       int
		Topology *topology
	}
	type transition struct {
		Result   int
		Events   []event
		Topology topology
	}
	data, err := os.ReadFile("testdata/mapgen_staged_object_links_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name  string
		Steps []struct {
			Operation              string
			Object, Next, Previous int
			Fail                   bool
		}
		Results []transition
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 13 {
		t.Fatalf("original comparison has %d cases, want 13", len(cases))
	}
	transitions, calls := 0, 0
	for _, sample := range cases {
		transitions += len(sample.Results)
		for _, result := range sample.Results {
			calls += len(result.Events)
		}
		t.Run(sample.Name, func(t *testing.T) {
			priorStaging := mapStaging
			priorAllocate, priorRelease := game4SupportAllocationService, game4SupportReleaseService
			priorObserver := game4SupportFreeObserver
			t.Cleanup(func() {
				mapStaging = priorStaging
				game4SupportAllocationService, game4SupportReleaseService = priorAllocate, priorRelease
				game4SupportFreeObserver = priorObserver
			})
			mapStaging = &mapStagingState{}
			game4SupportFreeObserver = nil

			units := [6]server.Object{}
			unitIndex := make(map[*server.Object]int, len(units))
			for i := range units {
				unitIndex[&units[i]] = i + 1
			}
			unitAt := func(i int) *server.Object {
				if i == 0 {
					return nil
				}
				return &units[i-1]
			}
			nodes := make([]mapStagedObject, len(sample.Steps)+1)
			nodeIndex := make(map[unsafe.Pointer]int)
			nextNode := 1
			snapshot := func() topology {
				state := topology{Nodes: [][4]int{}, Objects: make([][2]int, len(units))}
				for node := mapStaging.objectHead; node != nil; node = node.next {
					if len(state.Nodes) >= len(units) {
						t.Fatal("cyclic staged node list")
					}
					state.Nodes = append(state.Nodes, [4]int{
						nodeIndex[unsafe.Pointer(node)], unitIndex[node.object],
						nodeIndex[unsafe.Pointer(node.next)], nodeIndex[unsafe.Pointer(node.previous)],
					})
				}
				for i, unit := range units {
					state.Objects[i] = [2]int{unitIndex[unit.ObjNext], unitIndex[unit.ObjPrev]}
				}
				return state
			}
			var events []event
			var fail bool
			game4SupportAllocationService = func(count, size uintptr) unsafe.Pointer {
				if count != 1 || size != unsafe.Sizeof(mapStagedObject{}) {
					t.Fatalf("staged node allocation = %d x %d", count, size)
				}
				if fail {
					events = append(events, event{Call: "allocate"})
					return nil
				}
				nodes[nextNode] = mapStagedObject{object: &units[len(units)-1], next: &nodes[0], previous: &nodes[0]}
				pointer := unsafe.Pointer(&nodes[nextNode])
				nodeIndex[pointer] = nextNode
				events = append(events, event{Call: "allocate", ID: nextNode})
				nextNode++
				return pointer
			}
			game4SupportReleaseService = func(pointer unsafe.Pointer) {
				state := snapshot()
				events = append(events, event{Call: "free-node", ID: nodeIndex[pointer], Topology: &state})
			}
			releaseObject := func(unit *server.Object) {
				state := snapshot()
				events = append(events, event{Call: "free-object", ID: unitIndex[unit], Topology: &state})
			}

			for i, step := range sample.Steps {
				events = []event{}
				fail = step.Fail
				target := unitAt(step.Object)
				var result int
				switch step.Operation {
				case "add":
					result = nodeIndex[unsafe.Pointer(mapObjectListAdd5048A0(target))]
				case "remove":
					result = bool2int(mapgenRemoveStagedObject504A10(target, releaseObject))
				case "set-links":
					target.ObjNext = unitAt(step.Next)
					target.ObjPrev = unitAt(step.Previous)
				default:
					t.Fatalf("unknown fixture operation %q", step.Operation)
				}
				got := transition{Result: result, Events: events, Topology: snapshot()}
				if want := sample.Results[i]; !reflect.DeepEqual(got, want) {
					t.Errorf("step %d (%s): result=%d events=%+v nodes=%v objects=%v, want %d %+v %v %v",
						i, step.Operation, got.Result, got.Events, got.Topology.Nodes, got.Topology.Objects,
						want.Result, want.Events, want.Topology.Nodes, want.Topology.Objects)
				}
			}
		})
	}
	if transitions != 52 || calls != 55 {
		t.Fatalf("original comparison has %d transitions and %d calls, want 52 and 55", transitions, calls)
	}
}
