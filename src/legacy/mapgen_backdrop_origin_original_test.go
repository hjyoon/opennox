package legacy

import (
	"encoding/json"
	"math"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
)

func TestMapgenBackdropOriginAgainstGameEXE(t *testing.T) {
	// GAME.EXE 004D45FD–004D4697 builds the backdrop, reserves the listed
	// rooms' rectangles, then decorates and releases the backdrop.
	type call struct {
		Kind        string
		Cells       [2]int32
		Point, Size [2]uint32
	}
	data, err := os.ReadFile("testdata/mapgen_backdrop_origin_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name   string
		Radius uint32
		Rooms  []struct{ Point, Size [2]uint32 }
		Calls  []call
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 39 {
		t.Fatalf("original comparison has %d backdrop branches, want 39", len(cases))
	}
	radius := memmap.PtrUint32(0x5D4594, 0x74EBB8-0x5D4594)
	previousRadius := *radius
	t.Cleanup(func() { *radius = previousRadius })
	callCount := 0
	for _, entry := range cases {
		callCount += len(entry.Calls)
		t.Run(entry.Name, func(t *testing.T) {
			*radius = entry.Radius
			previousList := mapgenRooms
			mapgenRooms = mapgenRoomList{}
			rooms := make([]mapgenRankedRoom, len(entry.Rooms))
			t.Cleanup(func() {
				mapgenRooms = previousList
				for i := range rooms {
					forgetMapgenPointer(unsafe.Pointer(&rooms[i]))
				}
			})
			for i := len(rooms) - 1; i >= 0; i-- {
				input, room := entry.Rooms[i], &rooms[i]
				for axis := range input.Point {
					room.position[axis] = legacyUint32(input.Point[axis])
					room.dimensions[axis] = legacyUint32(input.Size[axis])
				}
				if !mapgenRooms.add((*mapgenRoomListNode)(unsafe.Pointer(room)), mapgenRegisterListedRoom) {
					t.Fatal("could not register foreground room")
				}
			}
			var backdrop mapgenRankedRoom
			var theme mapgenThemeRecord
			calls := make([]call, 0, len(entry.Calls))
			checkRoom := func(room unsafe.Pointer) {
				if room != unsafe.Pointer(&backdrop) {
					t.Fatalf("unexpected backdrop pointer %p", room)
				}
			}
			decorate := func(kind string) func(*mapgenThemeRecord, *mapgenRankedRoom) {
				return func(gotTheme *mapgenThemeRecord, room *mapgenRankedRoom) {
					checkRoom(unsafe.Pointer(room))
					if gotTheme != &theme {
						t.Fatalf("%s got theme pointer %p", kind, gotTheme)
					}
					calls = append(calls, call{Kind: kind})
				}
			}
			selectRoom := decorate("select")
			generate := decorate("generate")
			mapgenBuildBackdrop(&theme, mapgenBackdropAccess{
				allocate: func(width, height int32) *mapgenRankedRoom {
					calls = append(calls, call{Kind: "allocate", Cells: [2]int32{width, height}})
					return &backdrop
				},
				position: func(room *legacyUint32, position *mapgenWaypointPoint) {
					checkRoom(unsafe.Pointer(room))
					calls = append(calls, call{Kind: "position", Point: mapgenWaypointBits(*position)})
				},
				occupy: func(room *mapgenRankedRoom, point *types.Pointf, width, height float32) *mapGenOccupiedRect5227B0 {
					checkRoom(unsafe.Pointer(room))
					calls = append(calls, call{
						Kind:  "occupied",
						Point: [2]uint32{math.Float32bits(point.X), math.Float32bits(point.Y)},
						Size:  [2]uint32{math.Float32bits(width), math.Float32bits(height)},
					})
					return nil
				},
				selectRoom: func(theme *mapgenThemeRecord, room *mapgenDecorByte) legacyInt32 {
					selectRoom(theme, (*mapgenRankedRoom)(unsafe.Pointer(room)))
					return 0
				},
				generate: func(theme *mapgenThemeRecord, room *mapgenDecorByte) {
					generate(theme, (*mapgenRankedRoom)(unsafe.Pointer(room)))
				},
				populate: decorate("populate"),
				release: func(room unsafe.Pointer) {
					checkRoom(room)
					calls = append(calls, call{Kind: "release"})
				},
			})
			if len(calls) != len(entry.Calls) {
				t.Fatalf("got %d calls, want %d", len(calls), len(entry.Calls))
			}
			for i, want := range entry.Calls {
				if got := calls[i]; got != want {
					t.Errorf("call %d %s: got cells %d, point %08x, size %08x; want %s %d %08x %08x",
						i, got.Kind, got.Cells, got.Point, got.Size, want.Kind, want.Cells, want.Point, want.Size)
				}
			}
		})
	}
	if callCount != 285 {
		t.Fatalf("original comparison has %d calls, want 285", callCount)
	}
}
