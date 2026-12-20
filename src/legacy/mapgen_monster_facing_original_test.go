package legacy

import (
	"encoding/json"
	"math"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenMonsterFacingAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00522810 finds a point, spawns the requested type and
	// turns monsters towards the room center. The fixture supplies the
	// search and spawn results and executes the original direction helpers.
	type event struct {
		Kind  string
		Point [2]uint32
		Value int32
	}
	data, err := os.ReadFile("testdata/mapgen_monster_facing_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name                 string
		Bounds               [4]uint32
		Point                [2]uint32
		Class                uint32
		Found, Spawn, Result bool
		Changed              *[2]uint32
		Calls                []event
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 37 {
		t.Fatalf("original comparison has %d placements, want 37", len(cases))
	}
	fromBits := func(point [2]uint32) types.Pointf {
		return types.Ptf(math.Float32frombits(point[0]), math.Float32frombits(point[1]))
	}
	toBits := func(point *types.Pointf) [2]uint32 {
		return [2]uint32{math.Float32bits(point.X), math.Float32bits(point.Y)}
	}
	totalCalls := 0
	for _, entry := range cases {
		totalCalls += len(entry.Calls)
		t.Run(entry.Name, func(t *testing.T) {
			var room mapgenRankedRoom
			for i, value := range entry.Bounds {
				room.bounds[i] = legacyUint32(value)
			}
			bounds := mapGenRoomBounds5226D0((*mapgenDecorByte)(unsafe.Pointer(&room)))
			unit := server.Object{ObjClass: object.Class(entry.Class)}
			calls := make([]event, 0, len(entry.Calls))
			got := mapGenSpawnRoomMonster522810(bounds, mapGenRoomMonsterRuntime522810{
				find: func(scale float32, point *types.Pointf) bool {
					calls = append(calls, event{Kind: "find", Value: int32(math.Float32bits(scale))})
					*point = fromBits(entry.Point)
					return entry.Found
				},
				selectType: func() {
					calls = append(calls, event{Kind: "select"})
				},
				place: func(point *types.Pointf) *server.Object {
					calls = append(calls, event{Kind: "place", Point: toBits(point)})
					if entry.Changed != nil {
						*point = fromBits(*entry.Changed)
					}
					if !entry.Spawn {
						return nil
					}
					return &unit
				},
				angle: func(direction *types.Pointf) int {
					calls = append(calls, event{Kind: "angle", Point: toBits(direction)})
					return int(server.DirFromVec(*direction))
				},
				directionIndex: func(angle int) int {
					calls = append(calls, event{Kind: "direction", Value: int32(angle)})
					return int(server.DirectionOctant509EA0(int32(angle)))
				},
				orient: func(gotUnit *server.Object, direction int) {
					if gotUnit != &unit {
						t.Fatalf("orientation received %p, want %p", gotUnit, &unit)
					}
					calls = append(calls, event{Kind: "orient", Value: int32(direction)})
				},
			})
			var want *server.Object
			if entry.Result {
				want = &unit
			}
			if got != want {
				t.Errorf("placement returned %p, want %p", got, want)
			}
			if len(calls) != len(entry.Calls) {
				t.Fatalf("got %d calls, want %d", len(calls), len(entry.Calls))
			}
			for i, expected := range entry.Calls {
				if got := calls[i]; got != expected {
					t.Errorf("call %d: %s point %08x value %d, want %s point %08x value %d",
						i, got.Kind, got.Point, got.Value, expected.Kind, expected.Point, expected.Value)
				}
			}
		})
	}
	if totalCalls != 211 {
		t.Fatalf("original comparison has %d calls, want 211", totalCalls)
	}
}
