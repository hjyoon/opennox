package legacy

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestMapgenHallPointsAgainstGameEXE(t *testing.T) {
	// Synthetic room records run through 00523C30, 00523CB0 and
	// 00523D30 with the game's 53-bit x87 precision and chop mode.
	data, err := os.ReadFile("testdata/mapgen_hall_points_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name    string
		Kind    uint32
		Links   [2]uint32
		Bounds  [4]uint32
		Size    [2]uint32
		Alias   uintptr
		Points  [3][2]uint32
		Returns [2]int64
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 172 {
		t.Fatalf("original comparison has %d rooms, want 172", len(cases))
	}

	room, freeRoom := alloc.New(mapgenRankedRoom{})
	defer freeRoom()
	raw := unsafe.Pointer(room)
	roomToken := registerMapgenPointer(raw)
	defer forgetMapgenPointer(raw)
	neighbors, freeNeighbors := alloc.New([2]mapgenRoomLinkRecord{})
	defer freeNeighbors()
	var neighborTokens [2]uint32
	for i := range *neighbors {
		neighborTokens[i] = mapgenRegisterRoomLinkRecord(&neighbors[i])
		defer forgetMapgenPointer(unsafe.Pointer(&neighbors[i]))
	}

	for _, entry := range cases {
		name := fmt.Sprintf("%s-kind-%d-links-%d-%d-out-%02x", entry.Name, entry.Kind, entry.Links[0], entry.Links[1], entry.Alias)
		t.Run(name, func(t *testing.T) {
			for i, neighborKind := range entry.Links {
				neighbors[i].kind = neighborKind
			}
			for operation, want := range entry.Points {
				*room = mapgenRankedRoom{}
				room.kind = legacyUint32(entry.Kind)
				for i, bits := range entry.Bounds {
					room.bounds[i] = legacyUint32(bits)
				}
				for i, bits := range entry.Size {
					room.dimensions[i] = legacyUint32(bits)
				}
				direction := 2
				if entry.Kind == 2 || entry.Kind == 3 {
					direction = 0
				}
				links := (*mapgenRoomLinkRecord)(raw)
				for i, neighborKind := range entry.Links {
					if neighborKind != 0 {
						links.links[direction+i][0] = neighborTokens[i]
					}
				}
				point := &mapgenWaypointPoint{x: 3, y: 4}
				if entry.Alias != 0 {
					point = (*mapgenWaypointPoint)(unsafe.Add(raw, entry.Alias))
				}
				if operation == 2 {
					mapgenHallPointCenter(&room.mapgenRoomGeometry, point)
				} else {
					got := uint32(mapgenHallPointOnEdge((*mapgenDecorByte)(raw), point, operation == 1))
					wantWord := uint32(entry.Returns[operation])
					if entry.Returns[operation] == -1 {
						wantWord = roomToken
					}
					if got != wantWord {
						t.Errorf("operation %d return word = %08x, want %08x", operation, got, wantWord)
					}
				}
				if got := [2]uint32{math.Float32bits(float32(point.x)), math.Float32bits(float32(point.y))}; got != want {
					t.Errorf("operation %d point = %08x, want %08x", operation, got, want)
				}
			}
		})
	}
}
