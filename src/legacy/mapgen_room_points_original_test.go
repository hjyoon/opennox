package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"unsafe"
)

func TestMapgenRoomPointsAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00524660 tests each coordinate and 00522CA0 appends
	// the point only when no recorded pair matches.
	data, err := os.ReadFile("testdata/mapgen_room_points_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var original struct {
		Comparisons []struct {
			A, B uint32
			Near bool
		}
		Additions []struct {
			Name                       string
			Initial                    [][2]uint32
			Count, Return, ResultCount uint8
			Source                     [2]uint32
			SourceOffset               uintptr
			NullSource                 bool
			Result                     [16][2]uint32
		}
	}
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if len(original.Comparisons) != 118 || len(original.Additions) != 32 {
		t.Fatalf("original fixture has %d comparisons and %d insertions, want 118 and 32",
			len(original.Comparisons), len(original.Additions))
	}
	InitBlobData()
	for _, entry := range original.Comparisons {
		t.Run(fmt.Sprintf("compare-%08x-%08x", entry.A, entry.B), func(t *testing.T) {
			a, b := mapgenRoomFloat(legacyUint32(entry.A)), mapgenRoomFloat(legacyUint32(entry.B))
			if got := mapgenNearCoordinate(a, b); got != entry.Near {
				t.Errorf("near %t, want %t", got, entry.Near)
			}
		})
	}
	fromBits := func(point [2]uint32) mapgenWaypointPoint {
		return mapgenWaypointPoint{x: mapgenRoomFloat(legacyUint32(point[0])), y: mapgenRoomFloat(legacyUint32(point[1]))}
	}
	for _, entry := range original.Additions {
		t.Run(entry.Name, func(t *testing.T) {
			room := mapgenRankedRoom{pointCount: entry.Count}
			for i, point := range entry.Initial {
				room.points[i] = fromBits(point)
			}
			raw := unsafe.Pointer(&room)
			input := fromBits(entry.Source)
			source := &input
			if entry.NullSource {
				source = nil
			} else if entry.SourceOffset != 0 {
				source = (*mapgenWaypointPoint)(unsafe.Add(raw, entry.SourceOffset))
			}
			result := addMapgenRoomPoint((*mapgenDecorByte)(raw), source)
			if result != entry.Return || room.pointCount != entry.ResultCount {
				t.Errorf("return %d with count %d, want %d with count %d",
					result, room.pointCount, entry.Return, entry.ResultCount)
			}
			for i, want := range entry.Result {
				if got := mapgenWaypointBits(room.points[i]); got != want {
					t.Errorf("point %d = %08x, want %08x", i, got, want)
				}
			}
		})
	}
}
