package legacy

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenExitAgainstGameEXE(t *testing.T) {
	// The original ran its four directions, room search and bounded name copy.
	data, err := os.ReadFile("testdata/mapgen_exit_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var original struct {
		Placements []struct {
			Name                   string
			Side                   uint32
			Bounds                 [4]uint32
			Dimensions             [2]uint32
			Blocked, Spawn, Placed bool
			Move                   *[2]uint32
			SideAfterRound         *uint32
			Events                 []json.RawMessage
		}
		Selections []struct {
			Name               string
			Count              int32
			Kinds              []uint32
			SuccessAt          *[2]int
			CountAfterPlace    *int32
			PreviousAfterPlace *int
			DestinationReturns int
			Result             int
			Events             []json.RawMessage
		}
		Destinations []struct {
			Name                                        string
			Input, Bytes                                []byte
			IsExit, LateCollision, HasObject, HasSource bool
			Result                                      int
			Events                                      []json.RawMessage
		}
	}
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if len(original.Placements) != 124 || len(original.Selections) != 9 || len(original.Destinations) != 8 {
		t.Fatal("unexpected original sample count")
	}
	var trace []string
	record := func(name string, values ...any) {
		event, err := json.Marshal(append([]any{name}, values...))
		if err != nil {
			t.Fatal(err)
		}
		trace = append(trace, string(event))
	}
	reset := func() { trace = trace[:0] }
	compareTrace := func(t *testing.T, capture []json.RawMessage) {
		t.Helper()
		if len(trace) != len(capture) {
			t.Errorf("got %d calls, want %d", len(trace), len(capture))
		}
		for i := 0; i < min(len(trace), len(capture)); i++ {
			var want bytes.Buffer
			if err := json.Compact(&want, capture[i]); err != nil {
				t.Fatal(err)
			}
			if trace[i] != want.String() {
				t.Errorf("call %d = %s, want %s", i, trace[i], want.String())
			}
		}
	}
	for _, sample := range original.Placements {
		t.Run(sample.Name, func(t *testing.T) {
			reset()
			room := mapgenRoomRecord{}
			room.kind = 1
			for i, value := range sample.Bounds {
				room.bounds[i] = legacyUint32(value)
			}
			for i, value := range sample.Dimensions {
				room.dimensions[i] = legacyUint32(value)
			}
			if sample.Blocked {
				room.counts[sample.Side] = 1
			}
			definition := mapgenExitDefinition{side: sample.Side}
			copy(definition.name[:], "ExitProbe")
			object := &server.Object{}
			result := mapgenPlaceExit(&room, &definition, mapgenExitPlacementAccess{
				selectType: func(name *byte) { record("select-type", alloc.GoString(name)) },
				spawn: func(point *mapgenWorldPoint) *server.Object {
					record("spawn", math.Float32bits(point.x), math.Float32bits(point.y))
					if sample.Move != nil {
						point.x, point.y = math.Float32frombits(sample.Move[0]), math.Float32frombits(sample.Move[1])
					}
					if sample.Spawn {
						return object
					}
					return nil
				},
				round: func(point *mapgenWorldPoint) (int32, int32) {
					record("round", math.Float32bits(point.x), math.Float32bits(point.y))
					col, row := int32(mapgenGridCoordinate(point.x)), int32(mapgenGridCoordinate(point.y))
					record("cell", col, row)
					if sample.SideAfterRound != nil {
						definition.side = *sample.SideAfterRound
					}
					return col, row
				},
				occupy: func(got *mapgenRoomRecord, point *mapgenWorldPoint, width, height float32) {
					if got != &room {
						t.Fatal("different exit room")
					}
					record("occupy", 0, math.Float32bits(point.x), math.Float32bits(point.y), math.Float32bits(width), math.Float32bits(height))
				},
			})
			compareTrace(t, sample.Events)
			if (result == object) != sample.Placed {
				t.Errorf("placed = %t, want %t", result == object, sample.Placed)
			}
		})
	}
	for _, sample := range original.Selections {
		t.Run(sample.Name, func(t *testing.T) {
			reset()
			var theme mapgenExitTheme
			theme.exitCount = sample.Count
			copy(theme.destination[:], "NextProbe")
			rooms := make([]mapgenRoomRecord, len(sample.Kinds))
			tokens := make([]uint32, len(rooms))
			roomsByAddress := map[*mapgenRoomRecord]int{}
			defsByAddress := map[*mapgenExitDefinition]int{}
			for i, kind := range sample.Kinds {
				rooms[i].kind = legacyUint32(kind)
				roomsByAddress[&rooms[i]] = i
				t.Cleanup(func() { forgetMapgenPointer(unsafe.Pointer(&rooms[i])) })
				tokens[i] = mapgenRoomToken(&rooms[i])
				if tokens[i] == 0 {
					t.Fatalf("could not register room %d", i)
				}
				if i > 0 {
					rooms[i-1].sortedPrev = tokens[i]
				}
			}
			for i := range theme.exits {
				defsByAddress[&theme.exits[i]] = i
			}
			object := &server.Object{}
			ok := mapgenMakeExit(&theme, mapgenMakeExitAccess{
				farthest: func() *mapgenRoomRecord {
					record("farthest")
					if len(rooms) == 0 {
						return nil
					}
					return &rooms[0]
				},
				place: func(room *mapgenRoomRecord, def *mapgenExitDefinition) *server.Object {
					i, j := roomsByAddress[room], defsByAddress[def]
					record("place", i, j)
					if len(trace) == 2 {
						if sample.CountAfterPlace != nil {
							theme.exitCount = *sample.CountAfterPlace
						}
						if previous := sample.PreviousAfterPlace; previous != nil {
							room.sortedPrev = 0
							if *previous >= 0 {
								room.sortedPrev = tokens[*previous]
							}
						}
					}
					if sample.SuccessAt != nil && *sample.SuccessAt == [2]int{i, j} {
						return object
					}
					return nil
				},
				setDestination: func(got *server.Object, dest *byte) bool {
					if got != object {
						t.Fatal("different destination object")
					}
					record("set-destination", alloc.GoString(dest))
					return sample.DestinationReturns != 0
				},
			})
			compareTrace(t, sample.Events)
			if ok != (sample.Result != 0) {
				t.Errorf("selected an exit = %t, want %t", ok, sample.Result != 0)
			}
		})
	}
	for _, sample := range original.Destinations {
		t.Run(sample.Name, func(t *testing.T) {
			reset()
			collision := server.ExitCollideData{DestinationX: -123.25, DestinationY: 91.5}
			for i := range collision.MapName {
				collision.MapName[i] = 0xa6
			}
			var input [96]byte
			for i := range input {
				input[i] = 0x81
			}
			copy(input[:], sample.Input)
			var source *byte
			if sample.HasSource {
				source = &input[0]
			}
			var object *server.Object
			if sample.HasObject {
				object = &server.Object{}
				if !sample.LateCollision {
					object.CollideData = unsafe.Pointer(&collision)
				}
			}
			ok := mapgenSetExitDestination(object, source, func(got *server.Object) bool {
				if got != object {
					t.Fatal("different exit object")
				}
				record("object-type-index")
				record("read-type", 7)
				if sample.LateCollision {
					got.CollideData = unsafe.Pointer(&collision)
				}
				return sample.IsExit
			})
			if ok {
				record("bounded-copy", 80)
			}
			compareTrace(t, sample.Events)
			if ok != (sample.Result != 0) || !bytes.Equal(collision.MapName[:], sample.Bytes) {
				t.Errorf("copied = %t, name = %x, want %t and %x", ok, collision.MapName, sample.Result != 0, sample.Bytes)
			}
			if collision.DestinationX != -123.25 || collision.DestinationY != 91.5 {
				t.Errorf("name copy changed destination coordinates to %v, %v", collision.DestinationX, collision.DestinationY)
			}
		})
	}
}

func TestMapgenExitDestinationRejectsMissingCollisionData(t *testing.T) {
	object := &server.Object{}
	destination := [2]byte{'A', 0}
	queried := false
	ok := mapgenSetExitDestination(object, &destination[0], func(got *server.Object) bool {
		queried = got == object
		return true
	})
	if ok || !queried {
		t.Errorf("set destination = %t, queried the exit type = %t, want false and true", ok, queried)
	}
}
